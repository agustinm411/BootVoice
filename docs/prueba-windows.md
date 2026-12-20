# Prueba del instalador en Windows

Esta guía sirve para probar `speech-enabled-boot.exe` en Windows 10 u 11 con NVDA o el
Narrador. Está pensada para que una persona ciega la pueda seguir sola.

**Atención:** la parte 3 borra todos los datos de la memoria USB. Usa una
memoria de prueba.

## Qué necesitas

- Windows 10 u 11.
- NVDA **instalado** (el NVDA portátil no lee el aviso de permisos de
  Windows) o el Narrador: Control, Windows y Enter lo activa.
- Una memoria USB de prueba, de 8 GB o más.
- El ZIP de Speech-Enabled Boot para Windows: `speech-enabled-boot-VERSIÓN-windows-x86_64.zip`.
- El ZIP de Ventoy para Windows: `ventoy-VERSIÓN-windows.zip`, de
  github.com/ventoy/Ventoy/releases.

## Parte 1. Preparar la carpeta

1. En el Explorador, selecciona el ZIP de Speech-Enabled Boot y pulsa Alt y Enter
   (Propiedades). Si hay una casilla "Desbloquear", ve con Tab hasta ella,
   márcala con Espacio y pulsa Enter. Así Windows no avisa al abrir el
   programa.
2. Con el ZIP seleccionado, pulsa la tecla de menú (o Mayúsculas y F10) y
   elige "Extraer todo". Pulsa Enter dos veces. Queda una carpeta
   `speech-enabled-boot-VERSIÓN-windows-x86_64` con otra carpeta `speech-enabled-boot-VERSIÓN`.
3. Haz lo mismo con el ZIP de Ventoy, y en "Extraer todo" escribe como
   destino la carpeta `speech-enabled-boot-VERSIÓN` del paso anterior. Ventoy2Disk.exe
   puede quedar dentro de una o dos subcarpetas: el programa lo busca.

## Parte 2. Abrir el programa

1. Entra en la carpeta `speech-enabled-boot-VERSIÓN`, busca
   `speech-enabled-boot.exe` (pulsa S hasta llegar) y pulsa Enter.
2. Si aparece "Windows protegió su PC": pulsa Tab hasta "Más información",
   Enter, luego Tab hasta "Ejecutar de todas formas" y Enter.
3. Se abre una ventana de consola. El lector debe leer:
   "Speech-Enabled Boot VERSIÓN. Instalador para Windows." y las opciones, del 1 al 4
   y el 0. Si no lo lee solo, con NVDA pulsa NVDA y B; con el Narrador,
   Narrador y H, o las flechas de revisión.

Anota: ¿el lector leyó el menú solo? ¿Se entienden todas las líneas?

## Parte 3. Preparar la memoria con Ventoy (borra la memoria)

1. Conecta la memoria de prueba.
2. Escribe 2 y Enter.
3. Debes oír "Se usará Ventoy VERSIÓN de la carpeta..." y la lista de memorias
   USB, una por línea: "Disco N: modelo, tamaño, USB, sin Ventoy". El disco
   de Windows no debe aparecer.
4. Escribe el número de disco de la memoria y Enter.
5. Debes oír "Atención: se borrarán todos los datos del disco N...". Escribe
   BORRAR en mayúsculas y Enter.
6. Aparece el aviso de permisos de Windows ("¿Quieres permitir que esta
   aplicación haga cambios en el dispositivo?", Ventoy2Disk). El foco empieza
   en No: pulsa Tab o Mayúsculas y Tab hasta oír "Sí", y Enter.
7. Debes oír "Avance: 25 por ciento" y luego 50 y 75, después "Ventoy quedó
   instalado en el disco N", "Esperando a que Windows muestre la memoria" y
   "Listo. Speech-Enabled Boot quedó instalado en E:" (con la letra de la memoria).
8. Pulsa Enter para cerrar.

Anota: ¿cuánto tardó? ¿Oíste cada mensaje? ¿Apareció otra ventana además del
aviso de permisos?

Prueba también, con la misma memoria: abrir otra vez el programa, opción 2,
elegir el disco, y oír "Este disco ya tiene Ventoy VERSIÓN" con las opciones
actualizar o instalar de nuevo. Elige 0 para cancelar.

## Parte 4. Estado, instalar y quitar

1. Abre el programa, escribe 4 y Enter. Debes oír la memoria con
   "Ventoy VERSIÓN en E:, con Speech-Enabled Boot".
2. Abre el programa, escribe 3 y Enter, y luego s y Enter. Debes oír
   "Listo. Speech-Enabled Boot se quitó de E:".
3. Abre el programa, escribe 1 y Enter, y luego s y Enter. Debes oír
   "Listo. Speech-Enabled Boot quedó instalado en E:".
4. Repite el paso 3: debe funcionar igual (instalar dos veces no hace daño).

## Parte 5. Arrancar desde la memoria

Sigue `docs/prueba-hardware.md` con esta memoria.

## Si algo falla

- Lo que dijo la consola: en la ventana, NVDA y B lo lee todo. Para guardarlo,
  abre "Símbolo del sistema" en la carpeta (escribe `cmd` en la barra de
  direcciones del Explorador y Enter) y ejecuta
  `speech-enabled-boot.exe status > estado.txt`.
- Si falló Ventoy2Disk: el archivo `log.txt` está en la carpeta de Ventoy.
- Envía esos archivos y lo que anotaste, con la versión de Windows (Windows y
  Pausa, o `winver`).
