# Prueba en un equipo real

Esta guía sirve para probar Speech-Enabled Boot en una computadora concreta, sobre todo
portátiles de 2019 en adelante. Está pensada para que una persona ciega la
pueda seguir sola. No hace falta ver la pantalla.

La prueba no cambia nada en el disco de la computadora. Solo se escribe en la
memoria USB.

## Qué necesita

- La memoria USB con Ventoy y Speech-Enabled Boot instalados.
- La computadora que quiere probar, apagada.
- Otra computadora para leer el resultado al final.
- Saber qué tecla abre el menú de arranque de esa computadora. Las más comunes:
  - Dell, Lenovo ThinkPad, Toshiba: F12.
  - HP: Escape y luego F9, o directamente F9.
  - Lenovo IdeaPad: F12, o el botón pequeño "Novo" al costado.
  - Asus: Escape o F8.
  - Acer: F12 (a veces hay que activarlo en la configuración).
  - MSI: F11.
  - Apple con procesador Intel: mantener Opción (Alt) al encender.

## Pasos

1. Conecte la memoria USB con la computadora apagada.
2. Encienda y pulse varias veces la tecla del menú de arranque, una por
   segundo, hasta que pasen unos 10 segundos.
3. En el menú de arranque, la memoria USB suele ser la primera o la segunda
   opción. Pulse Flecha abajo las veces necesarias y luego Enter. Si no sabe
   en qué posición está, pruebe primero con la primera opción (Enter sin
   moverse).
4. Espere hasta 1 minuto.

### Si oye la voz o tonos de los parlantes

Speech-Enabled Boot funciona en esa computadora. Para completar la prueba:

1. Pulse Flecha abajo y Flecha arriba: debe oír los nombres de las imágenes.
2. Pulse Re Pág (Page Up) para subir el volumen y Av Pág (Page Down) para bajarlo.
3. Pulse Escape: la computadora se reinicia y muestra el menú de Ventoy.
   Mantenga apretado el botón de encendido unos 5 segundos para apagarla.

Si la voz sale por los auriculares pero no por los parlantes, o al revés,
anótelo: es un dato útil.

### Si oye solo pitidos del altavoz interno

Hay sonido de respaldo, pero Speech-Enabled Boot no encontró la tarjeta de sonido o no
la pudo usar. Espere 2 minutos más (a veces la tarjeta tarda) y luego siga con
"Si no oye nada".

### Si no oye nada

Muchos portátiles modernos no tienen altavoz interno para pitidos, así que el
silencio también es un resultado.

1. Espere 2 minutos desde que eligió la memoria USB. En ese tiempo Speech-Enabled Boot
   escribe el registro de diagnóstico en la memoria.
2. Mantenga apretado el botón de encendido unos 5 segundos hasta que la
   computadora se apague.

Puede que Speech-Enabled Boot no haya llegado a arrancar (por ejemplo, si la computadora
arrancó desde su disco). En ese caso el registro no se escribe y la fecha del
archivo será la de una prueba anterior.

## Enviar el resultado

1. Conecte la memoria USB a otra computadora.
2. Abra la carpeta `speech-enabled-boot` de la memoria y copie el archivo `diag.log`.
3. Envíelo junto con:
   - Marca y modelo de la computadora probada.
   - Qué oyó: voz, solo pitidos, o nada.
   - Si probó auriculares, qué pasó con ellos.

`diag.log` es un archivo de texto. Contiene el modelo de la computadora, los
dispositivos de sonido que encontró el sistema, la salida que eligió
Speech-Enabled Boot, el perfil de sonido (UCM) que aplicó y los mensajes del núcleo
sobre sonido y firmware. No contiene nombres de usuario, contraseñas ni la
lista de imágenes de la memoria.

## Qué se espera

| Tipo de sonido | Equipos | Resultado esperado |
|---|---|---|
| Intel HDA clásico | casi todos los de escritorio y portátiles hasta 2018 | voz |
| USB (auriculares o placa USB) | todos | voz |
| Intel SOF con HDA (`sof-hda-dsp`) | muchos portátiles Intel desde 2019 | voz |
| Intel SOF con SoundWire (`sof-soundwire`) | portátiles Intel desde 2021, gama media y alta | voz, a probar |
| Amplificadores Cirrus (CS35L41) o TI (TAS2781) | algunos Lenovo, Asus, HP, Dell | voz, a probar |
| AMD con DSP (ACP/SOF) | algunos portátiles AMD recientes | probablemente silencio (falta firmware) |
| Chromebooks y Apple Silicon | — | no compatibles |
