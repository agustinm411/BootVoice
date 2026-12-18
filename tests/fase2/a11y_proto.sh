#!/bin/bash
# Bootvoice — Fase 2A-1: prototipo de accesibilidad en la ISO destino.
#
# Prueba que conf_replace de Ventoy, usado desde el despachador one-shot de
# Bootvoice, hace arrancar cada ISO directamente en su modo hablado.
# Se graba el audio (intel-hda) y la pantalla para comprobar que hay voz.
#
# Uso: sudo tests/fase2/a11y_proto.sh DIR_ISOS DIR_BUILD DIR_TRABAJO [bios|uefi] [iso...]
#   DIR_ISOS debe tener arch.iso, debian.iso y/o ubuntu.iso.
set -uo pipefail
ISOS=$1; OUT=$2; W=$3; MODE=${4:-uefi}; shift 4 || true
LIST=${*:-arch debian ubuntu}
REPO=$(cd "$(dirname "$0")/../.." && pwd)
VENTOY_VER=${VENTOY_VER:-1.1.19}
OVMF_CODE=/usr/share/OVMF/OVMF_CODE_4M.fd
OVMF_VARS=/usr/share/OVMF/OVMF_VARS_4M.fd
mkdir -p "$W/mnt" "$W/isomnt"

if [ ! -d "$W/ventoy-$VENTOY_VER" ]; then
    curl -sSfL -o "$W/ventoy.tgz" \
        "https://github.com/ventoy/Ventoy/releases/download/v$VENTOY_VER/ventoy-$VENTOY_VER-linux.tar.gz" || exit 1
    tar xzf "$W/ventoy.tgz" -C "$W"
fi

# ---------------------------------------------------------------- USB
set -e
rm -f "$W/usb.img"; truncate -s 12G "$W/usb.img"
L=$(losetup -fP --show "$W/usb.img")
(cd "$W/ventoy-$VENTOY_VER" && printf 'y\ny\n' | bash Ventoy2Disk.sh -I "$L" >/dev/null 2>&1)
losetup -d "$L"
P1S=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$2);print $2}')
P1N=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$4);print $4}')
mountp1() { LOOP=$(losetup -f --show -o $((P1S*512)) --sizelimit $((P1N*512)) "$W/usb.img"); mount.exfat-fuse "$LOOP" "$W/mnt" >/dev/null 2>&1; }
umountp1() { sync; umount "$W/mnt"; losetup -d "$LOOP"; }

mountp1
mkdir -p "$W/mnt/iso" "$W/mnt/bootvoice/a11y"
for n in $LIST; do cp "$ISOS/$n.iso" "$W/mnt/iso/"; done
"$REPO/scripts/install.sh" --from "$OUT" --yes "$W/mnt" >/dev/null || exit 1
A=$W/mnt/bootvoice/a11y

# Extrae un archivo de la ISO (xorriso; no hace falta iso9660 en el kernel).
isofile() {
    rm -f "$W/isomnt/f"
    xorriso -osirrox on -indev "$ISOS/$1.iso" -extract "$2" "$W/isomnt/f" >/dev/null 2>&1 \
        || { echo "no se pudo extraer $2 de $1.iso" >&2; exit 1; }
    cat "$W/isomnt/f"
}

CR=""  # entradas conf_replace
INJ="" # entradas injection
add_inj() { INJ="$INJ{\"image\":\"/iso/$1.iso\",\"archive\":\"/bootvoice/a11y/$2\"},"; }
# $4 opcional: "img" > 0 sustituye también dentro de la imagen EFI embebida
# (systemd-boot de Arch lee loader.conf de esa imagen FAT, no del ISO9660).
add_cr() { CR="$CR{\"iso\":\"/iso/$1.iso\",\"org\":\"$2\",\"new\":\"/bootvoice/a11y/$3\"${4:+,\"img\":$4}},"; }

for n in $LIST; do
case $n in
arch)
    # BIOS (syslinux): entrada por defecto "archspeech", 1 s.
    isofile arch /boot/syslinux/archiso_sys.cfg \
        | sed 's/^DEFAULT arch$/DEFAULT archspeech/; s/^TIMEOUT .*/TIMEOUT 10/' > "$A/arch-sys.cfg"
    # UEFI (systemd-boot): entrada por defecto "with speech", 1 s.
    isofile arch /loader/loader.conf \
        | sed 's/^timeout .*/timeout 1/; s/^default .*/default 02-archiso-speech-linux.conf/' > "$A/arch-loader.conf"
    add_cr arch /boot/syslinux/archiso_sys.cfg arch-sys.cfg
    add_cr arch /loader/loader.conf arch-loader.conf 1
    ;;
debian)
    # UEFI (GRUB): "Install with speech synthesis" por defecto, 2 s.
    { printf 'set timeout=2\nset default="Install with speech synthesis"\n'; isofile debian /boot/grub/grub.cfg; } > "$A/debian-grub.cfg"
    # BIOS (isolinux): ya arranca solo con voz a los 30 s; se acorta a 2 s.
    isofile debian /isolinux/spkgtk.cfg | sed 's/^timeout 300/timeout 20/' > "$A/debian-spkgtk.cfg"
    add_cr debian /boot/grub/grub.cfg debian-grub.cfg
    add_cr debian /isolinux/spkgtk.cfg debian-spkgtk.cfg
    ;;
