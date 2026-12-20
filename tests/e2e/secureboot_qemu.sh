#!/bin/bash
# Speech-Enabled Boot — prueba con Secure Boot en QEMU (OVMF con las claves de Microsoft).
#
#  1. USB virtual con Ventoy (soporte de Secure Boot, el valor por defecto) y
#     Speech-Enabled Boot instalado.
#  2. Primer arranque: shim muestra el error de verificación y MokManager.
#     Se registra la clave de Ventoy SOLO con teclas, en el orden que describe
#     la guía (docs/secure-boot.md): Enter, Enter, Abajo Enter, Enter,
#     Abajo×3 Enter, Abajo Enter, Abajo Enter, Enter.
#  3. Tras reiniciar, Speech-Enabled Boot debe arrancar y hablar con Secure Boot activo.
#
# Requiere root, qemu-system-x86, ovmf (OVMF_CODE_4M.ms.fd y OVMF_VARS_4M.ms.fd),
# exfat-fuse, parted, python3 y una compilación previa (por defecto out/).
# Uso: sudo tests/e2e/secureboot_qemu.sh [dir_build] [dir_trabajo]
set -uo pipefail

REPO=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${1:-$REPO/out}
W=${2:-$(mktemp -d)}
VENTOY_VER=${VENTOY_VER:-1.1.19}
OVMF_CODE=${OVMF_CODE:-/usr/share/OVMF/OVMF_CODE_4M.ms.fd}
OVMF_VARS=${OVMF_VARS:-/usr/share/OVMF/OVMF_VARS_4M.ms.fd}
FAIL=0
ok() { echo "OK   $*"; }
ko() { echo "FAIL $*"; FAIL=1; }
mkdir -p "$W/mnt"

if [ ! -d "$W/ventoy-$VENTOY_VER" ]; then
    curl -sSfL --retry 4 -o "$W/ventoy.tgz" \
        "https://github.com/ventoy/Ventoy/releases/download/v$VENTOY_VER/ventoy-$VENTOY_VER-linux.tar.gz" || exit 1
    tar xzf "$W/ventoy.tgz" -C "$W"
fi

# Memoria con Ventoy y Speech-Enabled Boot.
rm -f "$W/usb.img"; truncate -s 512M "$W/usb.img"
l=$(losetup -fP --show "$W/usb.img")
(cd "$W/ventoy-$VENTOY_VER" && printf 'y\ny\n' | bash Ventoy2Disk.sh -I "$l" >/dev/null 2>&1)
losetup -d "$l"
P1=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$2);print $2}')
l=$(losetup -f --show -o $((P1 * 512)) "$W/usb.img")
mount.exfat-fuse "$l" "$W/mnt" >/dev/null 2>&1
"$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "instalación"
sync; umount "$W/mnt"; losetup -d "$l"

cp "$OVMF_VARS" "$W/vars.fd"
rm -f "$W/mon.sock" "$W/sb.log"
acc=(); [ -e /dev/kvm ] && acc=(-enable-kvm -cpu host)
qemu-system-x86_64 "${acc[@]}" -m 1024 -smp 2 -machine q35,smm=on \
    -global driver=cfi.pflash01,property=secure,value=on \
    -drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" -drive if=pflash,format=raw,file="$W/vars.fd" \
    -drive file="$W/usb.img",format=raw,if=none,id=usb -device qemu-xhci -device usb-storage,drive=usb,bootindex=0 \
    -device intel-hda -device hda-duplex,audiodev=snd0 -audiodev none,id=snd0 \
    -display none -serial file:"$W/sb.log" -monitor unix:"$W/mon.sock",server,nowait >/dev/null 2>&1 &
QPID=$!
mon() { python3 -c '
import socket,sys,time
s=socket.socket(socket.AF_UNIX); s.connect(sys.argv[1])
for c in sys.argv[2:]:
    s.send((c+"\n").encode()); time.sleep(1.5)' "$W/mon.sock" "$@"; }
wait_for() {
    local pat=$1 t=$2 i
    for ((i = 0; i < t; i++)); do
        grep -aq -- "$pat" "$W/sb.log" 2>/dev/null && return 0
        sleep 1
    done
    return 1
}

# El error de shim y MokManager salen también por el puerto serie.
wait_for "Verification failed" 180 && ok "shim pide registrar la clave" || ko "no apareció el aviso de shim"
mon "sendkey ret"
wait_for "Press any key to perform MOK management" 30 || ko "no apareció MokManager"
mon "sendkey ret"                                   # entrar a MokManager
mon "sendkey down" "sendkey ret"                    # Enroll key from disk
mon "sendkey ret"                                   # volumen VTOYEFI
mon "sendkey down" "sendkey down" "sendkey down" "sendkey ret"   # ENROLL_THIS_KEY_IN_MOKMANAGER.cer
mon "sendkey down" "sendkey ret"                    # Continue
mon "sendkey down" "sendkey ret"                    # Yes
mon "sendkey ret"                                   # Reboot
wait_for "SEB: memoria montada" 300 && ok "Speech-Enabled Boot arrancó con Secure Boot" || ko "Speech-Enabled Boot no arrancó con Secure Boot"
wait_for "decir: .*1 de " 60 && ok "Speech-Enabled Boot habla" || ko "sin anuncio"
grep -aq "prohibited by secure boot policy" "$W/sb.log" && ko "GRUB rechazó módulos (sin firma)"
kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null
echo "Trabajo en: $W"
exit $FAIL
