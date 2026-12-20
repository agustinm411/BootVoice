# Prueba del instalador en Windows

Esta guía sirve para probar `speech-enabled-boot.exe` en Windows 10 u 11 con NVDA o el
Narrador. Está pensada para que una persona ciega la pueda seguir sola.

**Atención:** la parte 3 borra todos los datos de la memoria USB. Use una
memoria de prueba.

## Qué necesita

- Windows 10 u 11.
- NVDA **instalado** (el NVDA portátil no lee el aviso de permisos de
  Windows) o el Narrador: Control, Windows y Enter lo activa.
- Una memoria USB de prueba, de 8 GB o más.
- El ZIP de Speech-Enabled Boot para Windows: `speech-enabled-boot-VERSIÓN-windows-x86_64.zip`.
- El ZIP de Ventoy para Windows: `ventoy-VERSIÓN-windows.zip`, de
  github.com/ventoy/Ventoy/releases.

## Parte 1. Preparar la carpeta

1. En el Explorador, seleccione el ZIP de Speech-Enabled Boot y pulse Alt y Enter
   (Propiedades). Si hay una casilla "Desbloquear", vaya con Tab hasta ella,
   márquela con Espacio y pulse Enter. Así Windows no avisa al abrir el
   programa.
2. Con el ZIP seleccionado, pulse la tecla de menú (o Mayúsculas y F10) y
   elija "Extraer todo". Pulse Enter dos veces. Queda una carpeta
   `speech-enabled-boot-VERSIÓN-windows-x86_64` con otra carpeta `speech-enabled-boot-VERSIÓN`.
3. Haga lo mismo con el ZIP de Ventoy, y en "Extraer todo" escriba como
   destino la carpeta `speech-enabled-boot-VERSIÓN` del paso anterior. Ventoy2Disk.exe
   puede quedar dentro de una o dos subcarpetas: el programa lo busca.

## Parte 2. Abrir el programa

1. Entre en la carpeta `speech-enabled-boot-VERSIÓN`, busque `speech-enabled-boot.exe` (pulse B
   hasta llegar) y pulse Enter.
2. Si aparece "Windows protegió su PC": pulse Tab hasta "Más información",
   Enter, luego Tab hasta "Ejecutar de todas formas" y Enter.
3. Se abre una ventana de consola. El lector debe leer:
   "Speech-Enabled Boot VERSIÓN. Instalador para Windows." y las opciones, del 1 al 4
   y el 0. Si no lo lee solo, con NVDA pulse NVDA y B; con el Narrador,
   Narrador y H, o las flechas de revisión.

Anote: ¿el lector leyó el menú solo? ¿Se entienden todas las líneas?

## Parte 3. Preparar la memoria con Ventoy (borra la memoria)

1. Conecte la memoria de prueba.
2. Escriba 2 y Enter.
3. Debe oír "Se usará Ventoy VERSIÓN de la carpeta..." y la lista de memorias
   USB, una por línea: "Disco N: modelo, tamaño, USB, sin Ventoy". El disco
   de Windows no debe aparecer.
4. Escriba el número de disco de la memoria y Enter.
5. Debe oír "Atención: se borrarán todos los datos del disco N...". Escriba
   BORRAR en mayúsculas y Enter.
6. Aparece el aviso de permisos de Windows ("¿Quieres permitir que esta
   aplicación haga cambios en el dispositivo?", Ventoy2Disk). El foco empieza
   en No: pulse Tab o Mayúsculas y Tab hasta oír "Sí", y Enter.
7. Debe oír "Avance: 25 por ciento" y luego 50 y 75, después "Ventoy quedó
   instalado en el disco N", "Esperando a que Windows muestre la memoria" y
   "Listo. Speech-Enabled Boot quedó instalado en E:" (con la letra de la memoria).
8. Pulse Enter para cerrar.

Anote: ¿cuánto tardó? ¿Oyó cada mensaje? ¿Apareció otra ventana además del
aviso de permisos?

Pruebe también, con la misma memoria: abrir otra vez el programa, opción 2,
elegir el disco, y oír "Este disco ya tiene Ventoy VERSIÓN" con las opciones
actualizar o instalar de nuevo. Elija 0 para cancelar.

## Parte 4. Estado, instalar y quitar

1. Abra el programa, escriba 4 y Enter. Debe oír la memoria con
   "Ventoy VERSIÓN en E:, con Speech-Enabled Boot".
2. Abra el programa, escriba 3 y Enter, y luego s y Enter. Debe oír
   "Listo. Speech-Enabled Boot se quitó de E:".
3. Abra el programa, escriba 1 y Enter, y luego s y Enter. Debe oír
   "Listo. Speech-Enabled Boot quedó instalado en E:".
4. Repita el paso 3: debe funcionar igual (instalar dos veces no hace daño).

## Parte 5. Arrancar desde la memoria

Siga `docs/prueba-hardware.md` con esta memoria.

## Si algo falla

- Lo que dijo la consola: en la ventana, NVDA y B lo lee todo. Para guardarlo,
  abra "Símbolo del sistema" en la carpeta (escriba `cmd` en la barra de
  direcciones del Explorador y Enter) y ejecute
  `speech-enabled-boot.exe status > estado.txt`.
- Si falló Ventoy2Disk: el archivo `log.txt` está en la carpeta de Ventoy.
- Envíe esos archivos y lo que anotó, con la versión de Windows (Windows y
  Pausa, o `winver`).
