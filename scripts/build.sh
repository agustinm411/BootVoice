#!/bin/bash
# Speech-Enabled Boot — construye speech-enabled-boot.iso (BIOS + UEFI, x86_64). GPLv3.
#
# Requisitos (Ubuntu/Debian): go (>= 1.24), gcc, curl, zstd, cpio, kmod,
#   grub-common, grub-pc-bin, grub-efi-amd64-bin, xorriso, mtools, dosfstools, binutils,
#   faketime (para que la ISO sea idéntica byte a byte).
# Uso: scripts/build.sh [directorio_de_salida]
#
# Reproducibilidad: los paquetes de Ubuntu se descargan de snapshot.ubuntu.com
# en una fecha fija y se verifican con SHA-256 (build/packages.lock). El
# initramfs se genera con fechas y orden fijos (SOURCE_DATE_EPOCH).
set -euo pipefail

REPO=$(cd "$(dirname "$0")/.." && pwd)
OUT=${1:-$REPO/out}
WORK=${WORK:-$OUT/work}
CACHE=${CACHE:-$OUT/cache}
LOCK=$REPO/build/packages.lock
# Versión: archivo VERSION (en una publicación, el workflow comprueba que
# coincida con la etiqueta vX.Y.Z).
VERSION=${SEB_VERSION:-$(tr -d ' \n' < "$REPO/VERSION")}
export SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git -C "$REPO" log -1 --format=%ct 2>/dev/null || echo 1734480000)}
export TZ=UTC LC_ALL=C
# Las herramientas del sistema (paquetes de Ubuntu) van primero en PATH: el
# resultado depende de sus versiones y algunas máquinas (por ejemplo, las de
# GitHub Actions) tienen otras en /usr/local/bin. Go puede estar en otro lugar.
GO_BIN=$(command -v go || true)
# El Go elegido va primero: el sistema puede tener otro Go en /usr/bin.
export PATH=${GO_BIN:+$(dirname "$GO_BIN"):}/usr/sbin:/usr/bin:/sbin:/bin
LIBDIR=usr/lib/x86_64-linux-gnu

log() { printf '\n==> %s\n' "$*"; }
need() { for c in "$@"; do command -v "$c" >/dev/null || { echo "falta: $c" >&2; exit 1; }; done; }
need go gcc curl zstd cpio depmod grub-mkrescue xorriso objdump sha256sum mkfs.vfat mmd mcopy

rm -rf "$WORK"; mkdir -p "$WORK" "$CACHE" "$OUT"
DEBX=$WORK/debs      # paquetes extraídos
ROOT=$WORK/initramfs # árbol del initramfs
ISO=$WORK/iso        # árbol de la ISO

# ---------------------------------------------------------------- paquetes
log "Descargando y verificando paquetes"
SNAPSHOT=$(awk '$1=="SNAPSHOT"{print $2}' "$LOCK")
mkdir -p "$DEBX"
grep -Ev '^(#|SNAPSHOT|$)' "$LOCK" | while read -r path sum pats; do
    f=$CACHE/$(basename "$path")
    if [ ! -f "$f" ] || ! echo "$sum  $f" | sha256sum -c --quiet - 2>/dev/null; then
        curl -sSfL --retry 4 -o "$f.part" "https://snapshot.ubuntu.com/ubuntu/$SNAPSHOT/$path"
        mv "$f.part" "$f"
    fi
    echo "$sum  $f" | sha256sum -c --quiet - || { echo "SHA-256 incorrecto: $f" >&2; exit 1; }
    if [ -n "$pats" ]; then
        # Solo una parte del paquete (por ejemplo, el firmware de audio de linux-firmware).
        # shellcheck disable=SC2086
        dpkg-deb --fsys-tarfile "$f" | tar -x -C "$DEBX" --wildcards $pats
    else
        dpkg-deb -x "$f" "$DEBX" 2>/dev/null || (cd "$DEBX" && ar p "$f" data.tar.zst | zstd -dc | tar -x 2>/dev/null)
    fi
