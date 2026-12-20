# Fase 0 — Informe: mecanismo one-shot sobre Ventoy

Estado: probado en QEMU con Ventoy 1.1.19 (BIOS y UEFI/OVMF, partición exFAT).

## 1. Qué hace Ventoy (verificado en el código fuente)

Fuente: `INSTALL/grub/grub.cfg` y `GRUB2/MOD_SRC/grub-2.04/grub-core/ventoy/*.c`
del repositorio `ventoy/Ventoy`.

- `VTOY_DEFAULT_IMAGE` (plugin `control`):
  - Si empieza con `/`, marca esa imagen como entrada por defecto del menú
    (`ventoy_set_default_menu`). Con `VTOY_MENU_TIMEOUT` arranca sola.
  - Si tiene la forma `F2>…` a `F9>…`, al arrancar ejecuta esa tecla de función.
    `F6>` abre `ventoy_grub.cfg` (función `ventoy_ext_menu`) **antes** de mostrar el menú.
  - `VTOY_EXIT`: sale de GRUB.
- `VTOY_MENU_TIMEOUT`: pone `timeout` del menú principal (y del de `F6>`).
- `menu_alias`: lista de `{ "image": "/ruta.iso", "alias": "Texto" }`
  (también acepta `"dir"`). Solo cambia el texto mostrado.
- `ventoy_grub.cfg`: debe estar en `/ventoy/` de la partición de datos.
  Es un script GRUB normal: puede usar las funciones internas de Ventoy.
- Comandos internos útiles:
  - `vt_ext_select_img_path /ruta.iso`: selecciona una imagen de la lista de Ventoy
    (pone la variable `chosen`). Falla si la imagen no existe.
  - `iso_common_menuentry`, `wim_…`, `efi_…`, `img_…`, `vhd_…`, `vtoy_…`:
    las mismas funciones que ejecuta el menú normal al elegir una imagen.
  - `VTOY_SECONDARY_BOOT_MENU=0` evita el menú secundario ("modo normal / grub2").
- El módulo `loadenv` (`load_env`/`save_env`) no viene integrado, pero
  Ventoy lo instala en `VTOYEFI:/grub/{i386-pc,x86_64-efi}/loadenv.mod`
  y se carga con `insmod loadenv`.

## 2. Opciones evaluadas

| Opción | Pros | Contras / riesgos |
|---|---|---|
| A. Bootvoice reescribe `VTOY_DEFAULT_IMAGE` en `ventoy.json` y la ISO elegida la restaura | Solo usa funciones documentadas | **No es one-shot**: la ISO destino no sabe restaurar nada. El USB quedaría arrancando siempre la ISO elegida. Descartada. |
| B. `grubenv` + `load_env/save_env` en `ventoy_grub.cfg`, lanzado con `VTOY_DEFAULT_IMAGE: "F6>"` | Verdadero one-shot (igual que `grub-reboot`). GRUB borra el pedido **antes** de arrancar. `ventoy.json` no se toca en cada uso. Funciona en BIOS y UEFI. | Usa comandos internos no documentados de Ventoy (pueden cambiar entre versiones). `save_env` necesita escribir en el disco desde GRUB. |
| C. Archivo marcador sin `save_env` (p. ej. existencia de un archivo) | Simple | GRUB no puede borrar archivos: no es one-shot. Descartada. |
| D. Variables EFI (`BootNext`) | Nativo en UEFI | No existe en BIOS; no elige una ISO dentro de Ventoy. Descartada. |

## 3. Opción elegida: B

Flujo:

1. Instalación: `ventoy.json` → `control: [{ "VTOY_DEFAULT_IMAGE": "F6>bootvoice" }]`.
   (Actualizado en la fase 1: el texto tras `F6>` llega al script como `$default`;
   así distingue el arranque automático de una pulsación manual de F6.)
   Se copian `/ventoy/ventoy_grub.cfg`, `/bootvoice/bootvoice.iso` y
   `/bootvoice/grubenv` (1024 bytes, formato estándar de GRUB).
