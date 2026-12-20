# Prueba en un equipo real

Esta guía sirve para probar Speech-Enabled Boot en un computador concreto, sobre todo
notebooks de 2019 en adelante. Está pensada para que una persona ciega la
pueda seguir sola. No hace falta ver la pantalla.

La prueba no cambia nada en el disco del computador. Solo se escribe en la
memoria USB.

## Qué necesitas

- La memoria USB con Ventoy y Speech-Enabled Boot instalados.
- El computador que quieres probar, apagado.
- Otro computador para leer el resultado al final.
- Saber qué tecla abre el menú de arranque de ese computador. Las más comunes:
  - Dell, Lenovo ThinkPad, Toshiba: F12.
  - HP: Escape y luego F9, o directamente F9.
  - Lenovo IdeaPad: F12, o el botón pequeño "Novo" al costado.
  - Asus: Escape o F8.
  - Acer: F12 (a veces hay que activarlo en la configuración).
  - MSI: F11.
  - Apple con procesador Intel: mantener Opción (Alt) al encender.

## Pasos

1. Conecta la memoria USB con el computador apagado.
2. Enciéndelo y pulsa varias veces la tecla del menú de arranque, una por
   segundo, hasta que pasen unos 10 segundos.
3. En el menú de arranque, la memoria USB suele ser la primera o la segunda
   opción. Pulsa Flecha abajo las veces necesarias y luego Enter. Si no sabes
   en qué posición está, prueba primero con la primera opción (Enter sin
   moverse).
4. Espera hasta 1 minuto.

### Si oyes la voz o tonos de los parlantes

Speech-Enabled Boot funciona en ese computador. Para completar la prueba:

1. Pulsa Flecha abajo y Flecha arriba: debes oír los nombres de las imágenes.
2. Pulsa Re Pág (Page Up) para subir el volumen y Av Pág (Page Down) para bajarlo.
3. Pulsa Escape: el computador se reinicia y muestra el menú de Ventoy.
   Mantén apretado el botón de encendido unos 5 segundos para apagarlo.

Si la voz sale por los audífonos pero no por los parlantes, o al revés,
anótalo: es un dato útil.

### Si oyes solo pitidos del altavoz interno

Hay sonido de respaldo, pero Speech-Enabled Boot no encontró la tarjeta de sonido o no
la pudo usar. Espera 2 minutos más (a veces la tarjeta tarda) y luego sigue con
"Si no oyes nada".

### Si no oyes nada

Muchos notebooks modernos no tienen altavoz interno para pitidos, así que el
silencio también es un resultado.

1. Espera 2 minutos desde que elegiste la memoria USB. En ese tiempo Speech-Enabled Boot
   escribe el registro de diagnóstico en la memoria.
2. Mantén apretado el botón de encendido unos 5 segundos hasta que el
   computador se apague.

Puede que Speech-Enabled Boot no haya llegado a arrancar (por ejemplo, si el computador
arrancó desde su disco). En ese caso el registro no se escribe y la fecha del
archivo será la de una prueba anterior.

## Enviar el resultado

1. Conecta la memoria USB a otro computador.
2. Abre la carpeta `speech-enabled-boot` de la memoria y copia el archivo `diag.log`.
3. Envíalo junto con:
   - Marca y modelo del computador probado.
   - Qué oíste: voz, solo pitidos, o nada.
   - Si probaste audífonos, qué pasó con ellos.

`diag.log` es un archivo de texto. Contiene el modelo del computador, los
dispositivos de sonido que encontró el sistema, la salida que eligió
Speech-Enabled Boot, el perfil de sonido (UCM) que aplicó y los mensajes del núcleo
sobre sonido y firmware. No contiene nombres de usuario, contraseñas ni la
lista de imágenes de la memoria.

## Qué se espera

| Tipo de sonido | Equipos | Resultado esperado |
|---|---|---|
| Intel HDA clásico | casi todos los de escritorio y notebooks hasta 2018 | voz |
| USB (audífonos o tarjeta USB) | todos | voz |
| Intel SOF con HDA (`sof-hda-dsp`) | muchos notebooks Intel desde 2019 | voz |
| Intel SOF con SoundWire (`sof-soundwire`) | notebooks Intel desde 2021, gama media y alta | voz, a probar |
| Amplificadores Cirrus (CS35L41) o TI (TAS2781) | algunos Lenovo, Asus, HP, Dell | voz, a probar |
| AMD con DSP (ACP/SOF) | algunos notebooks AMD recientes | probablemente silencio (falta firmware) |
| Chromebooks y Apple Silicon | — | no compatibles |
