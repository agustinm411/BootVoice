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

Instalación desde Windows: descomprime el ZIP de Windows y abre \`speech-enabled-boot.exe\`. Desde Linux: descomprime el ZIP de Linux y ejecuta \`sudo ./install.sh /dev/sdX\` (memoria con Ventoy). El manual de usuario está en la carpeta docs del ZIP y en el programa (tecla H o F1). Ver README.md.

## English
$en

Install from Windows: extract the Windows ZIP and open \`speech-enabled-boot.exe\`. From Linux: extract the Linux ZIP and run \`sudo ./install.sh /dev/sdX\` (drive with Ventoy). The user manual is in the ZIP's docs folder and in the program (H or F1 key). See README.en.md.
NOTES
