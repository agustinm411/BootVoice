# Registro de decisiones

Estados: propuesta, aprobada, implementada, probada, verificada, sustituida.
No se borran entradas: una decisión que cambia se marca como sustituida.

Las decisiones de las fases 0 a 5 están en los informes `docs/historial/fase*.md`
(historial; en ellos el producto se llamaba Bootvoice). Aquí se resumen las
que siguen vigentes y se registran las nuevas.

## D-001 Sistema mínimo propio en una ISO que Ventoy arranca

- Fecha: fase 0. Estado: verificada (QEMU y equipo real).
- Problema: el menú de Ventoy es solo visual.
- Decisión: una ISO pequeña (Linux, espeak-ng, ALSA, programa en Go) que
  Ventoy arranca por defecto mediante `ventoy_grub.cfg`; la elección se pasa a
  GRUB con un bloque de entorno (grubenv) y se arranca una sola vez.
- Alternativas descartadas: modificar Ventoy (mantención costosa); voz en
  GRUB (sin síntesis de voz).

## D-002 Imágenes de otras unidades solo en UEFI

- Fecha: 18-12-2026. Estado: verificada (QEMU).
- Problema: en BIOS antiguo Ventoy no llega a arrancar una imagen de otro
  disco.
- Decisión: en BIOS solo se ofrece la memoria Ventoy.

## D-003 Sin reglas de voz para el sistema elegido

- Fecha: 18-12-2026. Estado: verificada.
- Decisión del responsable: cada sistema se usa con el lector de pantalla y
  el atajo que trae. Se quitó la activación automática.

## D-004 Nuevo nombre: Speech-Enabled Boot

- Fecha: 20-12-2026. Estado: probada (pruebas unitarias y QEMU).
- Decisión del responsable: cambiar el nombre en todo, con migración.
- Identificador técnico: `speech-enabled-boot` (carpeta, ISO,
  configuración, programas, módulo Go). En mensajes de registro y variables
  internas de GRUB se conserva el prefijo corto `bv_` de las variables de
  grubenv: no es visible y cambiarlo no aporta.
- Migración: el instalador reconoce la instalación anterior (carpeta
  `/bootvoice`, gancho `F6>bootvoice`, `bootvoice.json`), traslada la
  configuración, los idiomas agregados y el estado de desinstalación, y borra
  la carpeta antigua solo después de activar la nueva.
- Pronunciación: el nombre se dice con la voz inglesa de espeak-ng (SSML)
  dentro de frases en otros idiomas. Comprobado con los fonemas de
  espeak-ng 1.51, la misma versión que lleva la ISO.

## D-005 Preguntar el disco al iniciar

- Fecha: 20-12-2026. Estado: probada (pruebas unitarias y QEMU).
- Decisión del responsable: preguntar solo si hay más de un disco con un
  sistema de archivos que Ventoy pueda leer; marcar el último elegido.
- Se ofrece por disco físico (no por partición), con un nombre hablado:
  tipo (memoria Ventoy, disco interno, memoria o disco USB), modelo y tamaño.
  Incluye "Todos los discos".
- La elección se guarda por número de serie o modelo del disco, porque los
  nombres de dispositivo (`sda`, `nvme0n1`) cambian entre arranques.

## D-006 Manual integrado en la ayuda

- Fecha: 20-12-2026. Estado: probada (pruebas unitarias y QEMU).
- Decisión del responsable: manual en los cuatro idiomas de la interfaz.
- Fuente única: archivos Markdown en `internal/manual/` (se incrustan en el
  programa y se copian al ZIP). H o F1 abren el manual hablado.

## D-007 Español de Chile con tuteo

- Fecha: 20-12-2026. Estado: probada (pruebas unitarias y QEMU).
- Decisión del responsable. La voz sigue siendo `es-419` de espeak-ng, porque
  no hay una voz chilena.
