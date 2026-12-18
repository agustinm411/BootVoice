#!/bin/bash
# Bootvoice — prueba de punta a punta en QEMU (BIOS y UEFI).
#
#  1. Crea un USB virtual con Ventoy, dos ISOs de prueba (alpha, beta) e instala
#     Bootvoice con scripts/install.sh.
#  2. Arranque 1: Bootvoice habla (se graba el audio de intel-hda a WAV),
#     se pulsa Abajo, Enter, Enter -> elige beta y reinicia.
#  3. Arranque 2: debe arrancar beta (one-shot).
#  4. Arranque 3: debe volver Bootvoice; Escape -> pide el menú de Ventoy.
#
# Requiere root, qemu-system-x86, ovmf, grub-mkrescue, exfat-fuse, parted, python3,
# y una compilación previa: scripts/build.sh (por defecto en out/).
# Uso: sudo tests/e2e/e2e_qemu.sh [bios|uefi|all] [dir_build] [dir_trabajo]
set -uo pipefail

MODES=${1:-all}
REPO=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${2:-$REPO/out}
W=${3:-$(mktemp -d)}
VENTOY_VER=${VENTOY_VER:-1.1.19}
OVMF_CODE=${OVMF_CODE:-/usr/share/OVMF/OVMF_CODE_4M.fd}
OVMF_VARS=${OVMF_VARS:-/usr/share/OVMF/OVMF_VARS_4M.fd}
BOOT_TIMEOUT=${BOOT_TIMEOUT:-300}
FAIL=0
mkdir -p "$W/mnt"
[ "$MODES" = all ] && MODES="bios uefi"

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
mkiso alpha; mkiso beta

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
}
mountp1() {
    LOOP=$(losetup -f --show -o $((P1_START*512)) --sizelimit $((P1_SIZE*512)) "$W/usb.img")
    mount.exfat-fuse "$LOOP" "$W/mnt" >/dev/null 2>&1
}
umountp1() { sync; umount "$W/mnt"; losetup -d "$LOOP"; }
getnext() { mountp1; grep -a '^bv_next=' "$W/mnt/bootvoice/grubenv" | cut -d= -f2-; umountp1; }

# ------------------------------------------------------------ QEMU
# qemu_start MODO TAG: arranca en segundo plano; serie en $W/TAG.log, audio en $W/TAG.wav
qemu_start() {
    local mode=$1 tag=$2 fw=()
    if [ "$mode" = uefi ]; then
        cp "$OVMF_VARS" "$W/vars.fd"
        fw=(-drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" -drive if=pflash,format=raw,file="$W/vars.fd")
    fi
    local acc=(); [ -e /dev/kvm ] && acc=(-enable-kvm -cpu host)
    rm -f "$W/mon.sock" "$W/$tag.log" "$W/$tag.wav"
    qemu-system-x86_64 "${acc[@]}" -m 1024 -smp 2 -machine q35 "${fw[@]}" \
        -drive file="$W/usb.img",format=raw,if=none,id=usb \
        -device qemu-xhci -device usb-storage,drive=usb,bootindex=0 \
        -audiodev wav,id=snd0,path="$W/$tag.wav" -device intel-hda -device hda-duplex,audiodev=snd0 \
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
wait_exit() {
    local t=${1:-120} i
    for ((i = 0; i < t; i++)); do kill -0 "$QPID" 2>/dev/null || return 0; sleep 1; done
    kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null; return 1
}
# Comprueba que el WAV no sea silencio (voz real).
wav_has_sound() {
    python3 - "$1" <<'EOF'
import sys, wave, struct
w = wave.open(sys.argv[1])
n = w.getnframes(); ch = w.getnchannels(); sw = w.getsampwidth()
data = w.readframes(n)
if sw != 2 or n == 0:
    print("wav vacío"); sys.exit(1)
vals = struct.unpack("<%dh" % (len(data)//2), data)
loud = sum(1 for v in vals if abs(v) > 1000)
secs = loud / ch / w.getframerate()
print("audio no silencioso: %.1f s" % secs)
sys.exit(0 if secs > 8 else 1)
EOF
}

# ------------------------------------------------------------ prueba
for mode in $MODES; do
    say "===== $mode"
    newusb
    mountp1
    mkdir -p "$W/mnt/iso"; cp "$W/alpha.iso" "$W/beta.iso" "$W/mnt/iso/"
    "$REPO/scripts/install.sh" --from "$OUT" --yes "$W/mnt" >/dev/null || ko "[$mode] instalación"
    umountp1

    # Arranque 1: elegir beta.
    qemu_start "$mode" "$mode-1"
    if wait_for "$mode-1" "BOOTVOICE: 2. Beta"; then ok "[$mode] Bootvoice arrancó y listó las imágenes"
    else ko "[$mode] Bootvoice no arrancó"; kill $QPID 2>/dev/null; continue; fi
    wait_for "$mode-1" "1 de 2, Alpha" 60 && ok "[$mode] anuncia '1 de 2, Alpha'" || ko "[$mode] sin anuncio inicial"
    sleep 25   # dejar terminar la bienvenida completa (se mide el audio)
    mon "sendkey down"
    wait_for "$mode-1" "decir: 2 de 2, Beta" 30 && ok "[$mode] flecha abajo -> '2 de 2, Beta'" || ko "[$mode] flecha abajo"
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

    # Arranque 3: vuelve Bootvoice; Escape -> menú de Ventoy.
    qemu_start "$mode" "$mode-3"
    if wait_for "$mode-3" "1 de 2, Alpha"; then ok "[$mode] volvió a Bootvoice"
    else ko "[$mode] no volvió a Bootvoice"; fi
    sleep 3
    mon "sendkey esc"
    wait_for "$mode-3" "pedido one-shot: VENTOY_MENU" 30 && ok "[$mode] Escape pide el menú de Ventoy" || ko "[$mode] Escape"
    wait_exit 90
    n=$(getnext); [ "$n" = "VENTOY_MENU" ] && ok "[$mode] grubenv bv_next=VENTOY_MENU" || ko "[$mode] grubenv='$n'"
done

say "Trabajo en: $W"
exit $FAIL
