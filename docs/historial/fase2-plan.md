# Fase 2 — Plan

Alcance acordado: accesibilidad en la ISO destino, sonido en portátiles
modernos, y robustez/pendientes. Queda fuera: Piper y ARM64.

Orden de trabajo y puntos de control:

1. 2A-1 Investigación de accesibilidad en ISO destino → **informe y pausa** para elegir enfoque.
2. 2A-2 Implementación de la opción elegida.
3. 2B Sonido en portátiles modernos.
4. 2C Robustez y pendientes.
5. Resumen final de la fase y pausa.

## 2A. Accesibilidad en la ISO destino

Objetivo: que el sistema elegido arranque hablando, sin ayuda de una persona vidente.

### 2A-1. Investigación (con prototipo en QEMU)

- Mecanismos de Ventoy (código fuente, como en la fase 0):
  - Plugin `conf_replace`: reemplazar el `grub.cfg`/`isolinux.cfg` de la ISO
    por uno de la memoria.
  - Si es posible añadir parámetros del kernel desde `ventoy_grub.cfg`
    antes de `iso_common_menuentry`.
  - Elegir automáticamente la entrada "accesible" del menú propio de la ISO.
- Matriz por distribución (qué parámetro o entrada activa la voz):
  - Debian (instalador y live): `speakup.synth=soft`, entrada "Speech synthesis".
  - Ubuntu escritorio 24.04: lector Orca en la sesión live.
  - Fedora Workstation live: Orca.
  - Arch Linux: entrada con `accessibility=on` (espeakup).
  - Linux Mint y otras según lo que se encuentre.
  - Windows: Narrador (solo documentar; probablemente fuera de alcance).
- Prueba: arrancar cada ISO real en QEMU con el mecanismo elegido y
  comprobar voz en el WAV grabado.

Entregable: informe con la matriz, el mecanismo elegido, pros, contras y riesgos.

### 2A-2. Implementación (tras la confirmación)

- Base de datos de reglas por distribución, en archivos JSON ampliables por la comunidad.
- Bootvoice anuncia si la ISO elegida tiene modo accesible conocido
  ("Ubuntu 24.04 escritorio, 64 bits. Con lector de pantalla").
- Opción en `bootvoice.json`: `"target_accessibility": true` (por defecto activada).
- El mecanismo one-shot sigue igual; el pedido podrá incluir el modo accesible.
- Pruebas: unitarias (reglas) y E2E en QEMU con al menos Debian netinst,
  Ubuntu escritorio y Arch.

## 2B. Sonido en portátiles modernos (Intel SOF)

- Añadir módulos `sound/soc` (SOF, SoundWire, códecs) y firmware
  `intel/sof*` y topologías, más perfiles ALSA UCM.
- Activar el perfil UCM al iniciar (`alsaucm`) cuando la tarjeta lo necesite.
- Mantener la imagen por debajo de 100 MB (hoy 37 MB; se estiman +15–25 MB).
- QEMU no emula SOF: la verificación final requiere hardware real.
  Entregable adicional: `docs/prueba-hardware.md`, una guía de prueba que
  una persona ciega pueda seguir, con un registro de diagnóstico que se
  guarda en la memoria (`/bootvoice/diag.log`).

## 2C. Robustez y pendientes

- Entrada hablada "Arrancar desde el disco del equipo" (al final de la lista).
  Útil tras los reinicios de los instaladores (Windows). Usa el arranque
  local de Ventoy (F4) como pedido one-shot.
- Sistemas de archivos: probar el ciclo one-shot y la E2E con la partición
  de datos en NTFS, FAT32 y ext4. El instalador avisa si `save_env` no funciona.
- Secure Boot: probar Ventoy con Secure Boot en OVMF. Documentar el paso de
  registro de la clave (MokManager), que hoy es visual. Buscar una forma accesible.
- Letras H, L y R: propuesta — siguen siendo órdenes; con Mayúsculas
  (Shift+H, Shift+L, Shift+R) saltan a imágenes con esas letras.
- Registro de diagnóstico en la memoria (`/bootvoice/diag.log`), útil también para 2B.

## Criterios de aceptación de la fase

- Todas las pruebas unitarias y E2E existentes siguen pasando.
- E2E nuevas: modo accesible en al menos 3 distribuciones, arranque local,
  y ciclo one-shot en exFAT, NTFS, FAT32 y ext4.
- `bootvoice.iso` < 100 MB y build reproducible.
- README (es, en) actualizado.

## Riesgos

- Descargar ISOs reales para las pruebas (1–6 GB cada una) puede requerir
  permitir hosts de descarga en la red de este entorno.
- Las reglas por distribución cambian entre versiones: se probarán versiones
  concretas y se documentarán.
- Sin hardware SOF disponible aquí, 2B queda "probado en compilación" hasta
  la prueba real.
