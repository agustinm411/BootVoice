#!/bin/bash
# Bootvoice — prueba de punta a punta del arranque con voz en la ISO destino.
#
# Por cada ISO real (arch, debian, ubuntu, mint, debian-gnome, fedora):
#  1. Arranque 1: Bootvoice. Se elige la ISO con el teclado (flechas, Enter,
#     Enter). Debe anunciar "arranca con voz" y escribir las entradas one-shot
#     en ventoy.json.
#  2. Arranque 2: Ventoy arranca la ISO en su modo con voz. Se graba el audio
#     (intel-hda) y se exigen 10 s de voz. En los escritorios se pulsa Tab
#     cada minuto.
#  3. Arranque 3: vuelve Bootvoice y quita las entradas: ventoy.json queda
#     como tras la instalación.
#
# Requiere root, qemu-system-x86, ovmf, exfat-fuse, parted, python3 y una
# compilación previa (scripts/build.sh). Las ISOs no se descargan aquí.
# Uso: sudo tests/e2e/a11y_qemu.sh DIR_ISOS [bios|uefi] [dir_build] [dir_trabajo]
#   DIR_ISOS con NOMBRE.iso de cada ISO de ISOS (por defecto "arch debian ubuntu").
#   DESKTOP: ISOs de escritorio (Tab cada minuto, más tiempo); por defecto
#     "ubuntu mint fedora debian-gnome".
#   Tiempos (s) del arranque 2: ISO_SECONDS (600), DESKTOP_SECONDS (2100).
#   RULES_DIR: reglas extra que se copian a /bootvoice/a11y/rules de la memoria.
#   BASELINE=1: sin Bootvoice ni reglas; la ISO arranca como viene (para
#     comparar). Solo el arranque 2.
#   SHOT=1: imprime la última captura de pantalla (PNG pequeño, base64).
set -uo pipefail

ISODIR=$1
MODE=${2:-uefi}
REPO=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${3:-$REPO/out}
W=${4:-$(mktemp -d)}
LIST=${ISOS:-arch debian ubuntu}
DESKTOP=" ${DESKTOP:-ubuntu mint fedora debian-gnome} "
VENTOY_VER=${VENTOY_VER:-1.1.19}
OVMF_CODE=${OVMF_CODE:-/usr/share/OVMF/OVMF_CODE_4M.fd}
OVMF_VARS=${OVMF_VARS:-/usr/share/OVMF/OVMF_VARS_4M.fd}
FAIL=0
mkdir -p "$W/mnt"

say() { printf '%s\n' "$*"; }
ok() { say "OK   $*"; }
ko() { say "FAIL $*"; FAIL=1; }

if [ ! -d "$W/ventoy-$VENTOY_VER" ]; then
    curl -sSfL -o "$W/ventoy.tgz" \
        "https://github.com/ventoy/Ventoy/releases/download/v$VENTOY_VER/ventoy-$VENTOY_VER-linux.tar.gz" || exit 1
    tar xzf "$W/ventoy.tgz" -C "$W"
fi

# ------------------------------------------------------------ USB
rm -f "$W/usb.img"; truncate -s 12G "$W/usb.img"
L=$(losetup -fP --show "$W/usb.img")
(cd "$W/ventoy-$VENTOY_VER" && printf 'y\ny\n' | bash Ventoy2Disk.sh -I "$L" >/dev/null 2>&1)
losetup -d "$L"
P1S=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$2);print $2}')
P1N=$(parted -s "$W/usb.img" unit s print | awk '$1=="1"{sub("s","",$4);print $4}')
mountp1() {
    LOOP=$(losetup -f --show -o $((P1S*512)) --sizelimit $((P1N*512)) "$W/usb.img")
    mount.exfat-fuse "$LOOP" "$W/mnt" >/dev/null 2>&1
}
umountp1() { sync; umount "$W/mnt"; losetup -d "$LOOP"; }