2. Cada arranque, GRUB ejecuta `ventoy_grub.cfg` (ver `ventoy/ventoy_grub.cfg`):
   - Lee `bv_next` del `grubenv`.
   - Si hay pedido: lo borra con `save_env`, **vuelve a leer para verificar**,
     y solo entonces arranca esa imagen.
   - Si no hay pedido: arranca `/bootvoice/bootvoice.iso`.
   - `bv_next=VENTOY_MENU`: muestra el menú normal de Ventoy (tecla Escape).
   - Si algo falla (imagen inexistente, borrado no verificado, Bootvoice ausente):
     cae a Bootvoice o, en último caso, al menú normal de Ventoy.
3. Bootvoice (Linux) solo escribe `bv_next=/ruta/elegida.iso` en el `grubenv`
   (manteniendo 1024 bytes exactos, con `fsync`) y reinicia.

## 4. Resultados de las pruebas

Script: `tests/fase0/oneshot_qemu.sh` (Ventoy real instalado en un disco
virtual, USB emulado, ISOs de prueba que imprimen un marcador por puerto serie).

| Caso | BIOS | UEFI |
|---|---|---|
| Sin pedido → Bootvoice | OK | OK |
| `bv_next=/iso/alpha.iso` → arranca alpha, `grubenv` queda vacío | OK | OK |
| Arranque siguiente → vuelve a Bootvoice | OK | OK |
| `bv_next=/iso/noexiste.iso` → Bootvoice, `grubenv` vacío | OK | OK |
| `bv_next=VENTOY_MENU` → menú normal de Ventoy (verificado por captura) | OK | OK |

`save_env` escribe correctamente sobre exFAT (sistema por defecto de Ventoy).

## 5. Riesgos y mitigaciones

1. **Comandos internos de Ventoy** (`vt_ext_select_img_path`, `*_common_menuentry`).
   Mitigación: probar cada versión de Ventoy en CI; si un comando no existe,
   el script cae al menú normal de Ventoy (nunca bloquea).
2. **`save_env` en NTFS/ext4**: no probado. En NTFS un archivo de 1 KB puede quedar
   "residente" en la MFT y GRUB no puede escribirlo. Mitigación: la verificación
   tras `save_env` impide el bucle; el instalador debe probar el ciclo y avisar.
   Pendiente probar NTFS/FAT32/ext4.
3. **Si `bootvoice.iso` no arranca en un equipo** (p. ej. kernel incompatible):
   el usuario quedaría sin voz. Mitigación propuesta: pitido de GRUB (`play`)
   antes de arrancar Bootvoice, y tecla para saltar al menú de Ventoy.
   Ventoy incluye `play.mod` y `keystatus.mod` (BIOS y UEFI); falta comprobar
   que suenen/funcionen en hardware real (fase 1).
4. **Instaladores que reinician varias veces** (Windows, algunas distros):
   el segundo arranque vuelve a Bootvoice, no al disco. Mitigación: opción
   hablada "Arrancar disco local" (equivale a F4 de Ventoy).
5. **Pérdida del `ventoy.json` del usuario**: el instalador debe fusionar la
   entrada `control`, escribir de forma atómica y guardar copia de respaldo.
6. `bootvoice.iso` aparece en el menú normal de Ventoy. Aceptable; se le
   pondrá un `menu_alias` ("Bootvoice — selector hablado").

## 6. Propuesta de lenguaje del selector: Go

- Binario estático único: no necesita intérprete dentro del initramfs.
  Python añadiría ~30–40 MB y más arranque.
- Arranque rápido (el usuario no debe esperar en silencio).
- Buen soporte para pruebas unitarias, JSON y compilación cruzada (ARM64 futuro).
- Audio: se llama a `espeak-ng` y `aplay`/ALSA como procesos externos.

## 7. Siguiente fase propuesta (Fase 1)

Imagen mínima (kernel + initramfs con Alpine/busybox, ALSA, espeak-ng),
selector en Go, escritura de `grubenv`, instalador y pruebas unitarias.
