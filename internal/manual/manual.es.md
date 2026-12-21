# Manual de usuario de Speech-Enabled Boot

Versión 0.0.2, diciembre de 2026.

Speech-Enabled Boot es un selector hablado para memorias USB con Ventoy. Al encender el equipo desde la memoria, una voz lee la lista de imágenes (ISO, IMG, VHD, WIM, EFI) y tú eliges con el teclado cuál arrancar. No necesitas ver la pantalla.

Este manual se puede escuchar dentro del programa: pulsa H o F1. Flecha abajo y flecha arriba leen el párrafo siguiente y el anterior. Flecha derecha y flecha izquierda saltan a la sección siguiente y a la anterior. Escape cierra el manual.

## Qué necesitas

- Una memoria USB con Ventoy. Se probó con Ventoy 1.1.19. Si tu memoria todavía no tiene Ventoy, el instalador de Windows puede ponerlo.
- Un equipo de 64 bits (x86_64) que arranque en modo UEFI o en BIOS tradicional.
- Para oír la voz: una tarjeta de sonido, unos auriculares USB, o un monitor o televisor con sonido conectado por HDMI o DisplayPort. Si no hay sonido, el programa usa pitidos del altavoz interno del equipo, si lo tiene.

## Instalar desde Windows

El instalador es un programa de consola en español o inglés, según el idioma de Windows. Funciona con NVDA y con el Narrador: escribe frases cortas, una por línea, y se responde con un número y Enter.

1. Descarga el archivo speech-enabled-boot-0.0.2-windows-x86_64.zip de la página de publicaciones (Releases) del proyecto en GitHub.
2. Descomprímelo con "Extraer todo".
3. Si tu memoria no tiene Ventoy, descarga también el ZIP de Ventoy para Windows desde github.com/ventoy/Ventoy/releases y descomprímelo dentro de la carpeta speech-enabled-boot-0.0.2.
4. Conecta la memoria y abre speech-enabled-boot.exe.
5. Elige una opción con su número y Enter. Opción 1: instalar en una memoria que ya tiene Ventoy. Opción 2: preparar una memoria con Ventoy e instalar; borra todo lo que tiene la memoria y pide que escribas BORRAR para confirmar. Opción 3: quitar Speech-Enabled Boot. Opción 4: ver el estado de las memorias.
6. Cuando termine, escucharás "Listo". Ya puedes copiar imágenes a la memoria.

Si Windows avisa "Windows protegió su PC", el programa no está firmado: elige "Más información" y luego "Ejecutar de todas formas".

Instalar o quitar no necesita permisos de administrador. Solo se ofrecen memorias con Ventoy; el disco de Windows nunca aparece. La opción 2 sí pide permiso de administrador, porque instala Ventoy.

## Instalar desde Linux

1. Descarga speech-enabled-boot-0.0.2-linux-x86_64.zip y su archivo .sha256 desde la página de publicaciones del proyecto.
2. Comprueba la descarga y descomprímela. En una terminal:

```bash
sha256sum -c speech-enabled-boot-0.0.2-linux-x86_64.zip.sha256
unzip speech-enabled-boot-0.0.2-linux-x86_64.zip
```

3. Averigua el nombre del disco de la memoria, por ejemplo con el comando lsblk. Suele ser /dev/sdb o /dev/sdc.
4. Entra a la carpeta y ejecuta el instalador, cambiando /dev/sdX por el disco de tu memoria:

```bash
cd speech-enabled-boot-0.0.2
sudo ./install.sh /dev/sdX
```

El instalador comprueba que el disco tenga Ventoy. No formatea nada ni borra tus imágenes. Copia el programa a la carpeta speech-enabled-boot de la memoria y añade a la configuración de Ventoy la línea que lo hace arrancar, con una copia de respaldo.

## Actualizar

Para actualizar, instala la versión nueva sobre la misma memoria, desde Windows o desde Linux, como en una instalación normal.

## Primer arranque

