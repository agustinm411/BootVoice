#!/bin/bash
# Speech-Enabled Boot — arma el ZIP de una versión a partir de una compilación. GPLv3.
#
# Uso: scripts/package.sh [dir_build] [dir_destino]
#   dir_build:   salida de scripts/build.sh (por defecto out/)
#   dir_destino: dónde dejar el ZIP (por defecto dist/)
#
# Arma dos ZIP reproducibles (orden, fechas y permisos fijos, SOURCE_DATE_EPOCH):
#   speech-enabled-boot-VERSIÓN-linux-x86_64.zip    ISO, instalador para Linux (install.sh)
#   speech-enabled-boot-VERSIÓN-windows-x86_64.zip  ISO, instalador para Windows (speech-enabled-boot.exe)
# Cada uno con una carpeta speech-enabled-boot-VERSIÓN/, la documentación y SHA256SUMS.
set -euo pipefail

REPO=$(cd "$(dirname "$0")/.." && pwd)
OUT=${1:-$REPO/out}
DIST=${2:-$REPO/dist}
VERSION=$(tr -d ' \n' < "$OUT/VERSION")
export SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git -C "$REPO" log -1 --format=%ct 2>/dev/null || echo 1734480000)}
NAME=speech-enabled-boot-$VERSION
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
(cd "$OUT" && sha256sum -c --quiet SHA256SUMS) || { echo "SHA256SUMS no coincide en $OUT" >&2; exit 1; }
mkdir -p "$DIST"

# stage PLATAFORMA: prepara $STAGE/PLATAFORMA/$NAME.
stage() {
    local D=$STAGE/$1/$NAME
    mkdir -p "$D/docs"
    cp "$OUT/speech-enabled-boot.iso" "$OUT/ventoy_grub.cfg" "$OUT/BUILDINFO" "$D/"
    cp "$REPO/README.md" "$REPO/README.en.md" "$REPO/LICENSE" "$REPO/CHANGELOG.md" "$REPO/CHANGELOG.en.md" "$D/"
    cp "$REPO"/docs/prueba-hardware{,.en}.md "$REPO"/docs/secure-boot{,.en}.md "$D/docs/"
    cp "$REPO"/internal/manual/manual.{es,en,pt,fr}.md "$D/docs/"
    case $1 in
    linux)
        cp "$OUT/speech-enabled-boot" "$D/"
        cp "$REPO/scripts/install.sh" "$D/install.sh" ;;
    windows)
        cp "$OUT/speech-enabled-boot.exe" "$D/"
        cp "$REPO"/docs/prueba-windows{,.en}.md "$D/docs/" ;;
    esac
    find "$D" -type f -exec chmod 0644 {} +
    [ "$1" = linux ] && chmod 0755 "$D/speech-enabled-boot" "$D/install.sh"
    [ "$1" = windows ] && chmod 0755 "$D/speech-enabled-boot.exe"
    (cd "$D" && find . -type f ! -name SHA256SUMS | LC_ALL=C sort | sed 's|^\./||' | xargs sha256sum > SHA256SUMS)
}

# pack PLATAFORMA
pack() {
local ZIP=$DIST/$NAME-$1-x86_64.zip
python3 - "$STAGE/$1" "$NAME" "$ZIP" "$SOURCE_DATE_EPOCH" <<'PY'
import os, sys, time, zipfile
stage, name, out, epoch = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
date = time.gmtime(max(epoch, 315532800))[:6]  # ZIP no admite fechas antes de 1980
files = []
for root, _, names in os.walk(os.path.join(stage, name)):
    for n in names:
        files.append(os.path.relpath(os.path.join(root, n), stage))
with zipfile.ZipFile(out, "w") as z:
    for rel in sorted(files):
        p = os.path.join(stage, rel)
        info = zipfile.ZipInfo(rel, date)
        info.external_attr = ((0o755 if os.access(p, os.X_OK) else 0o644) | 0o100000) << 16
        info.create_system = 3
        # La ISO ya está comprimida: se guarda tal cual.
        info.compress_type = zipfile.ZIP_STORED if rel.endswith(".iso") else zipfile.ZIP_DEFLATED
        with open(p, "rb") as f:
            z.writestr(info, f.read(), compresslevel=9)
PY
(cd "$DIST" && sha256sum "$(basename "$ZIP")" > "$(basename "$ZIP").sha256")
ls -l "$ZIP"
cat "$ZIP.sha256"
}

for p in linux windows; do
    stage $p
    pack $p
done
