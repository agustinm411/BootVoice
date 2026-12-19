# Fase 3B-1: instalar desde Windows con lector de pantalla — informe

Fuentes: código de Ventoy2Disk (Ventoy, commit a54d7d2, diciembre 2026),
incidencias de Ventoy en GitHub, guía de NVDA. No hubo prueba con NVDA o el
Narrador reales: lo que sigue sobre la interfaz es análisis del código.

## 1. Ventoy2Disk.exe (ventana) con NVDA o el Narrador

Usa controles estándar de Windows (Win32), que los lectores suelen leer bien:

- Lista desplegable de memorias, botones "Instalar" y "Actualizar", menú
  "Opción" (Alt) con Secure Boot, MBR/GPT, mostrar todos los discos e idioma.
- Avisos con `MessageBox` estándar (los lee bien). Antes de instalar hay dos
  avisos "se borrarán los datos" con **No** como botón por defecto; si la
  memoria ya tiene Ventoy, además un cuadro donde hay que escribir `YES`.
- Idioma: el de Windows si existe. Hay "Spanish (Latinoamérica)" y
  "Spanish (España)"; los avisos se traducen ("El dispositivo será
  formateado y todos los datos se perderán. ¿Continuar?").

Problemas probables:

- El botón de actualizar la lista de discos no tiene texto (solo icono).
- La versión instalada, la del programa, MBR/GPT y el sistema de archivos son
  textos sueltos fuera del orden de Tab: se leen con NVDA+B o con la
  navegación por objetos, no con Tab.
- Secure Boot activado solo se ve como un icono de candado (en el menú sí es
  una opción marcada, que se lee).
- El progreso es una barra (NVDA pita); el final se avisa con un cuadro, bien.
- La lista de memorias se llama "Device" solo por el marco que la rodea.

Conclusión: probablemente usable con una guía de teclas, pero no verificado.
Requiere permisos de administrador (aviso UAC): NVDA instalado y el Narrador
leen el UAC; **NVDA portátil no**.

## 2. Ventoy2Disk en línea de comandos (VTOYCLI)

Existe desde Ventoy 1.0.86 y está en el código actual:

```
Ventoy2Disk.exe VTOYCLI /I /PhyDrive:2 [/GPT] [/NoSB] [/NonDest] [/FS:NTFS|FAT32|UDF] [/R:MB] [/NoUSBCheck]
Ventoy2Disk.exe VTOYCLI /U /Drive:E:
```

- `/I` instala (borra todo, **sin pedir confirmación**), `/U` actualiza,
  `/NonDest` instala sin borrar los datos.
- Es un programa de ventana: no escribe en la consola y no espera. El resultado
  queda en archivos junto al exe: `cli_percent.txt` (avance), `cli_done.txt`
  (`0` bien, `1` error) y `log.txt`.
- Por defecto rechaza discos que no sean USB (`/NoUSBCheck` lo quita).
- Un programa nuestro puede lanzarlo, esperar `cli_done.txt` y decir el
  resultado en texto. Así el lector de pantalla no depende de la ventana.
- Incidencias abiertas: #2229 (pide confirmación en la línea de comandos)
  y #2272 (voz en el menú de Ventoy para ciegos: lo que hace Bootvoice).

## 3. Encontrar la memoria Ventoy en Windows

Ventoy deja la partición 1 de datos con letra (etiqueta "Ventoy", cambiable)
y la 2, `VTOYEFI` de 32 MB, sin letra. Plan sin permisos de administrador:

1. Recorrer los volúmenes (`FindFirstVolume`), incluso los sin letra.
2. Buscar uno con etiqueta `VTOYEFI` y anotar su número de disco
   (`IOCTL_STORAGE_GET_DEVICE_NUMBER`).
3. En el mismo disco, la partición 1 con letra es la de datos; comprobar
   que tiene `\ventoy` o la etiqueta Ventoy.
4. Mostrar: letra, etiqueta, tamaño, modelo y si es USB.

Si hay una sola memoria Ventoy, se propone esa; si hay varias, se elige por
número. Nunca se toca un disco sin `VTOYEFI`. Para instalar Bootvoice basta
copiar archivos y editar `ventoy.json` (como en Linux): **no hace falta
administrador**. Instalar Ventoy sí lo necesita.

Riesgo: hay que comprobar en Windows real que los volúmenes sin letra se
leen sin administrador.

## 4. Formato de entrega

- **Programa de consola** (`bootvoice.exe` con `instalar.cmd` de doble clic):
  NVDA y el Narrador leen el texto nuevo de la consola solos; preguntas con
  número y Enter; sin tablas ni dibujos. Fácil de probar y traducir.
- Ventana simple: más trabajo para que los lectores la lean bien (etiquetas,
  foco, avisos de estado). Sin ventaja clara.

Recomendado: consola.

Otros riesgos en Windows:

- SmartScreen con exe sin firma ("Windows protegió su PC": "Más
  información" y luego "Ejecutar de todas formas"). Hay que describir las
  teclas en la guía. Firmar el código cuesta dinero.
- Antivirus que marcan programas de Go por error.
- Archivos de un ZIP descargado traen la marca de Internet: avisos extra.

## 5. Opciones para 3B-2

- **A. Solo Bootvoice.** `bootvoice.exe install | uninstall | status` en una
  memoria que ya tiene Ventoy. Ventoy se instala con Ventoy2Disk y una guía
  de teclas para NVDA y el Narrador. Sin administrador. Lo más seguro.
- **B. A + preparar la memoria con Ventoy.** Además, `bootvoice.exe ventoy`
  lista las memorias USB, pide escribir el número de disco y "BORRAR" para
  confirmar, lanza `Ventoy2Disk VTOYCLI /I`, espera y dice el resultado; luego
  instala Bootvoice. Necesita administrador (UAC) y Ventoy2Disk:
  - B1: incluido en el ZIP de Windows (el ZIP oficial de Ventoy 1.1.19 pesa 16,6 MB; GPLv3 lo permite,
    con su código fuente enlazado).
  - B2: el usuario descarga el ZIP oficial de Ventoy y el programa lo busca
    en la misma carpeta.

Recomendado: **B con B2** (B1 es más cómodo pero ata cada versión de
Bootvoice a una de Ventoy). Si se prefiere menos riesgo, A.

Pruebas posibles aquí: unitarias en la CI (rutas, `ventoy.json`, elección de
disco con discos simulados) y Wine para la copia de archivos. La detección de
discos y VTOYCLI solo se prueban en Windows real, con una guía paso a paso.
