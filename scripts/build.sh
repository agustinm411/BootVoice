#!/bin/bash
# Bootvoice — construye bootvoice.iso (BIOS + UEFI, x86_64). GPLv3.
#
# Requisitos (Ubuntu/Debian): go (>= 1.24), gcc, curl, zstd, cpio, kmod,
#   grub-common, grub-pc-bin, grub-efi-amd64-bin, xorriso, mtools, binutils,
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
export SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git -C "$REPO" log -1 --format=%ct 2>/dev/null || echo 1734480000)}
export TZ=UTC LC_ALL=C
LIBDIR=usr/lib/x86_64-linux-gnu

log() { printf '\n==> %s\n' "$*"; }
need() { for c in "$@"; do command -v "$c" >/dev/null || { echo "falta: $c" >&2; exit 1; }; done; }
need go gcc curl zstd cpio depmod grub-mkrescue xorriso objdump sha256sum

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
    -ldflags="-s -w -buildid=" -o "$ROOT/usr/bin/bootvoice" ./cmd/bootvoice)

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
    local f=$1 rel name deps d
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
log "Generando bootvoice.iso"
find "$ISO" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
# grub-mkrescue incrusta un UUID tomado de la hora actual: se fija con faketime.
# mtools deja memoria sin inicializar en el relleno de efi.img: sin ASLR
# (setarch -R) esos bytes son siempre iguales.
MKRESCUE=(grub-mkrescue)
if command -v faketime >/dev/null; then
    MKRESCUE=(setarch "$(uname -m)" -R faketime -f "@$(date -u -d "@$SOURCE_DATE_EPOCH" '+%Y-%m-%d %H:%M:%S')" grub-mkrescue)
else
    echo "aviso: sin faketime la ISO no será idéntica byte a byte entre compilaciones" >&2
fi
"${MKRESCUE[@]}" -o "$OUT/bootvoice.iso" "$ISO" -- \
    -volid BOOTVOICE -volume_date all_file_dates "=$SOURCE_DATE_EPOCH" \
    -volume_date uuid "$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y%m%d%H%M%S00)" >/dev/null 2>&1
cp "$REPO/ventoy/ventoy_grub.cfg" "$OUT/ventoy_grub.cfg"
cp "$ROOT/usr/bin/bootvoice" "$OUT/bootvoice"   # para el instalador (x86_64)
(cd "$OUT" && sha256sum bootvoice.iso ventoy_grub.cfg bootvoice > SHA256SUMS)

log "Listo"
ls -la "$OUT/bootvoice.iso" "$ISO/boot/initrd.img" "$ISO/boot/vmlinuz"
cat "$OUT/SHA256SUMS"
