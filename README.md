# Speech-Enabled Boot

Selector hablado de imágenes para memorias USB con Ventoy.

[English version](README.en.md)

## Qué es

Ventoy permite arrancar muchas imágenes (ISO, IMG, VHD, WIM, EFI) desde una
sola memoria USB. Su menú es solo visual: una persona ciega no puede saber
qué imagen está eligiendo.

Speech-Enabled Boot añade un selector que habla. Al arrancar desde la memoria:

1. Se oye un pitido y luego una voz que da las instrucciones.
2. Con las flechas se recorre la lista de imágenes y se escucha cada nombre.
3. Al confirmar con Enter, el equipo reinicia y arranca esa imagen una sola vez.
4. En el arranque siguiente vuelve a aparecer Speech-Enabled Boot.

Idioma por defecto: español. También incluye inglés, portugués de Brasil y
francés, y se pueden añadir más.

## Estado

Versión 0.0.1, la primera publicada. Probada en máquinas virtuales (QEMU, con
BIOS, UEFI y Secure Boot), el instalador de Windows con Wine, y en una
computadora de escritorio real en UEFI (auriculares USB, arranque de Ubuntu
elegido con el menú de arranque del equipo). Todavía no se probó:

- En portátiles, en especial el sonido de los Intel recientes (SOF), y el
  registro de la clave de Secure Boot.
- El instalador de Windows en un Windows real, con NVDA o el Narrador.

Si la prueba, los informes son muy bienvenidos: la guía
[docs/prueba-hardware.md](docs/prueba-hardware.md) explica cómo hacerlo.

## Requisitos

- Una memoria USB con Ventoy (probado con Ventoy 1.1.19). Desde Windows, el
  instalador de Speech-Enabled Boot puede instalar Ventoy en la memoria.
- Equipo x86_64 (64 bits), con arranque UEFI o BIOS tradicional.
- Para oír la voz: tarjeta de sonido compatible (Intel HDA, USB, AC97, Intel
  SOF de portátiles recientes y otras). Si no hay sonido, Speech-Enabled Boot usa
  pitidos del altavoz interno.

## Instalación

### Desde Windows

Un programa de consola, en español o inglés según Windows, que se usa con
NVDA o el Narrador: frases cortas, una por línea, y respuestas con un número
y Enter. Guía paso a paso: `docs/prueba-windows.md`.

1. Descargar `speech-enabled-boot-0.0.1-windows-x86_64.zip` de la página de
   publicaciones (Releases) del proyecto en GitHub y descomprimirlo
   ("Extraer todo").
2. Si la memoria todavía no tiene Ventoy: descargar el ZIP de Ventoy para
   Windows (github.com/ventoy/Ventoy/releases) y descomprimirlo dentro de la
   carpeta `speech-enabled-boot-0.0.1`.
3. Abrir `speech-enabled-boot.exe`. Opciones:
   1. Instalar Speech-Enabled Boot en una memoria que ya tiene Ventoy.
   2. Preparar una memoria con Ventoy (borra la memoria; pide escribir
      BORRAR) e instalar Speech-Enabled Boot. Usa Ventoy2Disk en modo de línea de
      comandos y Windows pide permiso de administrador.
   3. Quitar Speech-Enabled Boot.
   4. Ver el estado de las memorias.

Instalar o quitar Speech-Enabled Boot no necesita permisos de administrador ni toca
otros discos: solo memorias con la estructura de Ventoy. El disco de Windows
nunca se ofrece. Si Windows avisa "Windows protegió su PC" (el programa no
está firmado): "Más información" y "Ejecutar de todas formas".

También se puede usar desde la línea de comandos:
`speech-enabled-boot.exe install|uninstall|status|ventoy`, con `-target E:`, `-yes`,
`-lang es|en`, y para `ventoy`: `-gpt`, `-nosb` (sin Secure Boot), `-all`
(ofrecer también discos que no son USB).

### Desde Linux

