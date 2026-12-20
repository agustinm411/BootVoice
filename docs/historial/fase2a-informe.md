# Fase 2A-1 — Informe: accesibilidad en la ISO destino

Objetivo: que la ISO elegida en Bootvoice arranque hablando, sin ayuda
de una persona vidente.

## Resumen

- Funciona con el plugin `conf_replace` de Ventoy: se reemplaza el menú
  de arranque de la ISO por una copia que elige sola la entrada con voz.
- Probado en QEMU con ISOs reales: Arch y Debian hablan en BIOS y UEFI.
- Ubuntu 24.04 escritorio: el parámetro `access=v3` ya no funciona
  (falta un programa en la ISO). Orca se activa con el plugin
  `injection` y habla, con una salvedad en QEMU (ver abajo).
- Propuesta: Bootvoice genera las copias desde la propia ISO, con
  reglas por distribución en JSON, y escribe las entradas solo para la
  ISO elegida (one-shot). Detalle y alternativas abajo.

## Cómo arranca Ventoy una ISO Linux

Ventoy no pasa parámetros al kernel. Arranca el cargador de la propia
ISO (isolinux, syslinux, GRUB o systemd-boot) y este lee su menú. Por
eso no basta con tocar `ventoy_grub.cfg`: hay que cambiar el menú de la
ISO. Ventoy ofrece dos plugins para eso (verificado en su código fuente):

- `conf_replace`: entradas `{"iso", "org", "new"}`. Al leer el archivo
  `org` de la ISO, se entrega `new` de la memoria USB.
  - Máximo 2 reemplazos por ISO y modo. Admite secciones
    `conf_replace_legacy` y `conf_replace_uefi`, o sea 2 en BIOS y 2 en UEFI.
  - Archivo nuevo de 1 MB como máximo.
  - Solo ISO9660 (no UDF).
  - `"img": 1` reemplaza también dentro de la imagen EFI embebida.
    Necesario en Arch UEFI: systemd-boot lee `loader.conf` de esa imagen FAT.
- `injection`: un `.tar.gz` que Ventoy descomprime sobre el initramfs de
  la ISO, después de desempaquetarlo. Sirve para sustituir un script del
  arranque.

Ambos se leen de `ventoy.json` al iniciar Ventoy. No se pueden activar
desde el despachador de Bootvoice.

## Matriz por distribución

| ISO | BIOS | UEFI | Cómo se activa la voz | Prueba QEMU |
|---|---|---|---|---|
| Arch 2026.12.01 | syslinux `archiso_sys.cfg` | systemd-boot `loader.conf` (con `img`) | entrada `archspeech` / `02-archiso-speech-linux.conf` (`accessibility=on`, espeakup) | BIOS 37 s, UEFI 43 s de voz |
| Debian 13.8 netinst | isolinux `spkgtk.cfg` | GRUB `grub.cfg` | entrada "Install with speech synthesis" (`speakup.synth=soft`) | BIOS 225 s, UEFI 226 s de voz |
| Ubuntu 24.04.5 escritorio | GRUB `grub.cfg` | el mismo | `access=v3` roto; Orca con `injection` (override de gsettings) | UEFI: Orca habla (ver salvedad). BIOS no probado: usa el mismo `grub.cfg` |
| Debian Live 13.8 GNOME | isolinux | GRUB | sin parámetro para la sesión live; solo el instalador tiene voz | no probado |
| Fedora 45 Workstation | GRUB `grub2/grub.cfg` | el mismo | sin parámetro; Orca con Super+Alt+S | no probado |
| Linux Mint | — | — | probablemente como Ubuntu (casper) | no descargado (mirror caído) |
| Windows | — | — | Narrador con Ctrl+Win+Enter | solo documentar |

Notas:

- Debian netinst en BIOS ya arranca solo con voz a los 30 s. En UEFI
  espera para siempre. Con el reemplazo, ambos arrancan con voz a los 2 s.
