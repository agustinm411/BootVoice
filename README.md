# Speech-Enabled Boot

Selector hablado de imágenes para memorias USB con Ventoy.

[English version](README.en.md)

## Qué es

Ventoy permite arrancar muchas imágenes (ISO, IMG, VHD, WIM, EFI) desde una
sola memoria USB. Su menú es solo visual: una persona ciega no sabe qué
imagen está eligiendo.

Speech-Enabled Boot añade un selector que habla. Al arrancar desde la memoria:

1. Se oye un pitido y luego una voz.
2. Si el equipo tiene más de un disco, te pregunta en cuál buscar las
   imágenes: la memoria Ventoy, cada disco, o todos.
3. Con las flechas recorres la lista y escuchas cada nombre.
4. Con Enter eliges. El equipo reinicia y arranca esa imagen una sola vez.
5. En el arranque siguiente vuelve Speech-Enabled Boot.

Idioma por defecto: español de Chile. También incluye inglés, portugués de
Brasil y francés, y puedes agregar más.

## Manual de usuario

El manual explica la instalación y el uso paso a paso. Está dentro del
programa: pulsa **H** o **F1** y se lee en voz alta, por secciones.

También está en texto, en la carpeta `docs` del ZIP y aquí:

- [Español](internal/manual/manual.es.md)
- [English](internal/manual/manual.en.md)
- [Português](internal/manual/manual.pt.md)
- [Français](internal/manual/manual.fr.md)

Este README resume lo mismo y agrega cómo compilar y probar.

## Estado

Versión 0.0.1. Probada en máquinas virtuales (QEMU, con BIOS, UEFI y Secure
Boot), el instalador de Windows con Wine, y en un computador de escritorio
real en UEFI. Todavía no se probó:

- En notebooks, en especial el sonido de los Intel recientes (SOF), y el
  registro de la clave de Secure Boot.
- El instalador de Windows en un Windows real, con NVDA o el Narrador.
- La pregunta de disco con discos reales de distintas marcas.

Si lo pruebas, tus informes son muy bienvenidos:
[docs/prueba-hardware.md](docs/prueba-hardware.md) explica cómo.

## Requisitos

- Una memoria USB con Ventoy (probado con Ventoy 1.1.19). Desde Windows, el
  instalador puede instalar Ventoy en la memoria.
- Equipo x86_64 (64 bits), con arranque UEFI o BIOS tradicional.
- Para oír la voz: tarjeta de sonido compatible (Intel HDA, USB, AC97, Intel
  SOF y otras), o HDMI. Sin sonido, usa pitidos del altavoz interno.

## Instalación, en resumen

El detalle está en el manual, sección "Instalar".

### Desde Windows

1. Descarga `speech-enabled-boot-0.0.1-windows-x86_64.zip` de la página de
   publicaciones (Releases) y descomprímelo ("Extraer todo").
2. Abre `speech-enabled-boot.exe`. Es un programa de consola para NVDA o el
   Narrador: respondes con un número y Enter.
   1. Instalar en una memoria que ya tiene Ventoy.
   2. Preparar una memoria con Ventoy (la borra) e instalar.
   3. Quitar Speech-Enabled Boot.
   4. Ver el estado de las memorias.

No necesita permisos de administrador para instalar ni quitar. El disco de
Windows nunca se ofrece. Guía: [docs/prueba-windows.md](docs/prueba-windows.md).

Línea de comandos:
`speech-enabled-boot.exe install|uninstall|status|ventoy`, con `-target E:`,
`-yes`, `-lang es|en`; para `ventoy`: `-gpt`, `-nosb`, `-all`.

### Desde Linux

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
```

```bash
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

```bash
cd speech-enabled-boot-0.0.1
```

```bash
sudo ./install.sh /dev/sdX
```

Cambia `/dev/sdX` por el disco de la memoria (míralo con `lsblk`). El
instalador comprueba que tenga Ventoy, no borra tus imágenes, copia
`speech-enabled-boot.iso` a `/speech-enabled-boot` y agrega a
`/ventoy/ventoy.json` la línea que lo hace arrancar, con copia de respaldo.

Para quitarlo:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

### Si tenías Bootvoice

Speech-Enabled Boot se llamaba antes Bootvoice. Instálalo encima, con
cualquiera de los dos instaladores: conserva tu configuración, tus idiomas
agregados y la configuración original de Ventoy, y borra la carpeta
`bootvoice`.

## Uso, en resumen

- Flechas arriba y abajo: moverse y escuchar cada opción.
- Inicio y Fin: primera y última.
- Enter: elegir. Se pide confirmación.
- Retroceso: volver a la pregunta de disco.
- Una letra: saltar a la siguiente imagen que empieza con esa letra (para
  H, L y R, mantén Mayúsculas).
- R: repetir. H o F1: manual. L: idioma. Más y menos: velocidad.
  Re Pág y Av Pág: volumen. Escape: menú normal de Ventoy.

En el manual: flechas abajo y arriba, párrafo; derecha e izquierda, sección;
Escape, cerrar.

La última entrada, "Arrancar desde el disco interno", arranca el sistema
instalado sin quitar la memoria.

Las imágenes de otros discos (NTFS, exFAT, FAT, ext4, XFS) se leen solo en
modo UEFI y sin escribir nada en ellos.

## Configuración