Con la memoria conectada:

1. Descargar el ZIP de la última versión desde la página de publicaciones
   (Releases) del proyecto en GitHub, por ejemplo
   `speech-enabled-boot-0.0.1-linux-x86_64.zip`, y su archivo `.sha256`.
2. Comprobar y descomprimir:

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
```

```bash
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

3. Averiguar el nombre del disco de la memoria, por ejemplo con `lsblk`.
4. Entrar a la carpeta y ejecutar el instalador:

```bash
cd speech-enabled-boot-0.0.1
```

```bash
sudo ./install.sh /dev/sdX
```

Si compiló Speech-Enabled Boot usted mismo (ver "Compilar"), use
`sudo scripts/install.sh --from out /dev/sdX` desde el repositorio.

Cambie `/dev/sdX` por el disco de su memoria. El instalador:

- Comprueba que el disco tenga Ventoy.
- No formatea nada ni borra sus imágenes.
- Copia `speech-enabled-boot.iso` a la carpeta `/speech-enabled-boot` de la memoria.
- Añade a `/ventoy/ventoy.json` la línea que hace arrancar Speech-Enabled Boot,
  conservando el resto de su configuración, con copia de respaldo
  (`ventoy.json.speech-enabled-boot.bak`).
- Si ya tenía un `ventoy_grub.cfg`, lo conserva como `ventoy_grub_user.cfg`
  (se abre con F6 desde el menú de Ventoy).

También se puede indicar la carpeta donde está montada la memoria en lugar del disco.

### Desinstalar

Desde Windows: opción 3 de `speech-enabled-boot.exe`. Desde Linux, en la carpeta del ZIP:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

Restaura la configuración anterior de Ventoy. Se conserva `speech-enabled-boot.json`.

## Uso

Al arrancar desde la memoria, Speech-Enabled Boot dice cuántas imágenes encontró, las
instrucciones y la primera imagen, por ejemplo: "1 de 12, Ubuntu 24.04
escritorio, 64 bits".

### Teclas

- Flecha arriba y flecha abajo: moverse por la lista y escuchar cada imagen.
- Inicio y Fin: ir a la primera o a la última imagen.
- Enter: elegir. Speech-Enabled Boot pregunta "¿Arrancar X? Enter para sí, Escape para no".
- Una letra: saltar a la siguiente imagen que empieza con esa letra.
  Para H, L y R, que son órdenes, mantenga Mayúsculas (Shift) y pulse la letra.
- R: repetir la imagen actual.
- H o F1: ayuda hablada.
- Más y menos: velocidad de la voz.
- Re Pág y Av Pág: volumen.
- L: cambiar de idioma (se anuncia en el idioma nuevo). Orden: inglés,
  español, francés, portugués.
- Escape: abrir el menú normal de Ventoy.

Si no se pulsa ninguna tecla durante 30 segundos, se repiten las instrucciones.

La lista empieza en la última imagen elegida: tras reiniciar un instalador,
basta con Enter para volver a él. Inicio lleva a la primera.

Nota: con Bloq Mayús activado, H, L y R saltan a imágenes en lugar de ser
órdenes. F1 siempre es la ayuda.

### Imágenes en otras unidades

Speech-Enabled Boot también busca imágenes en las otras unidades del equipo: discos
internos y otras memorias o discos USB. Se leen después de las de la memoria,
con "en otra unidad" al final: "4 de 6, Ubuntu 24.04, en otra unidad".

- Sistemas de archivos: NTFS, exFAT, FAT, ext4 y XFS. Las unidades se abren
  solo para lectura: Speech-Enabled Boot no cambia nada en ellas.
- Busca hasta cuatro carpetas de profundidad (por ejemplo
  `Usuarios\Ana\Descargas`) y salta las carpetas del sistema (`Windows`,
  `Archivos de programa`, `AppData`, `/usr`...). Una partición con un archivo
  `.ventoyignore` en la raíz no se revisa.
