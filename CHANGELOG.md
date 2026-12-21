# Cambios

Formato: una sección por versión, la más nueva arriba. Las notas de cada
publicación salen de aquí (`scripts/release-notes.sh`).

## Sin publicar

- Revisión rápida de cada imagen: lee el comienzo del archivo y avisa después
  del nombre si está incompleta (descarga o copia cortada), si es una ISO sin
  arranque o si el formato no corresponde.
- Las imágenes que no parecen arrancables se ocultan, y la voz dice cuántas
  hay. F2 las muestra u oculta (`show_unbootable`, desactivado por defecto).

## 0.0.1

Primera versión. Incluye todo lo de 0.0.1-rc.1 y además:

- Nuevo nombre: **Speech-Enabled Boot** (antes Bootvoice). Archivos y
  carpetas cambian a `speech-enabled-boot`. El nombre se dice con la voz
  inglesa.
- Si el equipo tiene más de un disco, al empezar se pregunta en cuál buscar
  las imágenes (memoria Ventoy, cada disco, o todos). Se recuerda la elección
  (`last_disk`). Retroceso vuelve a la pregunta.
- Manual de usuario integrado: H o F1 lo abren y se lee por secciones y
  párrafos. Incluye instalación, uso, solución de problemas y glosario, en
  los cuatro idiomas, y se incluye en la carpeta `docs` del ZIP.
- Arreglo: la voz se cortaba, sobre todo con un monitor o televisor HDMI.
  Cada frase abría y cerraba la salida de sonido, y el monitor tarda en
  activar el sonido cada vez, así que se perdía el comienzo de las frases.
  Ahora la salida queda abierta todo el tiempo, con silencio entre frases,
  y una salida HDMI lenta ya no frena a la principal.
- Textos en español de Chile con tuteo. Los mensajes de error dicen qué hacer.

- Idiomas: español e inglés. La tecla L alterna entre ellos. El ISO trae
  solo las voces de esos dos idiomas (11 MB menos).
- La lista empieza en la última imagen elegida (`remember_last`, activado por
  defecto). Inicio lleva a la primera.
- Guías en inglés: prueba en equipos reales, Secure Boot y el instalador de
  Windows.
- Al elegir una imagen, el equipo vuelve a la memoria aunque se haya elegido
  con el menú de arranque del equipo (F8, F12...). Solo en UEFI; en BIOS
  antiguo la memoria tiene que ir primero en el orden de arranque.
- Se quitó la voz automática en el sistema elegido (reglas por distribución).
  El programa arranca cada imagen tal como es; el lector de pantalla se activa
  como indique cada sistema.
- Imágenes en otras unidades: discos internos y otras memorias (NTFS, exFAT,
  FAT, ext4, XFS), solo lectura, en modo UEFI. Se leen con "en otro disco" al final.
- Sonido por HDMI y DisplayPort: si hay un monitor con sonido conectado, la
  voz sale también por él (gráficos Intel; AMD y NVIDIA según el equipo).

## 0.0.1-rc.1

Primera versión publicada (candidata).

Estado: probada en máquinas virtuales (QEMU) y con Wine. Todavía no se probó
en equipos reales ni en Windows real; ver "Estado" en el README.

- Selector hablado de imágenes para Ventoy: lista las ISO/IMG/VHD/EFI de la
  memoria, lee los nombres en voz alta y arranca la elegida una sola vez.
- Teclas: flechas, Inicio, Fin, Enter con confirmación, letras (Shift+H, L y R
  para esas letras), R repetir, H o F1 ayuda, + y - velocidad, Re Pág y Av Pág
  volumen, L idioma, Escape menú de Ventoy.
- Español (por defecto) e inglés; traducciones en JSON.
- Pitidos del altavoz interno si no hay tarjeta de sonido.
- El sistema elegido arranca con voz cuando se conoce cómo: Arch, Debian
  (instalador), Ubuntu escritorio, Linux Mint y Debian live; avisos para
  Fedora, Windows y openSUSE (Agama).
- Sonido de portátiles modernos (Intel SOF, SoundWire, perfiles UCM) y
  registro de diagnóstico `bootvoice/diag.log`.
- Entrada "Disco interno del equipo".
- Memoria en exFAT, NTFS, FAT32 o ext4.
- Secure Boot (con registro de la clave de Ventoy guiado por teclas).
- Instalador para Windows (`bootvoice.exe`, consola para NVDA y el Narrador):
  instala o quita Bootvoice y prepara la memoria con Ventoy2Disk.
- BIOS y UEFI x86_64. Imagen reproducible.
