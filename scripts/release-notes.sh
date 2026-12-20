#!/bin/bash
# Speech-Enabled Boot — notas de una versión (español e inglés) a partir de los CHANGELOG.
# Uso: scripts/release-notes.sh VERSIÓN
set -euo pipefail
REPO=$(cd "$(dirname "$0")/.." && pwd)
V=${1:?falta la versión}
section() { awk -v v="## $V" '$0==v{on=1;next} on&&/^## /{exit} on' "$1"; }
es=$(section "$REPO/CHANGELOG.md"); en=$(section "$REPO/CHANGELOG.en.md")
[ -n "$es" ] && [ -n "$en" ] || { echo "falta la sección $V en CHANGELOG.md o CHANGELOG.en.md" >&2; exit 1; }
cat <<NOTES
## Español
$es

Instalación desde Windows: descomprima el ZIP de Windows y abra \`speech-enabled-boot.exe\`. Desde Linux: descomprima el ZIP de Linux y ejecute \`sudo ./install.sh /dev/sdX\` (memoria con Ventoy). Ver README.md.

## English
$en

Install from Windows: extract the Windows ZIP and open \`speech-enabled-boot.exe\`. From Linux: extract the Linux ZIP and run \`sudo ./install.sh /dev/sdX\` (drive with Ventoy). See README.en.md.
NOTES