1. Conecta la memoria y enciende el equipo.
2. Abre el menú de arranque del equipo y elige la memoria USB. La tecla depende del fabricante; las más comunes son F12, F11, F10, F8 y Escape. En muchos equipos también se puede poner la memoria primero en el orden de arranque.
3. Espera el pitido. Unos segundos después, la voz da la bienvenida.
4. Si el equipo tiene otros discos con imágenes, la voz pregunta en qué disco buscar. Si no, lee cuántas imágenes encontró y la primera.

Si en un minuto no oyes nada, revisa la sección "Si no hay sonido".

## Elegir el disco

Cuando el equipo tiene más de un disco, la voz pregunta: "¿En qué disco busco las imágenes?". Cada disco se nombra con su tipo, su modelo y su tamaño, por ejemplo "Disco interno, Samsung SSD 970, 512 gigabytes".

- Flecha arriba y flecha abajo: recorrer los discos.
- Enter: buscar en el disco elegido.
- La última opción es "Todos los discos": busca en todos.

La primera opción es siempre la memoria Ventoy. La próxima vez, la pregunta empieza en el disco que elegiste.

Desde la lista de imágenes, la tecla Retroceso vuelve a esta pregunta para cambiar de disco.

Si solo está la memoria Ventoy, no hay pregunta: el programa busca en la memoria y lo dice.

## Elegir y arrancar una imagen

La voz dice cuántas imágenes encontró, las instrucciones y la imagen actual, por ejemplo "1 de 12, Ubuntu 24.04 escritorio, 64 bits".

1. Recorre la lista con flecha arriba y flecha abajo.
2. Pulsa Enter sobre la imagen que quieres. La voz pregunta "¿Arrancar Ubuntu 24.04 escritorio, 64 bits? Enter para sí, Escape para no".
3. Pulsa Enter otra vez para confirmar. El equipo se reinicia y arranca esa imagen una sola vez.
4. En el arranque siguiente vuelve Speech-Enabled Boot, en la última imagen elegida. Así, si un instalador reinicia el equipo, basta con Enter para volver a él.

Speech-Enabled Boot revisa el comienzo de cada imagen. Las que no parecen arrancables quedan ocultas, y la voz dice cuántas son al empezar. Pulsa F2 para mostrarlas u ocultarlas. Cuando se muestran, el problema se dice después del nombre:

- "archivo incompleto, puede no arrancar": el archivo es más chico de lo que debería. Pasa cuando una descarga o una copia se cortó. Descárgala o cópiala de nuevo.
- "no es arrancable": es una ISO de solo datos, sin arranque.
- "formato no reconocido, puede estar dañado": el comienzo del archivo no es el de ese formato. Puede estar dañado o tener una extensión equivocada.

Una imagen mostrada con aviso se puede elegir igual. Si no hay aviso, la imagen igual puede estar dañada en otra parte: la revisión solo lee el comienzo del archivo.

## Teclas

- Flecha arriba y flecha abajo: moverse por la lista.
- Inicio y Fin: ir a la primera o a la última entrada.
- Enter: elegir. En la pregunta de confirmación, Enter dice que sí.
- Escape: en la pregunta de confirmación, dice que no. En la lista, abre el menú normal de Ventoy.
- Una letra: saltar a la siguiente entrada que empieza con esa letra. Para H, L y R, que son órdenes, mantén Mayúsculas y pulsa la letra.
- R: repetir la entrada actual.
- H o F1: abrir este manual.
- F2: mostrar u ocultar las imágenes que no parecen arrancables.
- Retroceso: volver a la pregunta del disco.
- Más y menos: subir y bajar la velocidad de la voz.
- Retroceder página y Avanzar página: subir y bajar el volumen.
- L: cambiar de idioma. Se anuncia en el idioma nuevo. Los idiomas son español e inglés.

Si no pulsas ninguna tecla durante 30 segundos, la voz repite las instrucciones.

Con Bloq Mayús activado, H, L y R saltan a entradas en lugar de ser órdenes. F1 siempre abre el manual.

## Leer este manual

- H o F1: abrir el manual. Se anuncia cuántas secciones tiene y el título de la primera.
- Flecha abajo: párrafo siguiente. Al terminar una sección, pasa al título de la siguiente.
- Flecha arriba: párrafo anterior.
- Flecha derecha: sección siguiente.
- Flecha izquierda: sección anterior.
- Inicio: principio del manual. Fin: último párrafo.
- R o Enter: repetir el párrafo actual.
- Escape, H, F1 o Retroceso: cerrar el manual y volver a donde estabas.

