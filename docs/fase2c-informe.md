# Fase 2C — Robustez y pendientes

## Disco interno del equipo

- Nueva entrada al final de la lista: "Disco interno del equipo"
  (`"local_disk_entry"` en `bootvoice.json`, activada por defecto).
- Pedido one-shot `LOCAL_DISK`. El despachador (`ventoy_grub.cfg`, función
  `bv_localboot`):
  - BIOS: `chainloader +1` del primer disco que no es la memoria (`$vtoydev`).
    Sin `drivemap`: con el intercambio, el número de disco que recibe el MBR
    en DL apuntaba a la memoria y volvía a arrancar Ventoy.
  - UEFI: busca `bootmgfw.efi` de Windows, los shim de Ubuntu, Debian, Fedora,
    openSUSE, CentOS, Rocky, Alma y Red Hat, GRUB de Arch, systemd-boot y por
    último `/EFI/BOOT/BOOTX64.EFI`, en los otros discos. Si no hay nada,
    `exit` devuelve el control al firmware (siguiente opción de arranque).
  - Si falla, vuelve Bootvoice.
- E2E (`e2e_qemu.sh local`): disco interno de prueba con GRUB para BIOS (en el
  MBR) y UEFI (`BOOTX64.EFI`) que escribe una marca. BIOS y UEFI: bien.

## Sistemas de archivos de la memoria

- Montaje en Bootvoice: FAT32 con `utf8` (nombres con tildes y eñes); NTFS
  con `force` si Windows lo dejó marcado como sucio.
- El instalador avisa si el sistema de archivos no es exFAT, FAT32, NTFS o ext4.
- Si GRUB no puede borrar el pedido (save_env falla), no arranca la imagen y
  Bootvoice lo dice al empezar ("no se pudo arrancar la imagen elegida...") y
  borra el pedido desde Linux.
- E2E con `FS=`: exFAT, NTFS, FAT32 y ext4, BIOS y UEFI: todo bien
  (13 comprobaciones por modo).

## Secure Boot

- Problema encontrado: con Secure Boot, después de registrar la clave de
  Ventoy, `bootvoice.iso` quedaba en `grub rescue`. El GRUB sin firmar de
  `grub-mkrescue` entra en modo "lockdown" y no carga módulos.
- Solución: la parte UEFI de la ISO usa la cadena firmada de Ubuntu, la misma
  que la ISO de Ubuntu 24.04.5 (`shimx64.efi.signed.latest`,
  `gcdx64.efi.signed`, núcleo firmado). La ISO se rearma con xorriso a partir
  del árbol de `grub-mkrescue`; sigue siendo reproducible.
- El registro de la clave de Ventoy (MokManager) no tiene voz.
  [secure-boot.md](secure-boot.md) da la secuencia exacta de teclas;
  `tests/e2e/secureboot_qemu.sh` la prueba en QEMU solo con teclas.
- Riesgo: si la computadora tiene otros discos, la lista de volúmenes de
  MokManager puede cambiar de orden. La guía explica cómo reintentar.

## Teclas

- `h`, `l` y `r` siguen siendo órdenes. Con Mayúsculas (Shift+H, Shift+L,
  Shift+R) saltan a imágenes con esa letra. Con Bloq Mayús activado, esas
  letras saltan en lugar de ser órdenes; F1 siempre es la ayuda.

## Diagnóstico

- `bootvoice/diag.log` (hecho en 2B).

## Verificación (compilación final)

- `go test ./...` y `go vet ./...`: bien.
- `tests/e2e/e2e_qemu.sh all`: 37 comprobaciones bien (BIOS, UEFI, sin sonido
  y disco interno en BIOS y UEFI).
- `FS=ntfs|fat32|ext4 tests/e2e/e2e_qemu.sh`: BIOS y UEFI bien con la
  compilación anterior; UEFI repetido con la cadena firmada: bien.
- `tests/e2e/secureboot_qemu.sh`: registro de la clave solo con teclas y
  Bootvoice habla con Secure Boot.
- `tests/e2e/a11y_qemu.sh` con Arch en UEFI: bien.
- Dos compilaciones: mismos SHA-256.
- `bootvoice.iso`: 63,6 MB (56,7 MB en 2B; +7 MB por la cadena firmada y
  porque la ISO ya no comparte la imagen EFI de grub-mkrescue).
