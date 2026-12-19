# Fase 3C-2: reglas de más sistemas con voz — informe

## Hecho

- Reglas nuevas en `internal/a11y/rules`:
  - `debian-live`: Debian live (probado con 13.8 GNOME). Agrega `locales=`
    en el menú, pone 2 s de espera (el menú original espera sin límite) y
    activa Orca con un script en `scripts/live-bottom`. live-boot ejecuta ese
    directorio tras montar el sistema, y la ISO no lo trae: el `ORDER`
    inyectado es solo nuestro y no reemplaza ningún `ORDER` del initramfs (el
    prototipo de 3C-1 sí reemplazaba el de `init-bottom`).
  - `mint`: Linux Mint (probado con 27 Cinnamon). Igual que Ubuntu (casper).
  - `opensuse-agama`: solo aviso "Atención: esta imagen puede no tener lector
    de pantalla" (mensaje nuevo `hint_no_reader`, es y en).
- Script común `files/casper-30accessibility` para Ubuntu y Mint (antes
  `ubuntu-30accessibility`): activa también la clave de Cinnamon si su
  esquema existe.
- Los scripts de Ubuntu, Mint y Debian vigilan Orca durante 20 minutos: si no
  corre, cambian la clave y, si el escritorio no lo lanza, lo lanzan ellos
  (`setsid orca --replace`).
- `a11y.Image`: interfaz con lo que las reglas leen de una ISO, para probarlas
  sin ISOs.

## Pruebas

- Unitarias (`internal/a11y`, cobertura 85 %):
  - `TestRulesOnRealMenus`: 7 ISOs de prueba en `testdata/isos` con los menús
    reales (Arch, Debian netinst, Debian live, Ubuntu, Mint, Fedora,
    openSUSE). Cada una con su regla y sin cruces entre reglas, en BIOS y
    UEFI: archivos reemplazados, textos esperados y archivos inyectados.
  - `TestBuiltinHints`: cada aviso existe en todos los idiomas.
  - `TestBuiltinScripts`: los scripts inyectados pasan `sh -n`.
  - `TestRealISOs` (con `BOOTVOICE_TEST_ISOS`): Mint y Debian live agregados;
    pasa con las 7 ISOs reales.
- Voz en QEMU (workflow "Voz en ISOs reales", reglas incluidas):

  | ISO | UEFI | BIOS |
  |---|---|---|
  | Ubuntu 24.04.5.1 escritorio | 27.7 s | 29.2 s |
  | Linux Mint 27 Cinnamon | 51.8 s | 51.8 s |
  | Debian live 13.8 GNOME | 233.6 s | 230.1 s |
  | Fedora 45 Workstation (prototipo) | 6.5 s ✗ | ✗ |

  Ubuntu en BIOS no se había probado en 2A; ahora pasa.
- CI general (unitarias, Wine, E2E en 4 sistemas de archivos y Secure Boot):
  en verde.

## Fedora: no resuelto

Con un diagnóstico temporal por el puerto serie (ya quitado):

- El hook de dracut corre y el autostart también. GNOME 50 lanza Orca como
  servicio de usuario (`orca.service`); speech-dispatcher y espeak-ng corren
  y tienen sus flujos en PipeWire. La clave queda activa todo el tiempo y el
  keepalive ve Orca vivo.
- Aun así, Orca habla unos 6 s al inicio y no responde a Tab (en GNOME 48 de
  Debian sí). SELinux está en modo permisivo en el live: no es la causa.
- Hipótesis sin verificar: Orca en GNOME 50 con Wayland no recibe las teclas
  de QEMU o no sigue el foco de la ventana de bienvenida. Puede no pasar en
  hardware real.
- Bootvoice sigue dando el aviso "pulse Súper, Alt y S". El prototipo queda en
  `tests/a11y-proto/rules` (ahora activa Orca solo en la sesión del usuario,
  no en GDM) para otra iteración.

## Kali

Sin probar: sus espejos no están permitidos en este entorno. No hay regla.

# Resumen de la fase 3

| Criterio | Estado |
|---|---|
| Pruebas unitarias y E2E anteriores pasan | Sí (CI en verde) |
| CI en verde; publicación probada | CI sí. `release.yml` probado en partes (empaquetado local reproducible); el lanzamiento real necesita la rama por defecto |
| Instalar y quitar desde Windows probado | Con Wine (13 comprobaciones) y guía manual `docs/prueba-windows.md`; falta Windows real |
| Al menos 2 sistemas nuevos con voz en QEMU | Sí: Linux Mint y Debian live, UEFI y BIOS |
| `bootvoice.iso` < 100 MB, reproducible | 61 MB; mismo hash en CI y local |
| README es y en actualizados | Sí |

- 3A: CI (unitarias, E2E, Secure Boot, reproducibilidad), `release.yml`,
  ZIPs reproducibles para Linux y Windows, versión 0.3.0.
- 3B: instalador `bootvoice.exe` en consola para NVDA y el Narrador: instala,
  quita, muestra el estado y prepara la memoria con Ventoy2Disk oficial.
- 3C: voz en Linux Mint y Debian live; avisos para openSUSE; Fedora en
  estudio.

Pendiente fuera de esta fase: pruebas en hardware real (Intel SOF, registro de
clave de Secure Boot), prueba del instalador en Windows real, voz en Fedora,
Kali.
