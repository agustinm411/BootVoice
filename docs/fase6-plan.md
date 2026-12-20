# Fase 6: auditoría y plan

Fecha: 20-12-2026. Modalidad: mejora de un sistema existente que funciona.
No se reescribe: se conserva lo que funciona y se cambia por etapas.

Referencia: especificación de calidad entregada por el responsable
(versión 1.0.0, 19-12-2026). Este plan solo contiene lo operativo.

## 1. Pedido

1. Cambiar el nombre de la herramienta a **Speech-Enabled Boot**.
2. Al iniciar, preguntar en qué disco buscar las imágenes.
3. Integrar en la ayuda el manual de usuario (instalación y uso).
4. Mejorar la aplicación según la especificación.

Decisiones del responsable (20-12-2026):

- Nombre: se cambia todo (archivos, carpetas, programas), con migración
  automática de las memorias que ya tienen la versión anterior.
- Disco: se pregunta solo si hay más de un disco; se marca el último elegido.
- Registro: español de Chile con tuteo.
- Manual: en los cuatro idiomas de la interfaz.

## 2. Línea base (commit 7b754e8)

| Área | Estado comprobado |
|---|---|
| Arranque BIOS y UEFI, Secure Boot | Probado en QEMU (CI) |
| Selector hablado, teclas, idiomas es/en/pt/fr | Pruebas unitarias y QEMU |
| Arranque one-shot y vuelta al selector | QEMU y equipo real (UEFI) |
| BootNext (volver a la memoria) | QEMU y equipo real |
| Imágenes en otras unidades (solo UEFI) | QEMU |
| Audio USB, HDA; HDMI | USB en equipo real; HDMI sin probar en real |
| Instalador Linux y Windows | Linux en CI; Windows con Wine |
| Construcción reproducible | CI y local coinciden |
| Pruebas: `go vet`, `go test ./...` | Pasan |

Funciones y atajos actuales: flechas, Inicio, Fin, letra (salta), R
(repetir), H o F1 (ayuda: una sola frase), + y − (velocidad), Re Pág y Av Pág
(volumen), L (idioma), Escape (menú de Ventoy), Enter (confirmar).

## 3. Matriz de brechas

Estados: C conforme, P parcial, N no conforme, NA no aplica.

| # | Requisito | Evidencia | Estado | Severidad | Acción | Prueba de aceptación |
|---|---|---|---|---|---|---|
| B1 | Manual de usuario con instalación, uso, accesibilidad, problemas, glosario | Solo README y guías de prueba | N | Alta | Manual en `internal/manual/` (4 idiomas) | Existe y se incluye en el ZIP |
| B2 | Ayuda integrada en la aplicación | H dice una sola frase | P | Alta | H abre el manual navegable por voz | QEMU: H, flechas y Escape |
| B3 | Fuente única del manual | — | N | Media | El mismo Markdown se incrusta en el programa | Prueba que compara secciones |
| B4 | Español de Chile con tuteo | Mensajes con "usted" | N | Media | Revisar todos los textos | Búsqueda de formas de usted |
| B5 | Mensajes con qué pasó, consecuencia y acción | Algunos sin acción ("Error: no se pudo guardar…") | P | Media | Reescribir mensajes de error | Revisión de textos |
| B6 | Nombre de producto coherente | "Bootvoice" en todo | N | Alta (pedido) | Renombrar con migración | Instalar sobre una memoria con la versión anterior |
| B7 | Elegir dónde buscar | Se busca en todas las unidades | N | Alta (pedido) | Pregunta de disco | QEMU con dos discos |
| B8 | Nombre del producto bien pronunciado | — | N | Media | Cambiar a voz inglesa solo para el nombre (SSML) | Fonemas de espeak-ng |
| B9 | Registro de decisiones | Decisiones dispersas en informes | P | Baja | `docs/decisiones.md` | Existe |
| B10 | Guía de mantención | Parte en README | P | Baja | Sección en el manual técnico del README | Existe |
| B11 | Glosario | — | N | Baja | En el manual | Existe |
| B12 | Desinstalación y actualización documentadas | En README | C | — | Pasar al manual | — |
| B13 | Construcción reproducible | CI | C | — | Mantener | SHA256SUMS iguales |
| B14 | Privacidad: sin red ni telemetría | El programa no usa red | C | — | Declararlo en el manual | — |
| B15 | Seguridad: otras unidades solo lectura | Montaje MS_RDONLY | C | — | Mantener | — |
| B16 | Pruebas con lector de pantalla del instalador Windows | Sin prueba real | P | Media | Sigue pendiente (requiere persona) | Guía de prueba |
| B17 | Prueba en portátiles y HDMI real | Sin prueba | P | Media | Sigue pendiente | Guía de prueba |

## 4. Plan por etapas

Cada etapa se prueba antes de pasar a la siguiente.

1. **6B Nombre.** Rutas nuevas (`/speech-enabled-boot/`,
   `speech-enabled-boot.iso`, `speech-enabled-boot.json`), módulo Go,
   comandos y paquetes. El instalador reconoce la instalación anterior,
   migra configuración, idiomas y estado, y borra la carpeta antigua.
   Nombre hablado con voz inglesa.
2. **6C Disco.** Lista de discos con nombre hablado (tipo, modelo, tamaño);
   opción "Todos los discos"; se recuerda la elección.
3. **6D Textos.** Tuteo y mensajes completos en los cuatro idiomas.
4. **6E Manual.** Manual en Markdown, incrustado en el programa; H lo abre:
   flechas abajo y arriba para párrafos, derecha e izquierda para secciones.
5. **6F Cierre.** Pruebas, QEMU, construcción reproducible, documentación,
   informe.

## 5. Fuera de alcance

- Cambiar el nombre del repositorio en GitHub (lo hace el responsable).
- Publicar la versión (requiere aprobación).
- Pruebas en hardware real y con lectores de pantalla en Windows (requieren
  una persona; quedan guías).
