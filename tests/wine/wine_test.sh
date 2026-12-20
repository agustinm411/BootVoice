#!/bin/bash
# shellcheck disable=SC2034  # las variables se usan dentro de check (eval)
# Speech-Enabled Boot — pruebas del instalador de Windows con Wine. GPLv3.
#
# Uso: tests/wine/wine_test.sh [dir_build]   (por defecto out/)
#
# Comprueba, con speech-enabled-boot.exe real bajo Wine: versión, estado, instalación y
# desinstalación en una carpeta (rutas de Windows; el resultado debe ser igual
# al del instalador de Linux) y la capa de Windows (ShellExecuteEx con
# "runas", espera y avance) con un Ventoy2Disk.exe falso.
# Lo que Wine no tiene (discos USB reales, aviso UAC) se prueba en Windows:
# docs/prueba-windows.md.
set -uo pipefail
REPO=$(cd "$(dirname "$0")/../.." && pwd)
OUT=$(cd "${1:-$REPO/out}" && pwd)
WINE=$(command -v wine64 || ls /usr/lib/wine/wine64 2>/dev/null) || { echo "falta wine64"; exit 1; }
W=$(mktemp -d)
trap 'rm -rf "$W"' EXIT
export WINEPREFIX=$W/prefix
# Wine 9 falla al arrancar con algunos entornos grandes: entorno limpio.
wine() { env -i HOME="$W" PATH=/usr/bin:/bin LANG=C.UTF-8 WINEPREFIX="$WINEPREFIX" WINEDEBUG=-all \
    WINEDLLOVERRIDES="mscoree,mshtml=" FAKE_FAIL="${FAKE_FAIL:-}" "$WINE" "$@"; }
winpath() { echo "Z:$(echo "$1" | tr / '\\')"; }

pass=0; fail=0
ok() { echo "OK   $1"; pass=$((pass+1)); }
ko() { echo "FALLA $1"; fail=$((fail+1)); }
check() { if eval "$2"; then ok "$1"; else ko "$1"; fi; }

wine wineboot -i >/dev/null 2>&1

APP=$W/app
mkdir -p "$APP"
cp "$OUT/speech-enabled-boot.exe" "$OUT/speech-enabled-boot.iso" "$OUT/ventoy_grub.cfg" "$APP/"
(cd "$REPO" && GOOS=windows GOARCH=amd64 go build -o "$W/probe.exe" ./tests/wine/probe &&
    GOOS=windows GOARCH=amd64 go build -ldflags -H=windowsgui -o "$W/Ventoy2Disk.exe" ./tests/wine/fakev2d) || exit 1

cd "$APP" || exit 1
v=$(wine speech-enabled-boot.exe version | tr -d '\r')
check "versión ($v)" '[ "$v" = "speech-enabled-boot $(cat "$OUT/VERSION")" ]'
s=$(printf '' | wine speech-enabled-boot.exe status -lang es | tr -d '\r')
check "estado sin memorias" 'grep -q "No hay memorias USB" <<<"$s"'

# Instalación en una carpeta, comparada con el instalador de Linux.
mk() { rm -rf "$1"; mkdir -p "$1/ventoy"; echo '{"control":[{"VTOY_DEFAULT_SEARCH_ROOT":"/iso"}]}' > "$1/ventoy/ventoy.json"; }
mk "$W/win"; mk "$W/lin"
o=$(printf 's\n' | wine speech-enabled-boot.exe install -target "$(winpath "$W/win")" -force -lang es | tr -d '\r')
check "instalar (Windows)" 'grep -q "Listo. Speech-Enabled Boot quedó instalado" <<<"$o"'
"$OUT/speech-enabled-boot" install -target "$W/lin" -iso "$OUT/speech-enabled-boot.iso" -cfg "$OUT/ventoy_grub.cfg" >/dev/null
check "mismo resultado que en Linux" 'diff -r "$W/lin" "$W/win" >/dev/null'
check "grubenv de 1024 bytes sin CR" '[ "$(stat -c %s "$W/win/speech-enabled-boot/grubenv")" = 1024 ] && ! grep -q $'"'"'\r'"'"' "$W/win/speech-enabled-boot/grubenv"'
o=$(printf 'n\n' | wine speech-enabled-boot.exe uninstall -target "$(winpath "$W/win")" -force -lang en | tr -d '\r')
check "desinstalar: otra respuesta cancela" 'grep -q "Cancelled" <<<"$o" && [ -f "$W/win/speech-enabled-boot/speech-enabled-boot.iso" ]'
o=$(printf 'y\n' | wine speech-enabled-boot.exe uninstall -target "$(winpath "$W/win")" -force -lang en | tr -d '\r')
"$OUT/speech-enabled-boot" uninstall -target "$W/lin" >/dev/null
check "desinstalar (Windows)" 'grep -q "Speech-Enabled Boot was removed" <<<"$o" && [ ! -e "$W/win/speech-enabled-boot" ]'
check "desinstalar: igual que en Linux" 'diff -r "$W/lin" "$W/win" >/dev/null'
o=$(printf '' | wine speech-enabled-boot.exe ventoy -lang es | tr -d '\r')
check "preparar sin Ventoy2Disk.exe" 'grep -q "Falta Ventoy2Disk.exe" <<<"$o"'

# Capa de Windows: ShellExecuteEx "runas", espera y avance.
mkdir -p "$W/v2d"; cp "$W/Ventoy2Disk.exe" "$W/v2d/"
o=$(wine "$W/probe.exe" run "$(winpath "$W/v2d/Ventoy2Disk.exe")" "$(winpath "$W/v2d")" "VTOYCLI /I /PhyDrive:9 /GPT" | tr -d '\r')
check "RunElevated espera y avisa ($o)" 'grep -q "code=0 err=<nil> ticks>=3:true" <<<"$o"'
check "parámetros VTOYCLI" '[ "$(cat "$W/v2d/args.txt")" = "VTOYCLI /I /PhyDrive:9 /GPT" ]'
check "cli_done.txt" '[ "$(cat "$W/v2d/cli_done.txt")" = 0 ]'
o=$(wine "$W/probe.exe" disks | tr -d '\r')
check "lista de discos sin error ($(head -1 <<<"$o"))" 'grep -q "err=<nil>" <<<"$o"'

echo "Resultado: $pass bien, $fail mal"
[ "$fail" = 0 ]
