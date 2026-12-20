#!/bin/bash
# Speech-Enabled Boot — Fase 0: prueba del mecanismo one-shot sobre Ventoy real en QEMU.
# Requiere root (losetup), qemu-system-x86, ovmf, grub-pc-bin, grub-efi-amd64-bin,
# grub-common (grub-mkrescue, grub-editenv), xorriso, mtools, exfat-fuse, parted, curl.
# Uso: sudo tests/fase0/oneshot_qemu.sh [directorio_de_trabajo]
set -euo pipefail

VENTOY_VER=${VENTOY_VER:-1.1.19}
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../.." && pwd)
W=${1:-$(mktemp -d)}
mkdir -p "$W/mnt" "$W/isos"
OVMF_CODE=${OVMF_CODE:-/usr/share/OVMF/OVMF_CODE_4M.fd}
OVMF_VARS=${OVMF_VARS:-/usr/share/OVMF/OVMF_VARS_4M.fd}
FAIL=0

# 1. ISOs de prueba: cada una imprime un marcador por el puerto serie y apaga.
mkiso() {
    local n=$1 d="$W/t_$1"
    mkdir -p "$d/boot/grub"
    cat > "$d/boot/grub/grub.cfg" <<EOF
serial --unit=0 --speed=115200
terminal_output --append serial
set timeout=0
menuentry "$n" { echo "MARKER_BOOTED_$n"; sleep 2; halt; }
EOF
    grub-mkrescue -o "$W/isos/$n.iso" "$d" >/dev/null 2>&1
}
for n in speech-enabled-boot alpha beta; do mkiso $n; done

# 2. USB virtual con Ventoy (exFAT por defecto).
if [ ! -d "$W/ventoy-$VENTOY_VER" ]; then
    curl -sSfL -o "$W/ventoy.tgz" \
        "https://github.com/ventoy/Ventoy/releases/download/v$VENTOY_VER/ventoy-$VENTOY_VER-linux.tar.gz"
    tar xzf "$W/ventoy.tgz" -C "$W"
fi
rm -f "$W/usb.img"; truncate -s 1G "$W/usb.img"
L=$(losetup -fP --show "$W/usb.img")
(cd "$W/ventoy-$VENTOY_VER" && printf 'y\ny\n' | bash Ventoy2Disk.sh -I "$L" >/dev/null)
losetup -d "$L"

P1_START=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$2);print $2}')
P1_SIZE=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$4);print $4}')
with_p1() {  # monta la partición de datos, ejecuta "$@", desmonta
    local l; l=$(losetup -f --show -o $((P1_START*512)) --sizelimit $((P1_SIZE*512)) "$W/usb.img")
    mount.exfat-fuse "$l" "$W/mnt" >/dev/null 2>&1
    "$@"; local rc=$?
    sync; umount "$W/mnt"; losetup -d "$l"; return $rc
}
setup_files() {
    mkdir -p "$W/mnt/ventoy" "$W/mnt/speech-enabled-boot" "$W/mnt/iso"
    cp "$W/isos/speech-enabled-boot.iso" "$W/mnt/speech-enabled-boot/"
    cp "$W/isos/alpha.iso" "$W/isos/beta.iso" "$W/mnt/iso/"
    cp "$REPO/ventoy/ventoy_grub.cfg" "$W/mnt/ventoy/"
    cat > "$W/mnt/ventoy/ventoy.json" <<'EOF'
{ "control": [ { "VTOY_DEFAULT_IMAGE": "F6>" }, { "VTOY_MENU_TIMEOUT": "0" } ] }
EOF
    grub-editenv "$W/mnt/speech-enabled-boot/grubenv" create
}
with_p1 setup_files
set_next() { with_p1 grub-editenv "$W/mnt/speech-enabled-boot/grubenv" set "bv_next=$1"; }
get_next() { with_p1 grub-editenv "$W/mnt/speech-enabled-boot/grubenv" list | sed -n 's/^bv_next=//p'; }

boot() {  # boot bios|uefi -> imprime el marcador arrancado
    local fw=()
    if [ "$1" = uefi ]; then
        cp "$OVMF_VARS" "$W/vars.fd"
        fw=(-drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE"
            -drive if=pflash,format=raw,file="$W/vars.fd")
    fi
    local acc=(); [ -e /dev/kvm ] && acc=(-enable-kvm)
    timeout 150 qemu-system-x86_64 "${acc[@]}" -m 1024 -machine q35 "${fw[@]}" \
        -drive file="$W/usb.img",format=raw,if=none,id=usb \
        -device qemu-xhci -device usb-storage,drive=usb,bootindex=0 \
        -display none -serial file:"$W/serial.log" -monitor none -no-reboot >/dev/null 2>&1 || true
    grep -ao 'MARKER_BOOTED_[a-z]*' "$W/serial.log" | head -1 | sed 's/MARKER_BOOTED_//'
}

check() {  # check modo next esperado
    local mode=$1 next=$2 want=$3 got left
    [ -n "$next" ] && set_next "$next"
    got=$(boot "$mode"); left=$(get_next)
    if [ "$got" = "$want" ] && [ -z "$left" ]; then
        echo "OK   [$mode] bv_next='$next' -> $got (grubenv limpio)"
    else
        echo "FAIL [$mode] bv_next='$next' -> '$got' (esperado '$want'), grubenv='$left'"; FAIL=1
    fi
}

for mode in bios uefi; do
    check $mode ""                  speech-enabled-boot   # sin pedido: Speech-Enabled Boot
    check $mode "/iso/alpha.iso"    alpha       # one-shot
    check $mode ""                  speech-enabled-boot   # vuelve a Speech-Enabled Boot
    check $mode "/iso/noexiste.iso" speech-enabled-boot   # destino inexistente: respaldo
done
# VENTOY_MENU se verifica a mano (el menú espera teclado): ver docs/historial/fase0-informe.md
echo "Trabajo en: $W"
exit $FAIL