- Al elegir una, Ventoy la arranca como en su modo "explorar" (F2).
- Solo en modo UEFI. En BIOS antiguo Ventoy no llega a arrancarlas y no se
  listan.
- No se leen unidades cifradas (BitLocker) ni la partición de Windows si
  Windows quedó en hibernación de forma que no se pueda abrir.

Se puede desactivar con `"other_drives": false` en `speech-enabled-boot.json`.

### Disco interno del equipo

La última entrada de la lista es "Disco interno del equipo". Arranca el
sistema instalado en la computadora (Windows, Linux) sin quitar la memoria.
Sirve, por ejemplo, cuando un instalador reinicia y hay que seguir con el
sistema recién instalado.

- BIOS: arranca el primer disco que no es la memoria.
- UEFI: busca el gestor de arranque de Windows o de una distribución conocida
  en los otros discos; si no encuentra ninguno, devuelve el control a la
  computadora, que sigue con la siguiente opción de arranque.
- Si no hay nada que arrancar, vuelve Speech-Enabled Boot.

Se puede quitar con `"local_disk_entry": false` en `speech-enabled-boot.json`.

### Si el arranque elegido no funciona

Antes de arrancar una imagen, el arranque de la memoria borra el pedido de
`/speech-enabled-boot/grubenv` y comprueba que se borró. Si no se puede (por ejemplo, con
un sistema de archivos que GRUB no sabe escribir), no arranca la imagen, para
no quedar en un ciclo. Vuelve Speech-Enabled Boot y lo dice al empezar.

### Si no hay sonido

Speech-Enabled Boot nunca queda en silencio: si no encuentra tarjeta de sonido, usa
pitidos del altavoz interno del PC.

Si hay un monitor o televisor conectado por HDMI o DisplayPort, la voz sale
también por él, además de la tarjeta de sonido. Incluye los gráficos Intel;
con AMD y NVIDIA puede funcionar o no, según el equipo.

Muchos portátiles no tienen ese altavoz. Si un equipo queda en silencio,
Speech-Enabled Boot deja un informe en la memoria, `speech-enabled-boot/diag.log`. La guía
[docs/prueba-hardware.md](docs/prueba-hardware.md) explica cómo probar un
equipo y enviar ese informe.

- Al moverse por la lista: un tono; más grave cerca del principio y más agudo
  cerca del final.
- Principio o fin de la lista: dos tonos graves.
- Pregunta de confirmación: dos tonos que suben.
- Elección aceptada: tres tonos que suben.
- Error: un tono grave y largo.

## Lector de pantalla del sistema elegido

Speech-Enabled Boot arranca la imagen tal como es, sin cambiar sus menús. El lector de
pantalla del sistema elegido se activa como lo indique ese sistema. Algunos
atajos comunes:

- Windows (instalación y escritorio): Control, Windows y Enter activa el
  Narrador.
- Ubuntu, Fedora y otros escritorios GNOME: Súper, Alt y S activa Orca.
- Debian, instalador: en el menú de arranque, la tecla S y Enter elige la
  instalación con síntesis de voz.

## Configuración

El archivo `speech-enabled-boot.json`, en la raíz de la memoria, guarda las preferencias.
Los cambios hechos con el teclado (idioma, velocidad, volumen) se guardan ahí.

```json
{
    "language": "es",
    "voice": "",
    "rate": 160,
    "volume": 80,
    "idle_repeat_seconds": 30,
    "local_disk_entry": true,
    "remember_last": true,
    "aliases": {
        "/iso/Win11_24H2_Spanish_x64.iso": "Windows 11 para reinstalar"
    }
}
```

- `language`: idioma de la interfaz (`es`, `en`, `pt`, `fr`).
- `voice`: voz de espeak-ng. Vacío: la del idioma (por ejemplo `es-419`).
- `rate`: velocidad de la voz, de 80 a 400 palabras por minuto.
- `volume`: volumen, de 10 a 100.
- `idle_repeat_seconds`: segundos sin teclas antes de repetir las instrucciones.
  0 desactiva la repetición.