done
KVER=$(ls "$DEBX/lib/modules" | head -1)
echo "kernel $KVER"

# ---------------------------------------------------------------- árbol base
log "Armando el initramfs"
mkdir -p "$ROOT"/{bin,usr/bin,$LIBDIR,lib64,proc,sys,dev,run,tmp,mnt/ventoy,etc,root}
ln -s usr/lib "$ROOT/lib"
# El kernel llama a /sbin/modprobe para cargar módulos bajo demanda (códecs, sistemas de archivos).
ln -s bin "$ROOT/sbin"
ln -s ../bin "$ROOT/usr/sbin"
install -m 0755 "$REPO/build/init" "$ROOT/init"

# busybox estático y sus enlaces
install -m 0755 "$DEBX/usr/bin/busybox" "$ROOT/bin/busybox"
for a in $("$ROOT/bin/busybox" --list); do
    [ "$a" = busybox ] && continue
    [ -e "$ROOT/bin/$a" ] || ln -s busybox "$ROOT/bin/$a"
done

# Selector (Go, estático)
log "Compilando el selector"
(cd "$REPO" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
    -ldflags="-s -w -buildid= -X main.version=$VERSION" -o "$ROOT/usr/bin/speech-enabled-boot" ./cmd/speech-enabled-boot)
# Instalador para Windows (programa de consola).
(cd "$REPO" && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
    -ldflags="-s -w -buildid= -X main.version=$VERSION" -o "$WORK/speech-enabled-boot.exe" ./cmd/speech-enabled-boot-win)

# espeak-ng, aplay, amixer + bibliotecas
install -m 0755 "$DEBX/usr/bin/espeak-ng" "$DEBX/usr/bin/aplay" "$DEBX/usr/bin/amixer" "$DEBX/usr/bin/alsaucm" "$ROOT/usr/bin/"
gcc -shared -fPIC -O2 -Wl,-soname,libpcaudio.so.0 -o "$ROOT/$LIBDIR/libpcaudio.so.0" "$REPO/build/pcaudio-stub.c"
strip --strip-unneeded "$ROOT/$LIBDIR/libpcaudio.so.0"

