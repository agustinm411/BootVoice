# Fase 3B-2: instalador para Windows — informe

Enfoque elegido en 3B-1: B con B2 (instalar Bootvoice y preparar la memoria
con el Ventoy2Disk.exe oficial que descarga el usuario).

## Hecho

- `bootvoice.exe` (`cmd/bootvoice-win`, lógica en `internal/winsetup`):
  programa de consola en español o inglés (según Windows, o `-lang`).
  - Doble clic: menú con 4 opciones y 0 para salir; al final espera Enter.
  - `install`, `uninstall`, `status`, `ventoy`; opciones `-target E:`,
    `-yes`, `-gpt`, `-nosb`, `-all`.
  - Frases cortas, una por línea; preguntas al final de la línea; respuestas
    con número, `s`/`y` o la palabra BORRAR/ERASE.
- Detección sin permisos de administrador: tabla de particiones del disco
  (`IOCTL_DISK_GET_DRIVE_LAYOUT_EX`): partición 1 a 1 MiB y la 2, de 32 MiB,
  justo después, VTOYEFI (GPT) o tipo 0xEF (MBR). Sin tabla, por la etiqueta
  del volumen. Versión de Ventoy leída de VTOYEFI.
- Disco de Windows: por la letra de la carpeta de Windows y por
  `IOCTL_STORAGE_GET_DEVICE_NUMBER`. Nunca se ofrece. Si no se puede saber
  cuál es, todos los discos que no son USB se tratan como de sistema.
- Preparar con Ventoy: lista los USB, pide el número de disco, avisa qué se
  borra y pide escribir BORRAR; si ya tiene Ventoy ofrece actualizar (conserva
  datos). Comprueba que el disco no cambió, lanza `Ventoy2Disk VTOYCLI` con
  ShellExecuteEx "runas" (el aviso UAC es solo para Ventoy2Disk), dice el
  avance cada 25 %, lee `cli_done.txt`, espera a que Windows muestre la
  partición e instala Bootvoice.
- Instalar y quitar usan el mismo código que Linux (`internal/install`).
- `build.sh` compila `bootvoice.exe` (reproducible, en `SHA256SUMS`).
- `package.sh` arma también `bootvoice-VERSIÓN-windows-x86_64.zip`; la
  publicación sube los dos ZIP.
- CI: `go vet` para Windows de los paquetes nuevos y trabajo `wine`.
- Documentación: README (es, en), `docs/prueba-windows.md` (prueba paso a
  paso con NVDA o el Narrador), CHANGELOG.

Cambio respecto del plan: no hay `instalar.cmd`/`desinstalar.cmd`. El doble
clic en `bootvoice.exe` ya abre el menú y espera Enter; menos archivos es más
fácil de recorrer con el lector.

## Pruebas

- Unitarias (`internal/winsetup`, 85 % de cobertura) con discos simulados:
  detección GPT, MBR y por etiqueta; una o varias memorias; cancelar;
  disco de Windows nunca ofrecido ni aceptado; palabra de confirmación;
  actualización; permiso denegado; fallo de Ventoy2Disk y `cli_done.txt`
  viejo; disco cambiado; espera de la partición; lectura de las estructuras
  de Windows armadas byte a byte.
- Wine (`tests/wine/wine_test.sh`, 13/13): `bootvoice.exe` real instala y
  quita en una carpeta con rutas de Windows y el resultado es idéntico al
  instalador de Linux; ShellExecuteEx, espera y avance con un Ventoy2Disk.exe
  falso que imita VTOYCLI.
- ZIP de Linux y de Windows reproducibles (dos armados, mismo SHA-256).

## Riesgos y pendiente (prueba en Windows real)

- Wine no tiene discos USB ni aviso UAC: la detección real y Ventoy2Disk se
  prueban con `docs/prueba-windows.md`.
- Leer VTOYEFI por su ruta `\\?\Volume{...}\` (sin letra) no se pudo probar
  en Wine; si falla, solo se pierde la versión de Ventoy en los mensajes.
- En MBR, Windows puede no mostrar VTOYEFI: la detección no depende de eso.
- SmartScreen y antivirus con un programa sin firma: descrito en la guía.