mountp1
mkdir -p "$W/mnt/iso"
for n in $LIST; do cp "$ISODIR/$n.iso" "$W/mnt/iso/" || ko "falta $ISODIR/$n.iso"; done
"$REPO/scripts/install.sh" --from "$OUT" --yes --force "$W/mnt" >/dev/null || ko "instalación"
if [ -n "${RULES_DIR:-}" ]; then
    mkdir -p "$W/mnt/bootvoice/a11y"
    cp -r "$RULES_DIR" "$W/mnt/bootvoice/a11y/rules"
fi
cp "$W/mnt/ventoy/ventoy.json" "$W/ventoy.installed.json"
umountp1

# ------------------------------------------------------------ QEMU
qemu_start() {
    local tag=$1 fw=()
    if [ "$MODE" = uefi ]; then
        cp "$OVMF_VARS" "$W/vars.fd"
        fw=(-drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" -drive if=pflash,format=raw,file="$W/vars.fd")
    fi
    local acc=(); [ -e /dev/kvm ] && acc=(-enable-kvm -cpu host)
    rm -f "$W/mon.sock" "$W/$tag.log" "$W/$tag.wav"
    qemu-system-x86_64 "${acc[@]}" -m 4096 -smp 2 -machine q35 "${fw[@]}" \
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
wait_for() {
    local tag=$1 pat=$2 t=${3:-300} i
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
stop() { kill "$QPID" 2>/dev/null; wait "$QPID" 2>/dev/null; }
# Segundos con sonido (ventanas de 20 ms con RMS > 300). Admite WAV sin cerrar.
active_seconds() {
    python3 - "$1" <<'EOF'
import sys, struct, math
b = open(sys.argv[1], "rb").read()[44:]
b = b[:len(b) // 4 * 4]
d = struct.unpack("<%dh" % (len(b) // 2), b) if b else ()
win = int(44100 * 0.02) * 2
print("%.1f" % (0.02 * sum(1 for i in range(0, len(d) - win, win)
                           if math.sqrt(sum(x * x for x in d[i:i + win]) / win) > 300)))
EOF
}
# Captura PPM -> PNG gris a 1/4, en base64 (sin bibliotecas).
shot_b64() {
    python3 - "$1" <<'EOF'
import sys, zlib, struct, base64
b = open(sys.argv[1], "rb").read()
parts = b.split(maxsplit=4)
w, h = int(parts[1]), int(parts[2]); px = parts[4]
rows = []
for y in range(0, h, 4):
    row = bytearray([0])
    for x in range(0, w, 4):
        i = (y * w + x) * 3
        row.append((px[i] * 3 + px[i + 1] * 6 + px[i + 2]) // 10)
    rows.append(bytes(row))
W, H = len(rows[0]) - 1, len(rows)
def chunk(t, d): return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", W, H, 8, 0, 0, 0, 0)) \
    + chunk(b"IDAT", zlib.compress(b"".join(rows), 9)) + chunk(b"IEND", b"")
print(base64.b64encode(png).decode())
EOF
}
json_same() { python3 -c 'import json,sys; sys.exit(json.load(open(sys.argv[1])) != json.load(open(sys.argv[2])))' "$1" "$2"; }

# ------------------------------------------------------------ prueba
for n in $LIST; do
    say "===== $n ($MODE)${BASELINE:+ sin cambios}"
    if [ -n "${BASELINE:-}" ]; then
        # La ISO como viene: arranque único sin preparar la voz.
        mountp1
        "$OUT/bootvoice" set-next -target "$W/mnt" "/iso/$n.iso" || ko "[$n] set-next"
        umountp1
    else
    # Arranque 1: elegir la ISO en Bootvoice.
    qemu_start "$n-1"
    if ! wait_for "$n-1" "\[/iso/$n.iso\]" 300; then
        ko "[$n] Bootvoice no listó la ISO"; stop; continue
    fi
    pos=$(grep -a "\[/iso/$n.iso\]" "$W/$n-1.log" | head -1 | sed 's/.*BOOTVOICE: \([0-9]*\)\..*/\1/')
    wait_for "$n-1" "decir: .*[0-9] de [0-9]" 60 || ko "[$n] sin anuncio inicial"
    sleep 3
    # La lista puede empezar en la última imagen elegida: ir al principio.
    mon "sendkey home"; sleep 2
    for ((i = 1; i < pos; i++)); do mon "sendkey down"; sleep 2; done
    wait_for "$n-1" "decir: .*$pos de [0-9]*, .*arranca con voz" 30 \
        && ok "[$n] anuncia 'arranca con voz'" || ko "[$n] no anuncia 'arranca con voz'"
    mon "sendkey ret"
    wait_for "$n-1" "decir: ¿Arrancar .*arranca con voz?" 30 && ok "[$n] confirmación con voz" || ko "[$n] confirmación"
    mon "sendkey ret"
    wait_for "$n-1" "a11y: /iso/$n.iso arrancará con voz" 60 && ok "[$n] entradas de voz escritas" \
        || { ko "[$n] no preparó la voz"; grep -a 'a11y' "$W/$n-1.log"; }
    wait_exit 90 || ko "[$n] Bootvoice no reinició"
    mountp1
    grep -q '/bootvoice/a11y/' "$W/mnt/ventoy/ventoy.json" && ok "[$n] ventoy.json con entradas one-shot" || ko "[$n] ventoy.json sin entradas"
    cp "$W/mnt/ventoy/ventoy.json" "$W/$n-ventoy.json"
    umountp1

    fi

    # Arranque 2: la ISO, con voz.
    desk=; [[ "$DESKTOP" == *" $n "* ]] && desk=1
    T=${ISO_SECONDS:-600}; [ -n "$desk" ] && T=${DESKTOP_SECONDS:-${UBUNTU_SECONDS:-2100}}
    qemu_start "$n-2"
    for ((i = 0; i < T; i += 60)); do
        sleep 60
        kill -0 "$QPID" 2>/dev/null || break
        # Escritorio: una tecla por minuto, como haría una persona (Orca habla
        # al cambiar el foco). En consola no: una tecla corta a speakup.
        if [ -n "$desk" ]; then mon "sendkey tab"; fi
        mon "screendump $W/$n-2.ppm"
    done
    stop
    s=$(active_seconds "$W/$n-2.wav")
    if [ -n "${SHOT:-}" ] && [ -f "$W/$n-2.ppm" ]; then
        say "captura $n-2 (PNG base64):"; shot_b64 "$W/$n-2.ppm"; say "fin captura"
    fi
    if [ -n "${BASELINE:-}" ]; then
        say "INFO [$n] sin cambios: $s s de sonido"
        continue
    fi
    python3 -c "import sys; sys.exit(not float('$s') >= 10)" \
        && ok "[$n] la ISO arrancó con voz: $s s de sonido" || ko "[$n] la ISO no habló: $s s de sonido"

    # Arranque 3: vuelve Bootvoice y limpia.
    qemu_start "$n-3"
    wait_for "$n-3" "a11y: entradas anteriores quitadas" 300 && ok "[$n] Bootvoice quitó las entradas" || ko "[$n] no quitó las entradas"
    wait_for "$n-3" "decir: .*[0-9] de [0-9]" 60
    stop
    mountp1
    json_same "$W/mnt/ventoy/ventoy.json" "$W/ventoy.installed.json" \
        && ok "[$n] ventoy.json igual que tras la instalación" || ko "[$n] ventoy.json distinto"
    # Solo cuentan los archivos generados (no las reglas de RULES_DIR).
    if find "$W/mnt/bootvoice/a11y" -maxdepth 1 -type f 2>/dev/null | grep -q .; then
        ko "[$n] quedaron archivos generados"
    else
        ok "[$n] sin archivos generados"
    fi
    umountp1
done

say "Trabajo en: $W"
exit $FAIL