# Copia una biblioteca por su soname, siguiendo enlaces dentro de $DEBX.
copylib() {
    local so=$1 src
    [ -e "$ROOT/$LIBDIR/$so" ] && return 0
    for d in "$DEBX/$LIBDIR" "$DEBX/lib/x86_64-linux-gnu" "$DEBX/usr/lib"; do
        src=$d/$so
        while [ -L "$src" ]; do
            local t; t=$(readlink "$src")
            case $t in /*) src=$DEBX$t ;; *) src=$(dirname "$src")/$t ;; esac
        done
        if [ -f "$src" ] && head -c4 "$src" | grep -q ELF; then
            install -m 0755 "$src" "$ROOT/$LIBDIR/$so"
            local dep
            for dep in $(objdump -p "$src" | awk '/NEEDED/{print $2}'); do copylib "$dep"; done
            return 0
        fi
    done
    echo "biblioteca no encontrada: $so" >&2; exit 1
}
for b in espeak-ng aplay amixer alsaucm; do
    for dep in $(objdump -p "$ROOT/usr/bin/$b" | awk '/NEEDED/{print $2}'); do copylib "$dep"; done
done
copylib ld-linux-x86-64.so.2
ln -sf "/$LIBDIR/ld-linux-x86-64.so.2" "$ROOT/lib64/ld-linux-x86-64.so.2"

# Datos de voz y de ALSA
cp -a "$DEBX/$LIBDIR/espeak-ng-data" "$ROOT/$LIBDIR/"
# Solo los idiomas de la interfaz (español e inglés): se borran los
# diccionarios y las voces de los demás (unos 11 MB).
ED="$ROOT/$LIBDIR/espeak-ng-data"
find "$ED" -maxdepth 1 -name '*_dict' ! -name en_dict ! -name es_dict -delete
find "$ED/lang" -type f | while read -r f; do
    grep -qE '^language (es|en)([- ]|$)' "$f" || rm -f "$f"
done
find "$ED/lang" -type d -empty -delete
# Cada idioma incluido debe tener su voz en los datos de espeak-ng.
for j in "$REPO"/internal/i18n/lang/*.json; do
    v=$(sed -n 's/^ *"voice": *"\([^"]*\)".*/\1/p' "$j" | head -1)
    grep -rqx "language $v\( .*\)\?" "$ROOT/$LIBDIR/espeak-ng-data/lang" \
        || { echo "Error: la voz '$v' de $(basename "$j") no está en espeak-ng-data" >&2; exit 1; }
done
mkdir -p "$ROOT/usr/share"
cp -a "$DEBX/usr/share/alsa" "$ROOT/usr/share/"
# Los perfiles UCM (alsa-ucm-conf) hacen falta para el sonido SOF/SoundWire.
rm -rf "$ROOT/usr/share/alsa/topology" 2>/dev/null || true
# Firmware de audio: SOF (firmware-sof-signed) y amplificadores e Intel SST/AVS
# (parte de linux-firmware). Ya viene comprimido con zstd.
mkdir -p "$ROOT/usr/lib/firmware"
cp -a "$DEBX/lib/firmware/." "$ROOT/usr/lib/firmware/"

# ---------------------------------------------------------------- módulos
log "Seleccionando módulos del kernel"
MSRC=$DEBX/lib/modules/$KVER
MDST=$ROOT/lib/modules/$KVER
mkdir -p "$MDST"
cp "$MSRC"/modules.order "$MSRC"/modules.builtin "$MSRC"/modules.builtin.modinfo "$MDST/" 2>/dev/null || true
declare -A seen=()
addmod() { # addmod ruta/al/modulo.ko.zst
    local f=$1 rel deps d
    rel=${f#"$MSRC"/}
    [ -n "${seen[$rel]:-}" ] && return 0
    seen[$rel]=1
    mkdir -p "$MDST/$(dirname "$rel")"
    zstd -qdc "$f" > "$MDST/${rel%.zst}"
    deps=$(modinfo -F depends "$MDST/${rel%.zst}" | tr ',' ' ')
    for d in $deps; do
        local p; p=$(find "$MSRC/kernel" -name "$d.ko.zst" -o -name "${d//_/-}.ko.zst" | head -1)
        [ -n "$p" ] && addmod "$p"
    done
}
grep -Ev '^(#|$)' "$REPO/build/modules.list" | while read -r pat; do echo "$pat"; done > "$WORK/mods.txt"
while read -r pat; do
    found=0
    if [[ $pat == dir:* ]]; then
        list=$(find "$MSRC/kernel/${pat#dir:}" -name '*.ko.zst' 2>/dev/null | sort)
    else
        list=$(find "$MSRC/kernel" \( -name "$pat.ko.zst" -o -name "${pat//-/_}.ko.zst" \) | sort)
    fi
    while IFS= read -r f; do [ -n "$f" ] && { addmod "$f"; found=1; }; done <<< "$list"
    [ $found = 1 ] || echo "  (no es módulo o no existe: $pat)"
done < "$WORK/mods.txt"
depmod -b "$ROOT" "$KVER"
echo "módulos: ${#seen[@]}"

# ---------------------------------------------------------------- initramfs
log "Empaquetando el initramfs"
mkdir -p "$ISO/boot/grub"
find "$ROOT" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
(cd "$ROOT" && find . -print0 | LC_ALL=C sort -z | cpio --null -o -H newc --owner=0:0 --reproducible --quiet) \
    | zstd -19 -T1 -q > "$ISO/boot/initrd.img"
install -m 0644 "$DEBX/boot/vmlinuz-$KVER" "$ISO/boot/vmlinuz"
install -m 0644 "$REPO/build/grub.cfg" "$ISO/boot/grub/grub.cfg"
cp "$REPO/LICENSE" "$ISO/LICENSE.txt"

# ---------------------------------------------------------------- ISO
log "Generando speech-enabled-boot.iso"
find "$ISO" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
# grub-mkrescue incrusta un UUID tomado de la hora actual (nombre de
# /.disk/*.uuid, buscado desde eltorito.img): hora congelada con faketime.
# mtools deja memoria sin inicializar en el relleno de efi.img: sin ASLR
# (setarch -R) esos bytes son siempre iguales.
MKRESCUE=(grub-mkrescue)
if command -v faketime >/dev/null; then
    MKRESCUE=(setarch "$(uname -m)" -R faketime -f "$(date -u -d "@$SOURCE_DATE_EPOCH" '+%Y-%m-%d %H:%M:%S')" grub-mkrescue)
else
    echo "aviso: sin faketime la ISO no será idéntica byte a byte entre compilaciones" >&2
fi
"${MKRESCUE[@]}" -o "$OUT/speech-enabled-boot.iso" "$ISO" -- \
    -volid SPEECH_BOOT -volume_date all_file_dates "=$SOURCE_DATE_EPOCH" \
    -volume_date uuid "$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y%m%d%H%M%S00)" >/dev/null 2>&1

# UEFI con Secure Boot: grub-mkrescue pone un GRUB sin firmar, que con Secure
# Boot activo no carga módulos ("prohibited by secure boot policy"). Se
# reemplaza por la cadena firmada de Ubuntu: shim (firmado por Microsoft) ->
# GRUB para CD (firmado por Canonical, con los módulos dentro, lee
# /boot/grub/grub.cfg) -> núcleo firmado por Canonical. Igual que la ISO de Ubuntu.
log "Cadena UEFI firmada (shim + GRUB)"
EFIB=$WORK/efiboot
rm -rf "$EFIB"; mkdir -p "$EFIB"
install -m 0644 "$DEBX/usr/lib/shim/shimx64.efi.signed.latest" "$EFIB/bootx64.efi"
install -m 0644 "$DEBX/usr/lib/shim/mmx64.efi" "$EFIB/mmx64.efi"
install -m 0644 "$DEBX/usr/lib/grub/x86_64-efi-signed/gcdx64.efi.signed" "$EFIB/grubx64.efi"
touch -d "@$SOURCE_DATE_EPOCH" "$EFIB"/*
# efi.img (El Torito UEFI) con los mismos archivos; reproducible: id fijo y hora fija.
# Hora congelada (sin "@"): mtools anota la hora de creación de cada archivo.
FT=(); command -v faketime >/dev/null && FT=(faketime -f "$(date -u -d "@$SOURCE_DATE_EPOCH" '+%Y-%m-%d %H:%M:%S')")
rm -f "$WORK/efi.img"
mkfs.vfat -C -i B00710CE -n SPEECH_BOOT --invariant "$WORK/efi.img" 6144 >/dev/null
"${FT[@]}" env MTOOLS_SKIP_CHECK=1 mmd -i "$WORK/efi.img" ::/EFI ::/EFI/BOOT
"${FT[@]}" env MTOOLS_SKIP_CHECK=1 mcopy -m -i "$WORK/efi.img" "$EFIB"/bootx64.efi "$EFIB"/grubx64.efi "$EFIB"/mmx64.efi ::/EFI/BOOT/
touch -d "@$SOURCE_DATE_EPOCH" "$WORK/efi.img"
# Se rehace la ISO con el árbol de grub-mkrescue (BIOS: eltorito.img y módulos)
# y la parte UEFI nueva. Mismas opciones que grub-mkrescue, sin la parte de Mac.
mv "$OUT/speech-enabled-boot.iso" "$WORK/mkrescue.iso"
TREE=$WORK/isotree
rm -rf "$TREE"
xorriso -osirrox on -indev "$WORK/mkrescue.iso" -extract / "$TREE" >/dev/null 2>&1
chmod -R u+w "$TREE"
rm -rf "$TREE/boot.catalog" "$TREE/System" "$TREE/mach_kernel" "$TREE/efi.img"
install -m 0644 "$EFIB/bootx64.efi" "$EFIB/grubx64.efi" "$EFIB/mmx64.efi" "$TREE/efi/boot/"
install -m 0644 "$WORK/efi.img" "$TREE/efi.img"
find "$TREE" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
xorriso -as mkisofs -graft-points -r -volid SPEECH_BOOT \
    --modification-date="$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y%m%d%H%M%S00)" \
    -b boot/grub/i386-pc/eltorito.img -no-emul-boot -boot-load-size 4 -boot-info-table \
    --grub2-boot-info --grub2-mbr /usr/lib/grub/i386-pc/boot_hybrid.img \
    --efi-boot efi.img -efi-boot-part --efi-boot-image --protective-msdos-label \
    --sort-weight 0 / --sort-weight 1 /boot \
    -o "$OUT/speech-enabled-boot.iso" "$TREE" -- \
    -volume_date all_file_dates "=$SOURCE_DATE_EPOCH" >/dev/null 2>&1
ELTORITO_SUM=$(sha256sum < "$TREE/boot/grub/i386-pc/eltorito.img" | cut -c1-64)
(cd "$TREE" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum) > "$WORK/isotree.manifest"
rm -rf "$WORK/mkrescue.iso" "$TREE"

cp "$REPO/ventoy/ventoy_grub.cfg" "$OUT/ventoy_grub.cfg"
cp "$ROOT/usr/bin/speech-enabled-boot" "$OUT/speech-enabled-boot"   # para el instalador (x86_64)
cp "$WORK/speech-enabled-boot.exe" "$OUT/speech-enabled-boot.exe"   # instalador para Windows
echo "$VERSION" > "$OUT/VERSION"
# Entorno de compilación: herramientas del sistema cuyo resultado entra en la
# ISO (GRUB para BIOS, xorriso, zstd, cpio, mtools...). Con las mismas
# versiones y la misma fecha, la ISO es idéntica byte a byte.
{
    echo "version: $VERSION"
    echo "source_date_epoch: $SOURCE_DATE_EPOCH"
    echo "snapshot: $SNAPSHOT"
    echo "go: $(go version | awk '{print $3}')"
    echo "zstd (en uso): $(zstd --version | head -1)"
    echo "xorriso (en uso): $(xorriso -version 2>/dev/null | head -1)"
    dpkg-query -W -f '${Package}: ${Version}\n' grub-common grub-pc-bin grub-efi-amd64-bin \
        xorriso libisofs6t64 libburn4t64 mtools dosfstools zstd libzstd1 cpio kmod faketime gcc binutils 2>/dev/null || true
    # Partes de la ISO, para encontrar qué cambió si dos compilaciones difieren.
    # Contenido y metadatos (tipo, permisos, enlaces duros, destino de enlaces).
    { (cd "$ROOT" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum)
      (cd "$ROOT" && find . -printf '%y %m %n %l %p\n' | LC_ALL=C sort -k5); } > "$WORK/initramfs.manifest"
    echo "sha256 initramfs.manifest: $(sha256sum < "$WORK/initramfs.manifest" | cut -c1-64)"
    echo "sha256 isotree.manifest: $(sha256sum < "$WORK/isotree.manifest" | cut -c1-64)"
    echo "sha256 initrd.img: $(sha256sum < "$ISO/boot/initrd.img" | cut -c1-64)"
    echo "sha256 initrd.cpio: $(zstd -dc "$ISO/boot/initrd.img" | sha256sum | cut -c1-64)"
    zstd -dc "$ISO/boot/initrd.img" | python3 "$REPO/tools/cpio-headers.py" > "$WORK/cpio.headers"
    echo "sha256 efi.img: $(sha256sum < "$WORK/efi.img" | cut -c1-64)"
    echo "sha256 eltorito.img: $ELTORITO_SUM"
} > "$OUT/BUILDINFO"
(cd "$OUT" && sha256sum speech-enabled-boot.iso ventoy_grub.cfg speech-enabled-boot speech-enabled-boot.exe > SHA256SUMS)

log "Listo"
ls -la "$OUT/speech-enabled-boot.iso" "$ISO/boot/initrd.img" "$ISO/boot/vmlinuz"
cat "$OUT/SHA256SUMS"
