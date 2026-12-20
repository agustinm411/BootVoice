#!/bin/bash
# Speech-Enabled Boot — prueba de punta a punta en QEMU (BIOS y UEFI).
#
#  1. Crea un USB virtual con Ventoy, dos ISOs de prueba (alpha, beta) e instala
#     Speech-Enabled Boot con scripts/install.sh.
#  2. Arranque 1: Speech-Enabled Boot habla (se graba el audio de intel-hda a WAV),
#     se pulsa Abajo, Enter, Enter -> elige beta y reinicia.
#  3. Arranque 2: debe arrancar beta (one-shot).
#  4. Arranque 3: debe volver Speech-Enabled Boot; Escape -> pide el menú de Ventoy.
#  Modo "nosound": sin tarjeta de sonido; se graba el altavoz interno (pitidos)
#  y se comprueba que Speech-Enabled Boot siga siendo usable.
#  Modo "local": con un disco interno de prueba (GRUB que escribe una marca),
#  se elige "Arrancar desde el disco interno" y debe arrancar ese disco, en BIOS y UEFI.
#  Modo "otherdisk": un segundo disco (ext4) con gamma.iso. En UEFI Speech-Enabled Boot
#  debe preguntar el disco, listarla ("en otro disco") al elegir "Todos los
#  discos", arrancarla una vez y volver; en BIOS no pregunta ni la lista
#  (Ventoy no la arranca).
#  Modo "bootnext" (UEFI): el disco interno va primero en el orden de arranque
#  y la memoria se elige "con el menú del equipo" (primer arranque con la
#  memoria primero). Al reiniciar debe volver a la memoria (BootNext) y
#  arrancar la imagen elegida, no el disco interno.
#
# Requiere root, qemu-system-x86, ovmf, grub-mkrescue, exfat-fuse, parted, python3,
# dosfstools, mtools,
# y una compilación previa: scripts/build.sh (por defecto en out/).
# Uso: sudo [FS=exfat|ntfs|fat32|ext4] tests/e2e/e2e_qemu.sh [bios|uefi|nosound|local|all] [dir_build] [dir_trabajo]
#  FS: sistema de archivos de la partición de datos (por defecto exfat, el de
#  Ventoy). Para ntfs hace falta ntfs-3g; para fat32, dosfstools y mtools.
set -uo pipefail

MODES=${1:-all}
REPO=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${2:-$REPO/out}
W=${3:-$(mktemp -d)}
VENTOY_VER=${VENTOY_VER:-1.1.19}
OVMF_CODE=${OVMF_CODE:-/usr/share/OVMF/OVMF_CODE_4M.fd}
OVMF_VARS=${OVMF_VARS:-/usr/share/OVMF/OVMF_VARS_4M.fd}
BOOT_TIMEOUT=${BOOT_TIMEOUT:-300}
FS=${FS:-exfat}
export MTOOLS_SKIP_CHECK=1
FAIL=0
mkdir -p "$W/mnt"
[ "$MODES" = all ] && MODES="bios uefi nosound local bootnext otherdisk"

say() { printf '%s\n' "$*"; }
ok() { say "OK   $*"; }
ko() { say "FAIL $*"; FAIL=1; }

# ------------------------------------------------------------ preparación
mkiso() {
    local n=$1 d="$W/t_$1"
    mkdir -p "$d/boot/grub"
    printf '%s\n' 'serial --unit=0 --speed=115200' 'terminal_output --append serial' 'set timeout=0' \
        "menuentry \"$n\" { echo \"MARKER_BOOTED_$n\"; sleep 2; halt; }" > "$d/boot/grub/grub.cfg"
    grub-mkrescue -o "$W/$n.iso" "$d" >/dev/null 2>&1
}
mkiso alpha; mkiso beta; mkiso gamma

if [ ! -d "$W/ventoy-$VENTOY_VER" ]; then
    curl -sSfL -o "$W/ventoy.tgz" \
        "https://github.com/ventoy/Ventoy/releases/download/v$VENTOY_VER/ventoy-$VENTOY_VER-linux.tar.gz" || exit 1
    tar xzf "$W/ventoy.tgz" -C "$W"