Dentro del manual también funcionan las teclas de velocidad y de volumen.

El mismo manual está en la carpeta docs del archivo ZIP descargado, en español y en inglés.

## Imágenes en otros discos

Speech-Enabled Boot puede arrancar imágenes guardadas en los discos internos del equipo o en otras memorias y discos USB, no solo en la memoria Ventoy. En la lista se nombran con "en otro disco" al final, por ejemplo "4 de 6, Ubuntu 24.04, en otro disco".

- Lee discos con NTFS, exFAT, FAT, ext4 y XFS.
- Los abre solo para lectura: no cambia nada en ellos.
- Busca hasta cuatro carpetas de profundidad, por ejemplo Usuarios, Ana, Descargas, y salta las carpetas del sistema, como Windows, Archivos de programa o AppData.
- Una partición con un archivo .ventoyignore en su carpeta principal no se revisa.
- Solo funciona en modo UEFI. En BIOS tradicional, Ventoy no puede arrancar imágenes de otro disco, así que solo se ofrece la memoria.
- No se leen discos cifrados con BitLocker, ni la partición de Windows si quedó en hibernación.

## Arrancar el sistema del disco interno

La última entrada de la lista es "Arrancar desde el disco interno". Arranca el sistema instalado en el equipo (Windows o Linux) sin quitar la memoria. Sirve, por ejemplo, cuando un instalador reinicia y hay que seguir con el sistema recién instalado.

Si no hay nada que arrancar en el disco interno, vuelve Speech-Enabled Boot.

## Lector de pantalla del sistema elegido

Speech-Enabled Boot arranca la imagen tal como es. Su lector de pantalla se activa como lo indique ese sistema. Algunos atajos comunes:

- Instalación y escritorio de Windows: Control, Windows y Enter activa el Narrador.
- Ubuntu, Fedora y otros escritorios GNOME: Súper, Alt y S activa Orca.
- Instalador de Debian: en su menú de arranque, la tecla S y luego Enter elige la instalación con síntesis de voz.

## Si no hay sonido

El programa nunca queda en silencio a propósito. Si no encuentra una tarjeta de sonido, usa pitidos del altavoz interno del equipo. Muchos portátiles no tienen ese altavoz.

- Prueba con otros auriculares o parlantes, o con unos auriculares USB.
- Si hay un monitor o televisor conectado por HDMI o DisplayPort, la voz sale también por él.
- Sube el volumen con Retroceder página.

Si un equipo queda en silencio, el programa deja un informe en la memoria, en el archivo speech-enabled-boot/diag.log. Puedes enviarlo al proyecto para pedir ayuda; la guía de prueba de hardware, en la carpeta docs, explica cómo.

## Señales de pitidos

Sin tarjeta de sonido, los pitidos indican lo que pasa:

- Al moverte por la lista: un tono, más grave cerca del principio y más agudo cerca del final.
- Principio o fin de la lista: dos tonos graves.
- Pregunta de confirmación: dos tonos que suben.
- Elección aceptada: tres tonos que suben.
- Error: un tono grave y largo.

## Configuración

Las preferencias se guardan en el archivo speech-enabled-boot.json, en la carpeta principal de la memoria. Los cambios que haces con el teclado (idioma, velocidad, volumen, imágenes no arrancables, último disco y última imagen) se guardan solos. Para cambiar otras opciones, abre el archivo con un editor de texto.