ubuntu)
    # GRUB (BIOS y UEFI): access=v3 (perfil de ceguera, Orca) y español, 2 s.
    isofile ubuntu /boot/grub/grub.cfg \
        | sed 's/^set timeout=.*/set timeout=2/; 0,/---/s/---/access=v3 locale=es_ES.UTF-8 console=ttyS0 console=tty0 ---/' > "$A/ubuntu-grub.cfg"
    add_cr ubuntu /boot/grub/grub.cfg ubuntu-grub.cfg
    # casper-a11y-enable ya no está en 24.04: access=v3 no hace nada.
    # Con injection (se descomprime sobre el initramfs) se sustituye
    # 30accessibility por uno que activa Orca con un override de gsettings.
    rm -rf "$W/inj"; mkdir -p "$W/inj/scripts/casper-bottom"
    cat > "$W/inj/scripts/casper-bottom/30accessibility" <<'INJEOF'
#!/bin/sh
# Bootvoice: activa el lector de pantalla Orca en la sesion live.
PREREQ=""
prereqs() { echo "$PREREQ"; }
case $1 in prereqs) prereqs; exit 0 ;; esac
. /scripts/casper-functions
log_begin_msg "Bootvoice: lector de pantalla"
printf '[org.gnome.desktop.a11y.applications]\nscreen-reader-enabled=true\n' \
    > /root/usr/share/glib-2.0/schemas/90_bootvoice.gschema.override
chroot /root glib-compile-schemas /usr/share/glib-2.0/schemas
log_end_msg
INJEOF
    chmod 755 "$W/inj/scripts/casper-bottom/30accessibility"
    tar -C "$W/inj" --owner=0 --group=0 -czf "$A/ubuntu-inj.tar.gz" scripts
    add_inj ubuntu ubuntu-inj.tar.gz
    ;;
esac
done
python3 - "$W/mnt/ventoy/ventoy.json" "[${CR%,}]" "[${INJ%,}]" <<'EOF'
import json, sys
p, cr, inj = sys.argv[1], json.loads(sys.argv[2]), json.loads(sys.argv[3])
d = json.load(open(p))
d["conf_replace"] = cr
if inj:
    d["injection"] = inj
json.dump(d, open(p, "w"), indent=4, ensure_ascii=False)
EOF
cat "$W/mnt/ventoy/ventoy.json"
umountp1
set +e

# ---------------------------------------------------------------- arranques
for n in $LIST; do
    mountp1; "$OUT/bootvoice" set-next -target "$W/mnt" "/iso/$n.iso"; umountp1
    fw=()
    if [ "$MODE" = uefi ]; then
        cp "$OVMF_VARS" "$W/vars.fd"
        fw=(-drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" -drive if=pflash,format=raw,file="$W/vars.fd")
    fi
    T=${BOOT_SECONDS:-600}; [ "$n" = ubuntu ] && T=${UBUNTU_SECONDS:-2400}
    rm -f "$W/$n-$MODE.wav" "$W/mon.sock"
    qemu-system-x86_64 -m 4096 -smp 2 -machine q35 "${fw[@]}" \
        -drive file="$W/usb.img",format=raw,if=none,id=usb \
        -device qemu-xhci -device usb-storage,drive=usb,bootindex=0 \
        -audiodev wav,id=snd0,path="$W/$n-$MODE.wav" -device intel-hda -device hda-duplex,audiodev=snd0 \
        -display none -serial file:"$W/$n-$MODE.log" -monitor unix:"$W/mon.sock",server,nowait -no-reboot &
    Q=$!
    for ((i = 0; i < T; i += 60)); do
        sleep 60
        kill -0 $Q 2>/dev/null || break
        python3 -c "import socket,time;s=socket.socket(socket.AF_UNIX);s.connect('$W/mon.sock');s.send(b'screendump $W/$n-$MODE.ppm\n');time.sleep(1)" 2>/dev/null
    done
    kill $Q 2>/dev/null; wait $Q 2>/dev/null
    python3 - "$W/$n-$MODE.wav" "$n" <<'EOF'
import sys, wave, struct, math
w = wave.open(sys.argv[1]); n, ch, r = w.getnframes(), w.getnchannels(), w.getframerate()
d = struct.unpack("<%dh" % (n * ch), w.readframes(n)) if n else ()
win = int(r * 0.02) * ch
act = sum(1 for i in range(0, len(d) - win, win) if math.sqrt(sum(x*x for x in d[i:i+win]) / win) > 300)
print("%s: voz/sonido activo %.1f s de %.1f s grabados" % (sys.argv[2], act * 0.02, n / r if r else 0))
EOF
    python3 -c "from PIL import Image; Image.open('$W/$n-$MODE.ppm').save('$W/$n-$MODE.png')" 2>/dev/null
done
