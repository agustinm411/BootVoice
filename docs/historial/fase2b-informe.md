# Fase 2B — Sonido en portátiles modernos

## Qué se añadió

- Módulos: `sound/soc` completo (Intel SOF, AVS, SST, AMD ACP, códecs),
  `sound/hda` (incluye SOF con HDA y amplificadores `snd-hda-scodec-*`),
  `drivers/soundwire`, y los buses que usan los amplificadores
  (I²C/SPI de Intel LPSS, `serial-multi-instantiate`, pinctrl de Intel).
- Firmware: `firmware-sof-signed` (firmware y topologías SOF de Intel) y una
  parte de `linux-firmware`: Cirrus (CS35L41/CS35L56), TI (TAS2781 y otros) e
  Intel SST/AVS/catpt. Ya vienen comprimidos con zstd.
- Perfiles ALSA UCM (`alsa-ucm-conf`) y el programa `alsaucm`.
- `internal/audio/ucm.go`: si la tarjeta no es de un tipo clásico (HDA-Intel,
  USB...), se ejecuta `alsaucm`: secuencia `_boot`, verbo `HiFi` (o el primero),
  dispositivo `Speaker` (si no, `Headphones` u otra salida que no sea HDMI ni
  micrófono). Se usa el PCM y el control de volumen que indica el perfil. Si
  el tono de prueba falla con ese PCM, se vuelve al PCM directo.
- `bootvoice/diag.log` en la memoria: modelo del equipo, dispositivos PCI de
  sonido, tarjetas y PCM de ALSA, perfil UCM aplicado y mensajes del núcleo
  sobre sonido y firmware. Se escribe al montar la memoria y cuando se
  encuentra la tarjeta.
- Guía para probar en equipos reales: [prueba-hardware.md](prueba-hardware.md).

## Tamaño

| | antes (2A) | ahora |
|---|---|---|
| `bootvoice.iso` | 37,5 MB | 56,7 MB |
| initramfs | — | 29,7 MB (553 módulos) |

## Verificación

- Pruebas unitarias del perfil UCM con un `alsaucm` simulado.
- `alsaucm` del initramfs acepta `-c hw:N` (comprobado en chroot).
- Regresión en QEMU (`tests/e2e/e2e_qemu.sh all`): 29 OK.
- Compilación reproducible: dos compilaciones dan los mismos SHA-256.
- `diag.log` comprobado en QEMU con y sin tarjeta de sonido.

## Pendiente

- QEMU no emula SOF ni SoundWire: falta probar en portátiles reales.
- AMD ACP con DSP: el firmware `amd/sof` no está en Ubuntu 24.04.
