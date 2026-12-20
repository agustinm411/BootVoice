#!/bin/bash
# Speech-Enabled Boot — instala Speech-Enabled Boot en una memoria USB que ya tiene Ventoy. GPLv3.
#
# Uso:
#   sudo scripts/install.sh /dev/sdX            (disco con Ventoy)
#   sudo scripts/install.sh /media/usuario/Ventoy  (partición ya montada)
#   sudo scripts/install.sh --uninstall /dev/sdX
#   (con una carpeta, debe ser la de una memoria con Ventoy; ver --force)
#
# Opciones:
#   --from DIR    carpeta con speech-enabled-boot.iso, ventoy_grub.cfg y speech-enabled-boot (por defecto: la
#                 carpeta de este script si los tiene, si no out/)
#   --uninstall   quita Speech-Enabled Boot y restaura la configuración anterior de Ventoy
#   --yes         no pedir confirmación
#   --force       con una carpeta: no comprobar que sea la partición de datos
#                 de una memoria con Ventoy (por ejemplo, una imagen de disco
#                 montada con un desplazamiento)
#
# Seguridad: no formatea nada. Solo escribe en la partición de datos de Ventoy:
#   /speech-enabled-boot/ (imagen, estado), /ventoy/ventoy_grub.cfg, /ventoy/ventoy.json
#   (con copia de respaldo ventoy.json.speech-enabled-boot.bak) y /speech-enabled-boot.json.
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/.." && pwd)
# En el ZIP publicado, install.sh está junto a speech-enabled-boot.iso.
if [ -f "$HERE/speech-enabled-boot.iso" ]; then FROM=$HERE; else FROM=$REPO/out; fi
MODE=install
YES=0
FORCE=0
TARGET=""
while [ $# -gt 0 ]; do
    case $1 in
        --from) FROM=$2; shift 2 ;;
        --uninstall) MODE=uninstall; shift ;;
        --yes|-y) YES=1; shift ;;
        --force) FORCE=1; shift ;;
        -h|--help) sed -n '2,/^set /{/^set /!p;}' "$0"; exit 0 ;;
        *) TARGET=$1; shift ;;
    esac
done
[ -n "$TARGET" ] || { sed -n '2,/^set /{/^set /!p;}' "$0"; exit 2; }
die() { echo "Error: $*" >&2; exit 1; }

BIN=$FROM/speech-enabled-boot
[ -x "$BIN" ] || die "no se encontró $BIN (ejecute primero scripts/build.sh)"
if [ $MODE = install ]; then
    for f in speech-enabled-boot.iso ventoy_grub.cfg; do
        [ -f "$FROM/$f" ] || die "falta $FROM/$f"
    done
    if [ -f "$FROM/SHA256SUMS" ]; then
        (cd "$FROM" && sha256sum -c --quiet SHA256SUMS) || die "los archivos no coinciden con SHA256SUMS"
    fi
fi

MNT=""
MOUNTED_BY_US=0
cleanup() {
    if [ $MOUNTED_BY_US = 1 ]; then
        sync
        umount "$MNT" && rmdir "$MNT"
    fi
}
trap cleanup EXIT

# is_ventoy_mount DIR: DIR es el punto de montaje de una partición de un disco
# que tiene otra partición llamada VTOYEFI (la memoria de Ventoy).
is_ventoy_mount() {
    local src pk
    src=$(findmnt -n -o SOURCE --mountpoint "$1" 2>/dev/null | head -1) || return 1
    [ -b "$src" ] || return 1
    pk=$(lsblk -no PKNAME "$src" 2>/dev/null | head -1)
    [ -n "$pk" ] || return 1
    lsblk -lno LABEL "/dev/$pk" 2>/dev/null | grep -qx VTOYEFI
}

if [ -d "$TARGET" ]; then
    MNT=$(cd "$TARGET" && pwd)
    if [ $FORCE = 0 ] && ! is_ventoy_mount "$MNT"; then
        die "$MNT no parece la partición de datos de una memoria con Ventoy. Indique el disco (/dev/sdX) o, si está seguro, use --force"
    fi
elif [ -b "$TARGET" ]; then
    [ "$(id -u)" = 0 ] || die "hace falta ejecutar como root (sudo)"
    DISK=$TARGET
    # Partición 1 = datos (etiqueta "Ventoy"), partición 2 = VTOYEFI.
    case $DISK in
        *[0-9]) P1=${DISK}p1; P2=${DISK}p2 ;;
        *) P1=${DISK}1; P2=${DISK}2 ;;
    esac
    [ -b "$P1" ] && [ -b "$P2" ] || die "$DISK no tiene las dos particiones de Ventoy"
    L2=$(blkid -o value -s LABEL "$P2" 2>/dev/null || true)
    [ "$L2" = VTOYEFI ] || die "$DISK no parece tener Ventoy (la partición 2 no se llama VTOYEFI)"
    MNT=$(findmnt -n -o TARGET --source "$P1" 2>/dev/null | head -1 || true)
    if [ -z "$MNT" ]; then
        MNT=$(mktemp -d /tmp/speech-enabled-boot-usb.XXXXXX)
        mount "$P1" "$MNT" 2>/dev/null || mount.exfat-fuse "$P1" "$MNT" 2>/dev/null \
            || die "no se pudo montar $P1"
        MOUNTED_BY_US=1
    fi
else
    die "$TARGET no es un disco ni una carpeta"
fi

[ -w "$MNT" ] || die "no se puede escribir en $MNT"
echo "Partición de datos de Ventoy: $MNT"
if [ $YES = 0 ]; then
    if [ $MODE = install ]; then
        read -r -p "¿Instalar Speech-Enabled Boot aquí? (s/N) " r
    else
        read -r -p "¿Quitar Speech-Enabled Boot de aquí? (s/N) " r
    fi
    case $r in s|S|si|sí|y|Y|yes) ;; *) echo "Cancelado."; exit 1 ;; esac
fi

if [ $MODE = install ]; then
    "$BIN" install -target "$MNT" -iso "$FROM/speech-enabled-boot.iso" -cfg "$FROM/ventoy_grub.cfg"
    sync
    echo "Speech-Enabled Boot instalado. Al arrancar desde esta memoria se oirá el selector."
else
    "$BIN" uninstall -target "$MNT"
    sync
    echo "Speech-Enabled Boot desinstalado. La configuración de Ventoy se restauró."
fi