- Arch: el menú UEFI original arranca la entrada sin voz a los 15 s.
- Ubuntu: `locale=es_ES.UTF-8` en el reemplazo deja el escritorio en
  español. El idioma se tomará de `bootvoice.json`.
- En Ubuntu 24.04.5, el script del initramfs `30accessibility` llama a
  `/usr/bin/casper-a11y-enable`, que ya no está en la ISO:
  `access=v3` no hace nada. El registro serie lo muestra.

### Ubuntu en detalle

- Sin cambios (línea base): escritorio sin sonido, Orca no se activa.
- Con `injection`: se sustituye `scripts/casper-bottom/30accessibility`
  por uno que escribe un override de gsettings
  (`screen-reader-enabled=true`) y recompila los esquemas. Resultado:
  la clave queda en `true` y la sesión lanza Orca sola.
- Salvedad: en QEMU sin KVM, Orca aborta al iniciar ("TIMEOUT: something
  has hung") porque speech-dispatcher tarda demasiado en la emulación.
  Al relanzarlo, Orca lee el instalador en cada tecla (9 tramos de voz,
  13,8 s en 80 s). En hardware real no se espera el problema, pero en
  2A-2 añadiré un reintento: si Orca no está corriendo al minuto, se
  relanza.
- El instalador gráfico quedó en español gracias a `locale=es_ES.UTF-8`.

## Mecanismo propuesto

1. Reglas por distribución en JSON (`/bootvoice/a11y/rules/*.json`),
   ampliables. Cada regla dice cómo reconocer la ISO (archivos dentro)
   y qué transformar: archivo de origen, cambios (entrada por defecto,
   tiempo de espera, parámetros) y si va en BIOS, UEFI o ambos.
2. Al elegir una ISO, Bootvoice la abre (ISO9660 en Go, sin montar),
   reconoce la distribución, genera las copias en `/bootvoice/a11y/` y
   escribe las entradas `conf_replace_*` / `injection` de esa ISO en
   `ventoy.json`, con la escritura atómica y copia de seguridad que ya
   tenemos.
3. Al volver a Bootvoice en el siguiente arranque, quita esas entradas.
4. Bootvoice anuncia: "Ubuntu 24.04 escritorio, 64 bits. Con lector de
   pantalla." Si no hay regla, avisa del atajo conocido (por ejemplo
   Super+Alt+S) o de que la ISO no tiene modo con voz conocido.

### Alternativas

- A. Entradas fijas: Bootvoice escribe las entradas de todas las ISOs
  conocidas al instalar o al detectar ISOs nuevas. Las ISOs arrancan con
  voz también desde el menú normal de Ventoy.
  - Pro: menos escrituras en `ventoy.json`.
  - Contra: cambia el comportamiento para usuarios videntes del mismo
    USB; muchas entradas; hay que regenerar si cambia una ISO.
- B. One-shot (la propuesta): solo la ISO elegida, solo ese arranque.
  - Pro: el menú normal de Ventoy no cambia; menos riesgo.
  - Contra: dos escrituras de `ventoy.json` por ciclo. Si no se vuelve a
    Bootvoice (por ejemplo, arranca el disco interno), la entrada queda
    hasta la siguiente vez; es inofensiva.
- C. Solo anunciar el atajo: sin tocar la ISO. Útil como último recurso.

Recomiendo B, con C para ISOs sin regla, y una opción en
`bootvoice.json` para elegir A.

## Riesgos

- Las reglas dependen de la versión de cada ISO. Mitigación: reconocer
  por contenido, transformar con cambios pequeños (no copias completas),
  y si la transformación no encuentra lo esperado, no tocar la ISO y
  avisar.
- Límite de 2 reemplazos por modo: alcanza para las ISOs probadas.
- ISOs solo UDF (Windows): `conf_replace` no aplica. Fuera de alcance.
- `injection` sustituye un script de la ISO: si la ISO cambia ese
  script, la regla debe actualizarse.
- Un error en `ventoy.json` puede dejar el USB sin menú. Ya mitigado:
  validación, escritura atómica, copia `.bootvoice.bak`.
