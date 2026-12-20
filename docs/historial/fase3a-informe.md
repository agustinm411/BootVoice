# Fase 3A: CI y publicación — informe

## Hecho

- `.github/workflows/ci.yml`: en cada push y PR.
  - `go`: gofmt, vet, pruebas; vet para Windows de los paquetes que usará el
    instalador (3B).
  - `build`: dos compilaciones, compara `SHA256SUMS`, tamaño < 100 MB,
    sube la ISO, `ventoy_grub.cfg`, `bootvoice`, `BUILDINFO`.
  - `e2e` en QEMU con KVM: exFAT (todo), NTFS, FAT32, ext4 y Secure Boot.
- `.github/workflows/release.yml`: con una etiqueta `vX.Y.Z` corre la CI,
  comprueba que coincide con `VERSION`, arma el ZIP y crea la publicación con
  las notas de los dos CHANGELOG.
- Versión: `VERSION` (0.3.0), `bootvoice version`, en el registro y en
  `diag.log`.
- `scripts/package.sh`: ZIP reproducible con ISO, instalador, README,
  CHANGELOG, guías y `SHA256SUMS`. `install.sh` funciona desde el ZIP.
- `BUILDINFO`: versiones de las herramientas y sumas de las piezas intermedias.

## Reproducibilidad entre máquinas

Comprobada: el runner de GitHub y el contenedor local dan la misma
`bootvoice.iso` (267c343f…) con el mismo commit. Se corrigieron dos causas:

- El runner tiene otro Go en `/usr/bin`; ahora el Go elegido va primero.
- grub-mkrescue nombra `/.disk/*.uuid` con la hora; con el reloj de faketime
  en marcha dependía de lo que tardaba la compilación. Ahora hora congelada.

## Pendiente

- Probar `release.yml` de verdad: el lanzamiento a mano solo funciona cuando el
  archivo está en la rama principal; la etiqueta, al publicar.
- Pruebas en hardware real (SOF de Intel, registro de clave de Secure Boot).