- language: idioma: es o en.
- voice: voz de espeak-ng. Vacío usa la voz del idioma.
- rate: velocidad de la voz, de 80 a 400 palabras por minuto. Valor inicial: 160.
- volume: volumen, de 10 a 100. Valor inicial: 80.
- idle_repeat_seconds: segundos sin teclas antes de repetir las instrucciones. 0 desactiva la repetición.
- local_disk_entry: true muestra la entrada "Arrancar desde el disco interno"; false la quita.
- remember_last: true empieza la lista en la última imagen elegida.
- other_drives: true busca imágenes también en otros discos; false solo en la memoria, sin preguntar.
- hdmi_audio: true habla también por HDMI o DisplayPort.
- show_unbootable: true muestra también las imágenes que no parecen arrancables. Valor inicial: false, se ocultan. F2 lo cambia.
- aliases: un nombre propio para cada imagen. Por ejemplo, "/iso/Win11_24H2_Spanish_x64.iso": "Windows 11 para reinstalar".

El programa también usa los nombres de menu_alias del archivo ventoy.json de Ventoy. Si una imagen tiene nombre en los dos archivos, se usa el de speech-enabled-boot.json.

## Cómo se leen los nombres

Sin un nombre propio, el nombre del archivo se convierte en texto fácil de escuchar. Por ejemplo, ubuntu-24.04.1-desktop-amd64.iso se lee "Ubuntu 24.04.1 escritorio, 64 bits", y Win11_23H2_Spanish_x64v2.iso se lee "Windows 11 23H2 español, 64 bits".

Si un nombre se oye mal, ponle un nombre propio en aliases.

## Solución de problemas

- El equipo arranca Windows u otro sistema en lugar de la memoria: elige la memoria en el menú de arranque del equipo. En BIOS tradicional, el equipo debe tener la memoria primera en el orden de arranque.
- Una imagen tiene un aviso después del nombre, como "archivo incompleto": mira la sección "Elegir y arrancar una imagen".
- Elegiste una imagen y vuelve Speech-Enabled Boot con el aviso "no se pudo arrancar la imagen elegida": la imagen puede estar dañada. Cópiala de nuevo a la memoria. Si el aviso habla de que el arranque no puede escribir en la memoria, formatea la memoria con exFAT, el formato normal de Ventoy, usando Ventoy.
- La voz dice "No encuentro la memoria Ventoy": la memoria se desconectó o el equipo no la reconoce. Vuelve a conectarla en otro puerto, de preferencia directo al equipo.
- No aparece un disco en la pregunta: el disco no tiene un sistema de archivos que Ventoy pueda leer, está cifrado, o el equipo arrancó en BIOS tradicional.
- La lista no tiene una imagen que copiaste: si al empezar la voz dijo que hay imágenes ocultas, pulsa F2 para verlas y escuchar el aviso. Si no, revisa que la extensión sea .iso, .img, .vhd, .vhdx, .wim, .vtoy o .efi, y que no esté en una carpeta del sistema.
- Para usar el menú normal de Ventoy, pulsa Escape en la lista.

## Desinstalar

Desde Windows: abre speech-enabled-boot.exe y elige la opción 3.

Desde Linux, en la carpeta del ZIP:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

La configuración de Ventoy queda como estaba antes de instalar. Tus imágenes y el archivo speech-enabled-boot.json no se borran.

## Privacidad

Speech-Enabled Boot no usa Internet ni envía datos. Solo escribe en la memoria Ventoy: tus preferencias, el pedido de arranque y el informe de sonido diag.log, que contiene datos técnicos del equipo y no se envía a ningún lado. Los otros discos se abren solo para lectura.

## Glosario

- Ventoy: programa libre que permite arrancar muchas imágenes desde una sola memoria USB.
- Imagen: archivo con un sistema completo, por ejemplo un instalador de Windows o de Linux. La más común es la ISO.
- UEFI y BIOS: los dos tipos de arranque de los equipos. Los equipos recientes usan UEFI; los antiguos, BIOS.
- Menú de arranque: menú del equipo para elegir desde qué disco arrancar. Se abre con una tecla al encender, como F12.
- Secure Boot: protección de UEFI que solo deja arrancar programas firmados. Speech-Enabled Boot funciona con ella.
- espeak-ng: el sintetizador de voz que usa el programa.

## Ayuda y contacto

Para informar un problema o proponer una mejora, abre un "issue" en la página del proyecto en GitHub: github.com/agustinm411/speech-enabled-boot. Si el problema es de sonido, adjunta el archivo diag.log.

Speech-Enabled Boot es software libre, con licencia GPL versión 3.
