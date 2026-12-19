# Fase 5: informe

Idiomas y uso diario. Sin cambios de arranque ni de sonido.

## Hecho

- 5A. Portugués de Brasil (voz pt-br) y francés (voz fr-fr). La tecla L
  recorre en, es, fr, pt. El build falla si falta la voz de un idioma. La
  prueba de i18n exige que cada idioma tenga todos los mensajes y los mismos
  marcadores que el español.
- 5B. La lista empieza en la última imagen elegida (`remember_last`,
  activado por defecto; `last_image` en `config.json`). Solo se guarda al
  confirmar con Enter y si cambió.
- 5C. Guías en inglés (`prueba-hardware.en.md`, `secure-boot.en.md`,
  `prueba-windows.en.md`), enlazadas desde README.en.md e incluidas en los
  ZIP. CHANGELOG 0.0.1 y VERSION 0.0.1.

## Verificación

- go vet y go test: bien.
- CI de 434d6bd: todo verde (go, build, wine, e2e exfat, ntfs, fat32, ext4,
  secureboot). El e2e comprueba que el tercer arranque vuelve en la última
  imagen ("2 de 3, Beta").
- Voz en ISOs reales (16634ef, sin cambios de reglas desde entonces):
  Ubuntu, Mint y Debian live en UEFI y BIOS, bien. Fedora falla como se
  espera (solo aviso).
- Reproducible: el SHA256SUMS de CI y el local son iguales.
  - bootvoice.iso 87d885ecfd2ac54b5d4608c96d84acdf9fba49d0f5762566af1a12ce7e580f93
  - bootvoice b06a55a8a46cafae8c1060cdfaf36f12ab24bd37bf080215e5db8d72bf2d5aad
  - bootvoice.exe dabe7b02c7cc5787f2380805862eef62fdbcf7e355e291c369c1bb99288f85b9
  - ZIP linux 5a258e292a3df1ca7e40f0da150ae40e7794b2231d81f6f6443ff9d4c180ad8f
  - ZIP windows 713e44862580aa376a8e432dba26a7a6839186a855f1280748ce59ed31a0490a

Los hashes son del commit 434d6bd. Este informe cambia el commit, y con él
SOURCE_DATE_EPOCH: los hashes de la versión publicada serán otros, pero CI
y un build local del mismo commit deben coincidir.

## Pendiente (fuera de esta fase)

- Crear las etiquetas `v0.0.1-rc.1` (commit 325498b) y `v0.0.1` (último
  commit de la rama). Desde este entorno no se pueden crear: el push de
  etiquetas da 403. Al crearlas, `release.yml` publica sola.
- Pruebas en equipos reales y en Windows real.
- Voz en Fedora, Kali; braille.
