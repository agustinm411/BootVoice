# ISOs de prueba (solo menús)

Cada directorio imita una ISO real para `TestRulesOnRealMenus`: tiene los
archivos que leen las reglas (`rules/*.json`), copiados de la ISO, y archivos
vacíos en lugar de los grandes (squashfs, initrd, núcleo). Los menús son de
sus distribuciones, con sus licencias.

| Directorio | ISO |
|---|---|
| arch | archlinux-2026.12.01-x86_64 |
| debian-netinst | debian-13.8.0-amd64-netinst |
| debian-gnome | debian-live-13.8.0-amd64-gnome |
| ubuntu | ubuntu-24.04.5.1-desktop-amd64 |
| mint | linuxmint-27-cinnamon-64bit |
| fedora | Fedora-Workstation-Live-45-1.4.x86_64 |
| opensuse | Leap-16.1-online-installer-x86_64-Build60.2 |

Para regenerarlos: extraer con `xorriso -osirrox on -indev X.iso -extract
RUTA DESTINO` cada ruta que nombran las reglas.