- `local_disk_entry`: mostrar la entrada "Disco interno del equipo".
- `remember_last`: empezar la lista en la última imagen elegida (Speech-Enabled Boot
  la guarda en `last_image`).
- `other_drives`: buscar imágenes también en las otras unidades.
- `hdmi_audio`: hablar también por HDMI o DisplayPort si hay un monitor con
  sonido conectado.
- `aliases`: nombre que se leerá para cada imagen.

Speech-Enabled Boot también usa los alias de `menu_alias` de `ventoy.json`.
Si una imagen tiene alias en los dos archivos, se usa el de `speech-enabled-boot.json`.

### Cómo se leen los nombres de archivo

Sin alias, el nombre del archivo se convierte en texto legible:

- `ubuntu-24.04.1-desktop-amd64.iso` se lee "Ubuntu 24.04.1 escritorio, 64 bits".
- `debian-12.7.0-amd64-netinst.iso` se lee "Debian 12.7.0 instalación por red, 64 bits".
- `Win11_23H2_Spanish_x64v2.iso` se lee "Windows 11 23H2 español, 64 bits".

Para comprobar cómo se leerá un nombre:

```bash
out/speech-enabled-boot name -lang es mi-imagen.iso
```

## Traducciones

Los textos están en `internal/i18n/lang/` (un archivo JSON por idioma).
Para añadir o corregir un idioma sin recompilar, copie el archivo a la carpeta
`/speech-enabled-boot/lang/` de la memoria, por ejemplo `/speech-enabled-boot/lang/pt.json`.

Cada archivo tiene:

- `code`, `name` y `voice` (voz de espeak-ng).
- `messages`: los mensajes de la interfaz.
- `words`: palabras de los nombres de archivo a traducir (por ejemplo `desktop`).
- `arch`: arquitecturas (por ejemplo `amd64` a "64 bits").
- `files`: tipo de archivo que se añade al nombre (por ejemplo `img`).

## Cómo funciona

- `ventoy.json` contiene `"VTOY_DEFAULT_IMAGE": "F6>speech-enabled-boot"`. Así Ventoy
  ejecuta `/ventoy/ventoy_grub.cfg` en cada arranque, antes de su menú.
- Ese archivo lee la variable `bv_next` de `/speech-enabled-boot/grubenv` (el mismo
  formato que usa `grub-reboot`).
  - Si hay una imagen pedida, borra el pedido, comprueba que se borró, y la arranca.
  - Si no hay pedido, arranca `speech-enabled-boot.iso`.
  - Si algo falla, se muestra el menú normal de Ventoy. La memoria nunca queda
    sin poder arrancar.
- `speech-enabled-boot.iso` es un Linux mínimo (kernel de Ubuntu 24.04 e initramfs con
  busybox, ALSA y espeak-ng). El selector está escrito en Go.
- En UEFI, `speech-enabled-boot.iso` arranca con la cadena firmada de Ubuntu (shim y
  GRUB firmados, núcleo firmado), así funciona también con Secure Boot.
- Al elegir, el selector escribe `bv_next` y reinicia.
- En portátiles con sonido ASoC (Intel SOF, SoundWire) aplica el perfil UCM
  de la tarjeta con `alsaucm` (altavoces si los hay, si no auriculares) y usa
  la salida que indica el perfil.

Más detalles: [docs/fase0-informe.md](docs/fase0-informe.md) y
[docs/fase2a-informe.md](docs/fase2a-informe.md).

## Compilar

En Ubuntu 24.04 (o Debian reciente):

```bash
sudo apt install gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools dosfstools binutils faketime
```

Go 1.24 o más nuevo (go.dev/dl), con `go` en el `PATH`.

```bash
scripts/build.sh
```

