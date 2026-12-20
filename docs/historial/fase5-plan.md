# Fase 5: idiomas y usabilidad — plan

Definida y ejecutada sin pausas, por pedido del usuario ("continúa todas las
fases automáticamente; al final corregimos"). Es la última fase de
desarrollo; después solo queda publicar.

## 5A. Idiomas

- Portugués de Brasil (`pt`, voz `pt-br`, `pt_BR.UTF-8`) y francés (`fr`, voz
  `fr-fr`, `fr_FR.UTF-8`): mensajes, palabras de los nombres de archivo,
  arquitecturas y tipos de archivo.
- Prueba: todos los idiomas incluidos tienen los mismos mensajes que el
  español; las voces existen en los datos de espeak-ng de la imagen.
- La tecla L recorre los cuatro idiomas.
- El instalador de Windows sigue en español e inglés (inglés para el resto).

## 5B. Recordar la última imagen

- Bootvoice guarda la última imagen elegida y, al volver, empieza la lista en
  ella: "Se encontraron 12 imágenes. 3 de 12, Ubuntu…". Útil tras reiniciar
  un instalador.
- Opción `remember_last` en `bootvoice.json` (activada por defecto).
- Pruebas unitarias y E2E (el anuncio inicial tras elegir una imagen).

## 5C. Guías en inglés

- `docs/prueba-hardware.en.md`, `docs/secure-boot.en.md`,
  `docs/prueba-windows.en.md`; enlaces en README.en.md; incluidas en los ZIP.

## Fuera de alcance (documentado como trabajo futuro)

- Voz en Fedora (ver `docs/fase3c2-informe.md`), Kali.
- Braille (BRLTTY): no hay cómo probarlo sin una línea braille.
- Pruebas en hardware real y Windows real.

## Criterios de aceptación

- Pruebas unitarias, Wine y E2E en verde; build reproducible.
- README es y en actualizados; CHANGELOG con lo nuevo.