`speech-enabled-boot.json`, en la raíz de la memoria. Los cambios hechos con
el teclado se guardan ahí.

```json
{
    "language": "es",
    "voice": "",
    "rate": 160,
    "volume": 80,
    "idle_repeat_seconds": 30,
    "local_disk_entry": true,
    "remember_last": true,
    "other_drives": true,
    "hdmi_audio": true,
    "aliases": {
        "/iso/Win11_24H2_Spanish_x64.iso": "Windows 11 para reinstalar"
    }
}
```

- `language`: `es`, `en`, `pt` o `fr`.
- `voice`: voz de espeak-ng. Vacío: la del idioma.
- `rate`: 80 a 400 palabras por minuto. `volume`: 10 a 100.
- `idle_repeat_seconds`: segundos sin teclas antes de repetir. 0 lo apaga.
- `local_disk_entry`: mostrar "Arrancar desde el disco interno".
- `remember_last`: empezar en la última imagen elegida (`last_image`).
- `other_drives`: buscar en otros discos (solo UEFI).
- `hdmi_audio`: hablar también por HDMI o DisplayPort.
- `aliases`: nombre que se leerá para cada imagen. También se usan los
  `menu_alias` de `ventoy.json`.
- `last_disk`: lo escribe el programa; es el último disco elegido.

Para oír cómo se leerá un nombre:

```bash
out/speech-enabled-boot name -lang es mi-imagen.iso
```

## Traducciones

Los textos están en `internal/i18n/lang/`, un JSON por idioma: `messages`,
`words` (palabras de los nombres), `arch` y `files`. Para corregir un idioma
sin recompilar, copia el archivo a `/speech-enabled-boot/lang/` en la memoria.

El manual está en `internal/manual/manual.CÓDIGO.md`. Cada `##` es una
sección y cada párrafo o punto de lista se lee por separado. Un idioma sin
manual usa el inglés.

## Cómo funciona

- `ventoy.json` contiene `"VTOY_DEFAULT_IMAGE": "F6>speech-enabled-boot"`.
  Así Ventoy ejecuta `/ventoy/ventoy_grub.cfg` en cada arranque.
- Ese archivo lee `bv_next` de `/speech-enabled-boot/grubenv`. Si hay una
  imagen pedida, borra el pedido, comprueba que se borró y la arranca. Si no,
  arranca `speech-enabled-boot.iso`. Si algo falla, muestra el menú de Ventoy.
- `speech-enabled-boot.iso` es un Linux mínimo (kernel firmado de Ubuntu
  24.04, busybox, ALSA y espeak-ng). El selector está escrito en Go. En UEFI
  arranca con shim y GRUB firmados, así funciona con Secure Boot.

Decisiones: [docs/decisiones.md](docs/decisiones.md). Plan e informe de la
última fase: [docs/fase6-plan.md](docs/fase6-plan.md),
[docs/fase6-informe.md](docs/fase6-informe.md). Informes anteriores, con el
nombre antiguo: [docs/historial/](docs/historial/).

## Compilar

En Ubuntu 24.04:

```bash
sudo apt install gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools dosfstools binutils faketime
```

Go 1.24 o más nuevo, con `go` en el `PATH`.

```bash
scripts/build.sh
```

Resultado en `out/`: `speech-enabled-boot.iso`, `ventoy_grub.cfg`,
`speech-enabled-boot` (Linux), `speech-enabled-boot.exe` (Windows) y
`SHA256SUMS`.

La compilación es reproducible: con el mismo commit y las versiones de
`BUILDINFO`, `SHA256SUMS` sale igual. Los paquetes de Ubuntu vienen de
snapshot.ubuntu.com con fecha fija y SHA-256 (`build/packages.lock`).

### Publicar una versión

1. Cambia `VERSION` y agrega la sección en `CHANGELOG.md` y `CHANGELOG.en.md`.
2. Sube la etiqueta, por ejemplo `v0.0.1`, o lanza a mano la acción
   "Publicación". Corre toda la CI, arma el ZIP y crea la publicación.

## Pruebas

- Unitarias: `go test ./...`
- Arranque único con Ventoy real en QEMU: `sudo tests/fase0/oneshot_qemu.sh`
- Punta a punta en QEMU (BIOS, UEFI, sin sonido, otro disco, disco interno):
  `sudo tests/e2e/e2e_qemu.sh all out`
- Otro sistema de archivos: `sudo FS=ntfs tests/e2e/e2e_qemu.sh "bios uefi" out`
- Secure Boot: `sudo tests/e2e/secureboot_qemu.sh out`
- Instalador de Windows con Wine: `tests/wine/wine_test.sh out`

## Limitaciones conocidas

- Solo x86_64.
- Intel SOF: incluido, pero sin probar en equipos reales. Los notebooks AMD
  con DSP de audio probablemente queden sin voz.
- Secure Boot: la primera vez en cada computador hay que registrar la clave
  de Ventoy en una pantalla sin voz. Teclas exactas:
  [docs/secure-boot.md](docs/secure-boot.md).
- En BIOS antiguo, la memoria debe ir primera en el orden de arranque, y no
  se buscan imágenes en otros discos.
- Los instaladores que reinician varias veces vuelven a Speech-Enabled Boot.
  Para seguir, elige "Arrancar desde el disco interno".

## Licencia

GPLv3. Ver [LICENSE](LICENSE).