- Leer ISO9660 en Go: código nuevo (Rock Ridge, El Torito para la
  imagen EFI). Hay un prototipo en Python (`tools/isohttp.py`).

## Pruebas realizadas

Script: `tests/fase2/a11y_proto.sh` (quitado en la fase 4; lo reemplaza
`tests/e2e/a11y_qemu.sh`). Creaba un USB Ventoy 1.1.19 de 12 GB,
copia las ISOs, instala Bootvoice, genera los reemplazos desde las ISOs,
pide el arranque one-shot de cada ISO y la arranca en QEMU (TCG, 4 GB,
intel-hda). Mide los segundos con sonido en el WAV grabado y guarda
capturas de pantalla.

```bash
sudo tests/fase2/a11y_proto.sh DIR_ISOS out DIR_TRABAJO uefi arch debian ubuntu
```

Resultados en la matriz de arriba.

## Decisión e implementación (2A-2)

Elegida la opción B (one-shot), con C (aviso del atajo) para las imágenes
conocidas sin modo con voz automático.

- `internal/iso9660`: lector ISO9660 en Go (Rock Ridge, sin montar).
- `internal/a11y`: reglas JSON (`rules/`), plan por modo (BIOS/UEFI),
  escritura de las entradas en `ventoy.json` y limpieza.
  - Las entradas propias se reconocen porque apuntan a `/bootvoice/a11y/`.
  - Se usa `conf_replace_uefi` / `_legacy` (o `injection_*`) si el usuario
    ya tiene esa sección; si no, la sección general.
  - Si el usuario ya configuró `conf_replace` o `injection` para esa imagen
    (también `injection` por carpeta, `parent`), no se toca nada.
  - Si un cambio de la regla no encuentra su texto, la imagen arranca como está.
- Selector: "arranca con voz" en la lista y en la confirmación; el atajo
  (Fedora, Windows) antes de la confirmación y al arrancar.
- Al iniciar, Bootvoice quita las entradas del arranque anterior y borra los
  archivos generados (con `sync`, por si el equipo se apaga en el selector).
- Desinstalar también quita las entradas pendientes.
- Ubuntu: el script inyectado activa Orca y deja un vigilante: durante 20
  minutos, si Orca no está corriendo, lo relanza (hasta 10 veces); si la
  persona lo apaga, se respeta. En QEMU sin KVM Orca aborta varias veces
  mientras la sesión carga; en hardware real debería arrancar a la primera.
- Idioma de la ISO destino: `locale` del archivo de idioma. Para español es
  `es_ES.UTF-8`: con `es_MX.UTF-8` el instalador de Ubuntu queda en inglés
  (solo ofrece "Español").
- `bootvoice.json`: `"target_accessibility": true` por defecto.
- Subcomandos: `bootvoice a11y` (qué regla reconoce cada imagen) y
  `bootvoice set-next -a11y`.
- Prueba E2E: `tests/e2e/a11y_qemu.sh`. Elige la ISO con el teclado en
  Bootvoice, arranca la ISO grabando el audio y comprueba la limpieza.

### Resultados de la E2E (`tests/e2e/a11y_qemu.sh`, QEMU sin KVM)

Elección con el teclado en Bootvoice, arranque de la ISO con voz y limpieza:

| ISO | BIOS | UEFI |
|---|---|---|
| Arch 2026.12.01 | 8/8, 35,9 s de voz | 8/8, 40,6 s de voz |
| Debian 13.8 netinst | 8/8, 140,2 s | 8/8, 136,0 s |
| Ubuntu 24.04.5 escritorio | 8/8, 37,9 s | 8/8, 35,4 s |

- En Ubuntu la prueba pulsa Tab cada minuto (Orca habla al cambiar el
  foco). En Arch y Debian no se pulsa nada: una tecla corta la lectura de
  speakup.
- La E2E anterior (`tests/e2e/e2e_qemu.sh all`) sigue pasando: 29/29.
- `bootvoice.iso` sigue en 37 MB y la compilación es reproducible (dos
  compilaciones, mismos SHA-256).