El resultado queda en `out/`: `speech-enabled-boot.iso` (unos 61 MB), `ventoy_grub.cfg`,
`speech-enabled-boot` (instalador para Linux), `speech-enabled-boot.exe` (instalador para Windows)
y `SHA256SUMS`.

Los paquetes de Ubuntu se descargan de snapshot.ubuntu.com con fecha fija y se
verifican con SHA-256 (`build/packages.lock`).

La compilación es reproducible: con el mismo commit y las mismas versiones de
las herramientas (anotadas en `BUILDINFO`), `SHA256SUMS` sale igual en
cualquier máquina. Para comparar con una versión publicada:
`SOURCE_DATE_EPOCH=$(git log -1 --format=%ct) scripts/build.sh`.

Las dependencias de Ubuntu 24.04 se pueden instalar con
`sudo scripts/ci-deps.sh build` (o `e2e` para las pruebas en QEMU).

### Publicar una versión

1. Cambiar el número en `VERSION` y añadir la sección en `CHANGELOG.md` y
   `CHANGELOG.en.md`.
2. Subir una etiqueta igual, por ejemplo `v0.0.1`. Una versión con guion
   (`v0.0.1-rc.1`) se publica como candidata (prerelease).
3. La acción "Publicación" de GitHub corre toda la CI (pruebas, compilación
   doble para comprobar que es reproducible, pruebas en QEMU), arma el ZIP con
   `scripts/package.sh` y crea la publicación con las notas de los dos
   CHANGELOG.

La misma acción se puede lanzar a mano en cualquier rama: arma el ZIP sin
publicarlo. `speech-enabled-boot version` muestra la versión, que también aparece en
`speech-enabled-boot/diag.log`.

## Pruebas

- Pruebas unitarias: `go test ./...`
- Mecanismo de arranque único con Ventoy real en QEMU: `sudo tests/fase0/oneshot_qemu.sh`
- Prueba de punta a punta en QEMU, BIOS y UEFI, con audio, sin tarjeta de
  sonido y con disco interno: `sudo tests/e2e/e2e_qemu.sh all out`
- Lo mismo con otro sistema de archivos en la memoria:
  `sudo FS=ntfs tests/e2e/e2e_qemu.sh "bios uefi" out` (también `fat32`, `ext4`)
- Secure Boot, con el registro de la clave hecho solo con teclas:
  `sudo tests/e2e/secureboot_qemu.sh out`
- Instalador de Windows con Wine (instalar, quitar, Ventoy2Disk falso):
  `tests/wine/wine_test.sh out`

## Limitaciones conocidas

- Solo x86_64.
- Sonido Intel SOF (portátiles desde 2019): se incluyen los controladores, el
  firmware y los perfiles UCM, pero QEMU no puede emularlo y todavía no se
  probó en equipos reales. Los portátiles AMD con DSP de audio probablemente
  queden sin voz: Ubuntu 24.04 no trae ese firmware.
- Arranque seguro (Secure Boot): funciona, pero la primera vez en cada
  computadora hay que registrar la clave de Ventoy en una pantalla sin voz.
  La guía [docs/secure-boot.md](docs/secure-boot.md) da las teclas exactas.
- Si la memoria se elige con el menú de arranque del equipo (F8, F12...), al
  reiniciar el equipo vuelve a la memoria en modo UEFI. En modo BIOS antiguo
  no puede: la memoria tiene que ir primero en el orden de arranque
  (configuración de la BIOS), o tras elegir una imagen arranca el disco
  interno.
- Sistemas de archivos de la memoria probados: exFAT (el de Ventoy), NTFS,
  FAT32 y ext4. Si Windows dejó la memoria NTFS sin expulsar, Speech-Enabled Boot la
  monta igual.
- Los instaladores que reinician varias veces (Windows) vuelven a Speech-Enabled Boot en
  el segundo arranque, igual que Ventoy vuelve a su menú. Para seguir con el
  sistema instalado, elija "Disco interno del equipo".

## Licencia

GPLv3. Ver [LICENSE](LICENSE).
