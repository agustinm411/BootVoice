# Fase 4A: preparación de la primera publicación — informe

## Hecho

- Versión `0.0.1-rc.1` (`VERSION`). La sección 0.3.0 de los CHANGELOG, que
  nunca se publicó, pasa a `0.0.1-rc.1`, con una línea de estado: probada en
  QEMU y Wine, todavía no en equipos reales ni en Windows real.
- `release.yml`: una versión con guion se publica como candidata
  (`--prerelease`).
- README es y en revisados:
  - Sección "Estado" al principio: qué se probó y qué no.
  - Desinstalar: desde Windows (opción 3) o con `./install.sh --uninstall`
    en la carpeta del ZIP (antes decía `scripts/install.sh`, que no está en
    el ZIP).
  - Lista en lugar de tabla para los sistemas con voz.
  - Compilar: Go 1.24 o más nuevo (el `golang` de apt en Ubuntu 24.04 es
    1.22); tamaño de la ISO, 61 MB.
  - Fedora en limitaciones; ejemplos con 0.0.1.
- Limpieza: quitado `tests/fase2` (lo reemplaza `tests/e2e/a11y_qemu.sh`).
  Avisos de shellcheck corregidos. Sin enlaces rotos en los documentos.

## Revisión de seguridad

Encontrado y corregido:

- `install.sh` con una carpeta en lugar de un disco no comprobaba que fuera
  una memoria con Ventoy. Con una carpeta equivocada escribía `ventoy/`,
  `bootvoice/` y `bootvoice.json` allí, y al desinstalar borraba su
  subcarpeta `bootvoice` aunque fuera ajena.
  - `install.Uninstall` (Linux y Windows) ya no borra `/bootvoice` si no
    tiene la imagen, el estado o el `grubenv` de Bootvoice. Con prueba
    unitaria.
  - `install.sh` con una carpeta exige que su disco tenga una partición
    VTOYEFI; si no, se niega. `--force` lo salta (las E2E montan la imagen
    con desplazamiento). Probado con `findmnt` y `lsblk` simulados: el
    contenedor no tiene particiones de loop.

Revisado sin problemas:

- `install.sh` con un disco: exige las dos particiones y VTOYEFI; no
  formatea; pide confirmación.
- Instalador de Windows: nunca ofrece el disco de Windows (si no se sabe
  cuál es, ningún disco interno); preparar con Ventoy exige escribir BORRAR;
  instalar y quitar no piden administrador; Ventoy2Disk se busca solo junto a
  `bootvoice.exe`.
- Bootvoice en la memoria: lee las ISO sin montarlas y con tamaños máximos;
  las reglas de la memoria usan expresiones regulares de Go (tiempo lineal) y
  sus archivos se leen con `os.DirFS` (sin salir de la carpeta de reglas).

## Comprobación final

- CI en verde (unitarias, Wine, E2E en exFAT, NTFS, FAT32, ext4 y Secure
  Boot) en el commit 1603452.
- Compilación reproducible: `SHA256SUMS` igual en CI y local:
  - `bootvoice.iso` 38e90a32…
  - `bootvoice` 887d6638…
  - `bootvoice.exe` bc352391…
  - `ventoy_grub.cfg` abbf103f…
- ZIP reproducibles (dos empaquetados, mismo hash).
- Voz en ISOs reales (run 50508560412, con `install.sh --force`): Ubuntu
  27.3 / 27.7 s, Mint 51.6 / 49.6 s, Debian live 229.0 / 228.0 s (UEFI /
  BIOS). Fedora sigue fallando (5.5 s), como se esperaba: solo da el aviso.

## Siguiente: 4B

Subir la etiqueta `v0.0.1-rc.1` (autorizado: seguir sin pausas). El workflow
"Publicación" corre la CI, arma los ZIP y crea la publicación candidata.
Después se comparan los ZIP publicados con una compilación local del mismo
commit.

Requisito: en la configuración del repositorio, Actions debe tener permiso de
escritura para crear publicaciones (Settings → Actions → General → Workflow
permissions), o al menos el permiso `contents: write` que pide el workflow no
debe estar bloqueado por la organización.
