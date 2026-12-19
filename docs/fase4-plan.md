# Fase 4: publicar Bootvoice 1.0 — plan

Alcance elegido: publicar la versión 1.0. Sin pruebas en hardware real en esta
fase: la 1.0 dice claramente que está probada en QEMU y Wine.

El repositorio es público: cada paso que publica algo (pull request, etiqueta,
publicación) se hace solo con tu confirmación explícita en ese momento.

## Orden

1. 4A Preparación (en la rama de trabajo) → **resumen y pausa**.
2. 4B Versión candidata `v1.0.0-rc.1` → **pausa antes de subir la etiqueta**.
3. 4C Pull request a `main` y versión `v1.0.0` → **pausa antes de cada paso**.
4. Resumen final y pausa.

## 4A. Preparación

- Versión `1.0.0-rc.1` en `VERSION`, y sección en los CHANGELOG (es y en) con
  lo agregado desde 0.3.0 (instalador de Windows, más sistemas con voz).
- `release.yml`: las versiones con guion (`-rc.1`) se publican como
  "prerelease". Comprobar que `package.sh` y `release-notes.sh` aceptan ese
  formato.
- Revisión completa de README.md y README.en.md: que todo lo dicho sea cierto
  hoy, que esté igual en los dos idiomas, y que sea fácil de leer con lector
  de pantalla (títulos, listas, sin depender de tablas largas).
- Sección "Estado" en los README: qué está probado (QEMU, Wine) y qué no
  (hardware real, Windows real, Fedora).
- Revisión de seguridad del instalador de Windows (corre Ventoy2Disk con
  permisos de administrador) y del instalador de Linux (borra y escribe en
  la memoria).
- Limpieza: scripts de prueba viejos (`tests/fase2`), referencias rotas en
  docs.
- Comprobación final: CI en verde, build reproducible (mismo hash en CI y
  local), ZIPs reproducibles.

## 4B. Versión candidata

- Con tu confirmación: subir la etiqueta `v1.0.0-rc.1` en la rama de trabajo.
  El workflow de la etiqueta corre aunque `main` no lo tenga.
- Verificar la publicación: los dos ZIP y sus `.sha256` se descargan, y las
  sumas coinciden con una compilación local del mismo commit.
- Si algo falla: arreglar, `rc.2`.

## 4C. Versión 1.0.0

- Con tu confirmación: pull request de la rama de trabajo a `main`. La fusión
  la haces tú.
- `VERSION` 1.0.0 y CHANGELOG; con tu confirmación, etiqueta `v1.0.0` en
  `main`.
- Verificar la publicación como en 4B.

## Criterios de aceptación

- Publicación `v1.0.0` en GitHub con los ZIP de Linux y Windows; sus SHA-256
  coinciden con una compilación local reproducible.
- CI en verde en `main`.
- README es y en revisados, con el estado de las pruebas.
- Sin cambios de funcionalidad respecto de la fase 3, salvo arreglos.

## Riesgos

- Publicar 1.0 sin pruebas en hardware real: se dice en los README y en las
  notas. Alternativa: llamarla 0.9 (decisión tuya en 4C).
- `gh release create` en el workflow depende del token de GitHub Actions con
  permiso de escritura en el repositorio (configuración del repositorio).