fi

newusb() {
    rm -f "$W/usb.img"; truncate -s 1G "$W/usb.img"
    local l; l=$(losetup -fP --show "$W/usb.img")
    (cd "$W/ventoy-$VENTOY_VER" && printf 'y\ny\n' | bash Ventoy2Disk.sh -I "$l" >/dev/null 2>&1)
    losetup -d "$l"
    P1_START=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$2);print $2}')
    P1_SIZE=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$4);print $4}')
    [ "$FS" = exfat ] && return
    l=$(losetup -f --show -o $((P1_START*512)) --sizelimit $((P1_SIZE*512)) "$W/usb.img")
    case $FS in
        ntfs) mkfs.ntfs -Q -F -L Ventoy "$l" >/dev/null 2>&1 ;;
        fat32) mkfs.vfat -F 32 -n VENTOY "$l" >/dev/null ;;
        ext4) mkfs.ext4 -q -F -L Ventoy "$l" ;;
    esac
    losetup -d "$l"
}
mountp1() {
    LOOP=$(losetup -f --show -o $((P1_START*512)) --sizelimit $((P1_SIZE*512)) "$W/usb.img")
    case $FS in
        exfat) mount.exfat-fuse "$LOOP" "$W/mnt" >/dev/null 2>&1 ;;
        ntfs) ntfs-3g "$LOOP" "$W/mnt" ;;
        # fusefat no escribe bien y la máquina de pruebas puede no tener vfat:
        # se copia el contenido con mtools y se vuelve a escribir al desmontar.
        fat32) rm -rf "${W:?}/mnt"; mkdir -p "$W/mnt"
               mcopy -s -n -i "$LOOP" '::/*' "$W/mnt/" 2>/dev/null || true ;;
        ext4) mount -t ext4 "$LOOP" "$W/mnt" ;;
    esac
}
umountp1() {
    sync
    if [ "$FS" = fat32 ]; then
        mkfs.vfat -F 32 -n VENTOY "$LOOP" >/dev/null
        if [ -n "$(ls -A "$W/mnt")" ]; then mcopy -s -i "$LOOP" "$W/mnt"/* ::/; fi
    else
        umount "$W/mnt"
    fi
    losetup -d "$LOOP"
}
getnext() { mountp1; grep -a '^bv_next=' "$W/mnt/speech-enabled-boot/grubenv" | cut -d= -f2-; umountp1; }

# ------------------------------------------------------------ QEMU
# Disco interno de prueba: MBR con una partición FAT32 (tipo EF), GRUB para
# BIOS en el MBR y GRUB para UEFI en /EFI/BOOT/BOOTX64.EFI. Ambos escriben
# MARKER_LOCALDISK por el puerto serie y apagan.
mkdisk() {
    [ -f "$W/disk.img" ] && return
    local cfg="$W/disk.cfg"
    printf '%s\n' 'serial --unit=0 --speed=115200' 'terminal_output --append serial' \
        'echo MARKER_LOCALDISK' 'sleep 2' 'halt' > "$cfg"
    truncate -s 64M "$W/disk.img"
    parted -s "$W/disk.img" mklabel msdos mkpart primary fat32 1MiB 100% set 1 esp on
    # Sin montar (el núcleo de la máquina de pruebas puede no tener vfat): mtools.
    mkfs.vfat -F 32 --offset 2048 "$W/disk.img" $((63 * 1024)) >/dev/null
    grub-mkstandalone -O x86_64-efi -o "$W/BOOTX64.EFI" "boot/grub/grub.cfg=$cfg"
    mmd -i "$W/disk.img@@1M" ::/EFI ::/EFI/BOOT
    mcopy -i "$W/disk.img@@1M" "$W/BOOTX64.EFI" ::/EFI/BOOT/
    # BIOS: boot.img en el MBR y core.img (con la configuración dentro) detrás.
    grub-mkimage -O i386-pc -p '(hd0,msdos1)/boot/grub' -c "$cfg" -o "$W/core.img" \
        biosdisk part_msdos fat serial terminal echo sleep halt
    python3 - "$W/disk.img" /usr/lib/grub/i386-pc/boot.img "$W/core.img" <<'PY'
import sys, struct
disk, boot, core = sys.argv[1:]
b = open(boot, "rb").read()
c = bytearray(open(core, "rb").read())
n = (len(c) + 511) // 512
c += b"\0" * (n * 512 - len(c))
# Lista de bloques de diskboot (final del primer sector): inicio 2, n-1 sectores.
_, _, seg = struct.unpack_from("<QHH", c, 500)
struct.pack_into("<QHH", c, 500, 2, n - 1, seg)
with open(disk, "r+b") as f:
    mbr = bytearray(f.read(512))
    mbr[:440] = b[:440]
    f.seek(0); f.write(mbr)
    f.seek(512); f.write(c)
PY
}

# qemu_start MODO TAG: arranca en segundo plano; serie en $W/TAG.log, audio en $W/TAG.wav
qemu_start() {
    local mode=$1 tag=$2 fw=()
    if [ "$mode" = uefi ]; then
        [ -n "${KEEP_VARS:-}" ] || cp "$OVMF_VARS" "$W/vars.fd"
        fw=(-drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" -drive if=pflash,format=raw,file="$W/vars.fd")
    fi
    local acc=(); [ -e /dev/kvm ] && acc=(-enable-kvm -cpu host)
    local disk=() ub=0 db=1
    [ -n "${DISK_FIRST:-}" ] && ub=1 db=0
    [ -n "${WITH_DISK:-}" ] && disk=(-drive file="$W/disk.img",format=raw,if=none,id=hd -device ide-hd,drive=hd,bus=ide.0,"bootindex=$db")
    [ -n "${WITH_OTHER:-}" ] && disk+=(-drive file="$W/other.img",format=raw,if=none,id=od -device ide-hd,drive=od,bus=ide.1,bootindex=2)
    rm -f "$W/mon.sock" "$W/$tag.log" "$W/$tag.wav"
    local snd=(-machine q35 -device intel-hda -device hda-duplex,audiodev=snd0)
    [ "$mode" = nosound ] && snd=(-machine q35,pcspk-audiodev=snd0)
    qemu-system-x86_64 "${acc[@]}" -m 1024 -smp 2 "${snd[@]}" "${fw[@]}" \
        -drive file="$W/usb.img",format=raw,if=none,id=usb \
        -device qemu-xhci -device usb-storage,drive=usb,bootindex=$ub "${disk[@]}" \
        -audiodev wav,id=snd0,path="$W/$tag.wav" \
        -display none -serial file:"$W/$tag.log" -monitor unix:"$W/mon.sock",server,nowait \
        -no-reboot >/dev/null 2>&1 &
    QPID=$!
}
mon() { python3 -c '
import socket,sys,time
s=socket.socket(socket.AF_UNIX); s.connect(sys.argv[1])
for c in sys.argv[2:]:
    s.send((c+"\n").encode()); time.sleep(0.4)
time.sleep(0.3)' "$W/mon.sock" "$@"; }
# espera un texto en el registro serie
wait_for() {
    local tag=$1 pat=$2 t=${3:-$BOOT_TIMEOUT} i
    for ((i = 0; i < t; i++)); do
        grep -aq -- "$pat" "$W/$tag.log" 2>/dev/null && return 0
        kill -0 "$QPID" 2>/dev/null || { grep -aq -- "$pat" "$W/$tag.log" 2>/dev/null; return; }
        sleep 1
    done
    return 1
}
# muestra el final del registro serie (para ver por qué falló)
show_log() { say "----- $1.log (final)"; grep -a "SEB\|MARKER\|error" "$W/$1.log" 2>/dev/null | tail -n 25; }
wait_exit() {
    local t=${1:-120} i
    for ((i = 0; i < t; i++)); do kill -0 "$QPID" 2>/dev/null || return 0; sleep 1; done
    kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null; return 1
}
# Comprueba que el WAV no sea silencio (voz real).
wav_has_sound() {
    python3 - "$1" <<'EOF'
import sys, wave, struct, math
w = wave.open(sys.argv[1])
n, ch, rate = w.getnframes(), w.getnchannels(), w.getframerate()
if w.getsampwidth() != 2 or n == 0:
    print("wav vacío"); sys.exit(1)
d = struct.unpack("<%dh" % (n * ch), w.readframes(n))
win = int(rate * 0.02) * ch
act = sum(1 for i in range(0, len(d) - win, win)
          if math.sqrt(sum(x * x for x in d[i:i + win]) / win) > 300)
secs = act * 0.02
print("voz activa: %.1f s de %.1f s" % (secs, n / rate))
# La bienvenida completa dura unos 15 s a velocidad 160.
sys.exit(0 if secs > 8 else 1)
EOF
}

# Cuenta los tonos distintos del altavoz interno. QEMU solo graba mientras
# suena (sin silencios), así que se detectan cambios de frecuencia.
count_beeps() {
    python3 - "$1" <<'EOF'
import sys, wave, struct
w = wave.open(sys.argv[1])
n, ch, rate = w.getnframes(), w.getnchannels(), w.getframerate()
mono = struct.unpack("<%dh" % (n * ch), w.readframes(n))[::ch] if n else ()
win = int(rate * 0.02)
segs, last = 0, None
for i in range(0, len(mono) - win, win):
    s = mono[i:i + win]
    f = sum(1 for a, b in zip(s, s[1:]) if (a < 0) != (b < 0)) * rate / (2 * win)
    if f < 50:
        continue
    if last is None or abs(f - last) / last > 0.15:
        segs += 1
    last = f
print(segs)
EOF
}

nosound_test() {
    say "===== nosound (BIOS, sin tarjeta de sonido)"
    newusb
    mountp1
    mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/beta.iso" "$W/mnt/iso/"
    "$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "[nosound] instalación"
    umountp1
    qemu_start nosound nosound-1
    wait_for nosound-1 "1 de 3, Alpha" || { ko "[nosound] Speech-Enabled Boot no arrancó"; kill $QPID; return; }
    grep -aq "sin audio" "$W/nosound-1.log" && ok "[nosound] detectó que no hay audio" || ko "[nosound] no avisó la falta de audio"
    sleep 3
    mon "sendkey down"; sleep 2; mon "sendkey down"; sleep 2; mon "sendkey down"; sleep 2; mon "sendkey ret"; sleep 2; mon "sendkey esc"
    wait_for nosound-1 "decir: Cancelado. 3 de 3, Arrancar desde el disco interno" 30 && ok "[nosound] navegación sin voz" || ko "[nosound] navegación"
    sleep 2
    kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null
    b=$(count_beeps "$W/nosound-1.wav")
    # GRUB (2) + inicio (2) + entrada (1) + movimiento (1) + fin (1) + confirmación (2) + cancelado (1)
    [ "${b:-0}" -ge 10 ] && ok "[nosound] tonos del altavoz interno: $b" || ko "[nosound] tonos: ${b:-0}"
}

# Elegir "Arrancar desde el disco interno" y comprobar que arranca el disco.
local_test() {
    local fw
    mkdisk
    for fw in bios uefi; do
        say "===== local ($fw)"
        newusb
        mountp1
        mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/mnt/iso/"
        "$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "[local $fw] instalación"
        umountp1
        WITH_DISK=1 qemu_start "$fw" "local-$fw-1"
        if [ "$fw" = uefi ]; then
            # En UEFI el disco interno (FAT32) se ofrece en la pregunta del disco.
            wait_for "local-$fw-1" "decir: .*1 de 3, Memoria Ventoy" || { ko "[local $fw] no preguntó el disco"; show_log "local-$fw-1"; kill $QPID 2>/dev/null; continue; }
            sleep 2; mon "sendkey ret"
        fi
        wait_for "local-$fw-1" "1 de 2, Alpha" || { ko "[local $fw] Speech-Enabled Boot no arrancó"; kill $QPID 2>/dev/null; continue; }
        sleep 3
        mon "sendkey end"
        wait_for "local-$fw-1" "decir: 2 de 2, Arrancar desde el disco interno" 30 && ok "[local $fw] Fin -> disco interno" || ko "[local $fw] Fin"
        mon "sendkey ret"; sleep 1; mon "sendkey ret"
        wait_for "local-$fw-1" "pedido one-shot: LOCAL_DISK" 30 && ok "[local $fw] pedido LOCAL_DISK" || ko "[local $fw] pedido"
        wait_exit 90
        WITH_DISK=1 qemu_start "$fw" "local-$fw-2"
        wait_for "local-$fw-2" "MARKER_LOCALDISK" 180 && ok "[local $fw] arrancó el disco interno" || ko "[local $fw] no arrancó el disco interno"
        wait_exit 60
        n=$(getnext); [ -z "$n" ] && ok "[local $fw] grubenv limpio" || ko "[local $fw] grubenv='$n'"
    done
}

# La memoria elegida con el menú de arranque del equipo: al reiniciar debe
# volver a ella aunque el disco interno vaya primero.
bootnext_test() {
    say "===== bootnext (UEFI, disco interno primero)"
    mkdisk
    newusb
    mountp1
    mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/mnt/iso/"
    "$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "[bootnext] instalación"
    umountp1
    # Arranque 1: la memoria primero (como si se eligiera con F12).
    WITH_DISK=1 qemu_start uefi bootnext-1
    wait_for bootnext-1 "decir: .*1 de 3, Memoria Ventoy" && { sleep 2; mon "sendkey ret"; }
    wait_for bootnext-1 "1 de 2, Alpha" || { ko "[bootnext] Speech-Enabled Boot no arrancó"; kill $QPID 2>/dev/null; return; }
    sleep 3
    mon "sendkey ret"; sleep 1; mon "sendkey ret"
    wait_for bootnext-1 "pedido one-shot: /iso/alpha.iso" 30 && ok "[bootnext] pedido alpha" || ko "[bootnext] pedido"
    wait_for bootnext-1 "BootNext = Boot" 30 && ok "[bootnext] escribió BootNext" || ko "[bootnext] no escribió BootNext"
    wait_exit 90
    # Arranque 2: el disco interno primero; BootNext debe llevar a la memoria.
    KEEP_VARS=1 DISK_FIRST=1 WITH_DISK=1 qemu_start uefi bootnext-2
    wait_for bootnext-2 "MARKER_BOOTED_alpha\|MARKER_LOCALDISK" 180
    if grep -aq MARKER_BOOTED_alpha "$W/bootnext-2.log"; then ok "[bootnext] volvió a la memoria y arrancó alpha"
    else ko "[bootnext] arrancó el disco interno en vez de la memoria"; fi
    wait_exit 60
    # Arranque 3: sin BootNext, manda el orden normal (disco interno).
    KEEP_VARS=1 DISK_FIRST=1 WITH_DISK=1 qemu_start uefi bootnext-3
    wait_for bootnext-3 "MARKER_LOCALDISK" 180 && ok "[bootnext] BootNext vale una sola vez" || ko "[bootnext] el tercer arranque no fue al disco interno"
    wait_exit 60
}

# Otro disco con una imagen: partición ext4 (sin montar: mkfs.ext4 -d).
# Lleva bootindex: OVMF solo conecta los discos que están en el orden de
# arranque, y sin eso GRUB no lo ve.
mkother() {
    rm -rf "$W/otro" "$W/other.img"
    mkdir -p "$W/otro/isos"; cp "$W/gamma.iso" "$W/otro/isos/"
    truncate -s 64M "$W/other.img"
    parted -s "$W/other.img" mklabel gpt mkpart datos ext4 1MiB 100%
    mkfs.ext4 -q -F -E offset=1048576 -L OTRO -d "$W/otro" "$W/other.img" 60M
}

otherdisk_test() {
    local fw
    mkother
    for fw in bios uefi; do
        say "===== otherdisk ($fw)"
        newusb
        mountp1
        mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/mnt/iso/"
        "$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "[otherdisk $fw] instalación"
        umountp1
        WITH_OTHER=1 qemu_start "$fw" "otherdisk-$fw-1"
        if [ "$fw" = bios ]; then
            wait_for "otherdisk-$fw-1" "1 de 2, Alpha" && ok "[otherdisk bios] no lista otras unidades" || { ko "[otherdisk bios] lista"; show_log "otherdisk-$fw-1"; }
            kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null
            continue
        fi
        wait_for "otherdisk-$fw-1" "decir: .*¿En qué disco busco las imágenes?.*1 de 3, Memoria Ventoy" || { ko "[otherdisk $fw] no preguntó el disco"; show_log "otherdisk-$fw-1"; kill $QPID 2>/dev/null; continue; }
        ok "[otherdisk $fw] pregunta el disco"
        sleep 2; mon "sendkey down"
        wait_for "otherdisk-$fw-1" "decir: 2 de 3, Disco interno, QEMU HARDDISK" 30 && ok "[otherdisk $fw] nombra el disco interno" || { ko "[otherdisk $fw] nombre del disco"; show_log "otherdisk-$fw-1"; }
        mon "sendkey end"; sleep 1; mon "sendkey ret"
        wait_for "otherdisk-$fw-1" "1 de 3, Alpha" || { ko "[otherdisk $fw] no listó todos los discos"; show_log "otherdisk-$fw-1"; kill $QPID 2>/dev/null; continue; }
        grep -aq "otra unidad .*: 1 imágenes" "$W/otherdisk-$fw-1.log" && ok "[otherdisk $fw] encontró la imagen del otro disco" || ko "[otherdisk $fw] no revisó el otro disco"
        sleep 3
        mon "sendkey down"
        wait_for "otherdisk-$fw-1" "decir: 2 de 3, Gamma, en otro disco" 30 && ok "[otherdisk $fw] anuncia 'Gamma, en otro disco'" || ko "[otherdisk $fw] anuncio"
        mon "sendkey ret"; sleep 1; mon "sendkey ret"
        wait_for "otherdisk-$fw-1" "pedido one-shot: DRIVE:" 30 && ok "[otherdisk $fw] pedido DRIVE" || ko "[otherdisk $fw] pedido"
        wait_exit 90
        WITH_OTHER=1 qemu_start "$fw" "otherdisk-$fw-2"
        wait_for "otherdisk-$fw-2" "MARKER_BOOTED_gamma" 180 && ok "[otherdisk $fw] arrancó gamma desde el otro disco" || { ko "[otherdisk $fw] no arrancó gamma"; show_log "otherdisk-$fw-2"; }
        wait_exit 60
        WITH_OTHER=1 qemu_start "$fw" "otherdisk-$fw-3"
        wait_for "otherdisk-$fw-3" "decir: .*3 de 3, Todos los discos" && ok "[otherdisk $fw] recordó 'Todos los discos'" || ko "[otherdisk $fw] no recordó el disco"
        sleep 2; mon "sendkey ret"
        wait_for "otherdisk-$fw-3" "decir: .*de 3, Gamma, en otro disco" && ok "[otherdisk $fw] volvió a Speech-Enabled Boot" || ko "[otherdisk $fw] no volvió a Speech-Enabled Boot"
        grep -a "arranque anterior falló" "$W/otherdisk-$fw-3.log"
        kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null
    done
}

# ------------------------------------------------------------ prueba
for mode in $MODES; do
    if [ "$mode" = otherdisk ]; then otherdisk_test; continue; fi
    if [ "$mode" = bootnext ]; then bootnext_test; continue; fi
    if [ "$mode" = nosound ]; then nosound_test; continue; fi
    if [ "$mode" = local ]; then local_test; continue; fi
    say "===== $mode ($FS)"
    newusb
    mountp1
    mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/beta.iso" "$W/mnt/iso/"
    "$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "[$mode] instalación"
    umountp1

    # Arranque 1: elegir beta.
    qemu_start "$mode" "$mode-1"
    if wait_for "$mode-1" "SEB: 3. Arrancar desde el disco interno"; then ok "[$mode] Speech-Enabled Boot arrancó y listó las imágenes"
    else ko "[$mode] Speech-Enabled Boot no arrancó"; kill $QPID 2>/dev/null; continue; fi
    wait_for "$mode-1" "1 de 3, Alpha" 60 && ok "[$mode] anuncia '1 de 3, Alpha'" || ko "[$mode] sin anuncio inicial"
    sleep 25   # dejar terminar la bienvenida completa (se mide el audio)
    mon "sendkey down"
    wait_for "$mode-1" "decir: 2 de 3, Beta" 30 && ok "[$mode] flecha abajo -> '2 de 3, Beta'" || ko "[$mode] flecha abajo"
    mon "sendkey ret"
    wait_for "$mode-1" "decir: ¿Arrancar Beta?" 30 && ok "[$mode] pide confirmación" || ko "[$mode] confirmación"
    mon "sendkey ret"
    wait_for "$mode-1" "pedido one-shot: /iso/beta.iso" 30 && ok "[$mode] pedido one-shot escrito" || ko "[$mode] pedido"
    wait_exit 90 && ok "[$mode] reinició" || ko "[$mode] no reinició"
    wav_has_sound "$W/$mode-1.wav" && ok "[$mode] hubo voz por intel-hda" || ko "[$mode] sin voz"
    n=$(getnext); [ "$n" = "/iso/beta.iso" ] && ok "[$mode] grubenv bv_next=$n" || ko "[$mode] grubenv='$n'"

    # Arranque 2: beta, una sola vez.
    qemu_start "$mode" "$mode-2"
    wait_for "$mode-2" "MARKER_BOOTED_beta" 180 && ok "[$mode] arrancó beta" || ko "[$mode] no arrancó beta"
    wait_exit 60
    n=$(getnext); [ -z "$n" ] && ok "[$mode] grubenv limpio tras el one-shot" || ko "[$mode] grubenv='$n'"

    # Arranque 3: vuelve Speech-Enabled Boot, en la última imagen elegida; Escape ->
    # menú de Ventoy.
    qemu_start "$mode" "$mode-3"
    if wait_for "$mode-3" "decir: .*2 de 3, Beta"; then ok "[$mode] volvió a Speech-Enabled Boot, en la última elegida (Beta)"
    else ko "[$mode] no volvió a Speech-Enabled Boot en Beta"; fi
    sleep 3
    # Manual hablado: F1 lo abre, flecha abajo lee, Escape lo cierra.
    mon "sendkey f1"
    wait_for "$mode-3" "decir: Manual de usuario, [0-9]* secciones" 30 && ok "[$mode] F1 abre el manual" || ko "[$mode] F1"
    mon "sendkey down"
    wait_for "$mode-3" "decir: Versión " 30 && ok "[$mode] el manual se lee por párrafos" || ko "[$mode] párrafo del manual"
    mon "sendkey esc"
    wait_for "$mode-3" "decir: Manual cerrado. 2 de 3, Beta" 30 && ok "[$mode] Escape cierra el manual" || ko "[$mode] cerrar el manual"
    sleep 1
    mon "sendkey esc"
    wait_for "$mode-3" "pedido one-shot: VENTOY_MENU" 30 && ok "[$mode] Escape pide el menú de Ventoy" || ko "[$mode] Escape"
    wait_exit 90
    n=$(getnext); [ "$n" = "VENTOY_MENU" ] && ok "[$mode] grubenv bv_next=VENTOY_MENU" || ko "[$mode] grubenv='$n'"
done

say "Trabajo en: $W"
exit $FAIL
