# Fase 4: primera publicación (0.0.1) — plan

Alcance elegido: publicar la primera versión, **0.0.1**, desde la rama de
trabajo, sin pull request a `main`. Antes, una versión candidata
`0.0.1-rc.1`. Sin pruebas en hardware real en esta fase: la publicación dice
claramente que está probada en QEMU y Wine.

La versión interna 0.3.0 nunca se publicó; pasa a ser 0.0.1.

El repositorio es público: cada etiqueta y publicación se hace solo con tu
confirmación explícita en ese momento.

## Orden

1. 4A Preparación (en la rama de trabajo) → **resumen y pausa**.
2. 4B Versión candidata `v0.0.1-rc.1` → **pausa antes de subir la etiqueta**.
3. 4C Versión `v0.0.1` → **pausa antes de subir la etiqueta**.
4. Resumen final y pausa.

## 4A. Preparación

- `VERSION` `0.0.1-rc.1`. En los CHANGELOG (es y en), la sección 0.3.0 pasa a
  `0.0.1-rc.1`, con todo lo agregado después (instalador de Windows, más
  sistemas con voz).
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

- Con tu confirmación: subir la etiqueta `v0.0.1-rc.1` en la rama de trabajo.
  El workflow de la etiqueta corre aunque `main` no lo tenga.
- Verificar la publicación: los dos ZIP y sus `.sha256` se descargan, y las
  sumas coinciden con una compilación local del mismo commit.
- Si algo falla: arreglar y publicar `rc.2`.

## 4C. Versión 0.0.1

- `VERSION` 0.0.1 y CHANGELOG; con tu confirmación, etiqueta `v0.0.1` en la
  rama de trabajo.
- Verificar la publicación como en 4B.

## Criterios de aceptación

- Publicación `v0.0.1` en GitHub con los ZIP de Linux y Windows; sus SHA-256
  coinciden con una compilación local reproducible.
- CI en verde en la rama de trabajo.
- README es y en revisados, con el estado de las pruebas.
- Sin cambios de funcionalidad respecto de la fase 3, salvo arreglos.

## Riesgos

- La publicación apunta a un commit de la rama de trabajo, no de `main`: quien
  mire `main` en GitHub no ve el código. Se avisa en las notas con el enlace a
  la rama.
- `gh release create` en el workflow depende del token de GitHub Actions con
  permiso de escritura en el repositorio (configuración del repositorio).
