# Fase 6: informe

Fecha: 20-12-2026. Versión: 0.0.1. Plan: [fase6-plan.md](fase6-plan.md).
Decisiones: [decisiones.md](decisiones.md).

## Resultado

| # | Requisito | Antes | Ahora | Evidencia |
|---|---|---|---|---|
| B1 | Manual de usuario completo | N | C | `internal/manual/manual.{es,en}.md`, 21 secciones; en el ZIP (`docs/`) |
| B2 | Ayuda integrada | P | C | H o F1 abre el manual hablado; prueba unitaria y QEMU |
| B3 | Fuente única del manual | N | C | El mismo Markdown se incrusta con `go:embed`; `TestManuals` |
| B4 | Español de Chile con tuteo | N | C | Mensajes, instalador de Windows, manual, README y guías |
| B5 | Mensajes con acción | P | C | Mensajes de error y estados vacíos dicen qué hacer |
| B6 | Nombre nuevo con migración | N | C | `TestMigrateLegacy`, `TestStatusAndUpdateLegacy` |
| B7 | Elegir disco al iniciar | N | C | `TestDiskChoice`, `TestDiskRemembered`, QEMU `otherdisk` |
| B8 | Nombre bien pronunciado | N | C | SSML con voz inglesa; fonemas de espeak-ng en es y en |
| B9 | Registro de decisiones | P | C | `docs/decisiones.md` (D-001 a D-007) |
| B10 | Guía de mantención | P | C | README: compilar, traducir, publicar, pruebas |
| B11 | Glosario | N | C | Sección del manual |
| B12 | Actualizar y desinstalar | C | C | Secciones del manual |
| B13 | Construcción reproducible | C | C | Sin cambios en el método |
| B14 | Privacidad | C | C | Sección del manual |
| B15 | Otros discos solo lectura | C | C | Sin cambios |
| B16 | Instalador Windows con lector real | P | P | Requiere una persona; guía `docs/prueba-windows.md` |
| B17 | Notebooks y HDMI real | P | P | Requiere equipos; guía `docs/prueba-hardware.md` |

## Cambios para la persona usuaria

- Nombre: Speech-Enabled Boot. El nombre se dice con voz inglesa.
- Si hay más de un disco (solo UEFI), pregunta dónde buscar: memoria
  Ventoy, cada disco (tipo, modelo y tamaño) o todos. Recuerda la última
  elección. Retroceso vuelve a la pregunta.
- H o F1 abre el manual: flechas abajo y arriba por párrafo, derecha e
  izquierda por sección, Inicio y Fin, Enter o R repite, Escape cierra.
- "Disco interno del equipo" ahora es "Arrancar desde el disco interno".
- Instalar sobre una memoria con Bootvoice migra configuración, idiomas y
  la configuración previa de Ventoy.

## Pruebas ejecutadas

- `gofmt`, `go vet ./...`, `go vet` para Windows de los paquetes del
  instalador: sin errores.
- `go test ./...`: pasan todos los paquetes.
- QEMU (`tests/e2e/e2e_qemu.sh "uefi otherdisk local bios"`): ver abajo.

Resultado de QEMU (sin KVM, memoria exFAT): 49 comprobaciones bien, 0 fallas.

- UEFI y BIOS: lista, voz por intel-hda, arranque único, vuelta a la última
  imagen, F1 abre el manual, flecha abajo lee el párrafo siguiente, Escape
  lo cierra, Escape pide el menú de Ventoy.
- Otro disco, UEFI: pregunta el disco, nombra "Disco interno, QEMU
  HARDDISK", "Todos los discos" encuentra Gamma "en otro disco", la arranca
  y recuerda la elección. En BIOS no se buscan otros discos.
- Disco interno, BIOS y UEFI: Fin lleva a "Arrancar desde el disco
  interno" y lo arranca.

No se repitieron en esta fase: Secure Boot, sin sonido, otros sistemas de
archivos ni Wine. Corren en la CI.

## Cambios posteriores

- La voz quedaba cortada con HDMI: la salida de sonido ahora queda abierta,
  con silencio entre frases. Probado por el responsable en su equipo.
- Por pedido del responsable: solo español e inglés (se borraron el
  portugués y el francés, del programa, del manual y de las voces del ISO), y
  el manual ya no habla de Bootvoice.

## Pendiente

- Cambiar el nombre del repositorio en GitHub a `speech-enabled-boot`
  (lo hace el responsable). Los enlaces del manual ya usan ese nombre;
  GitHub redirige el nombre antiguo.
- Probar en equipos reales: nombres de discos, notebooks, HDMI.
- Probar el instalador de Windows con NVDA y el Narrador.
- Publicar la versión 0.0.1 (requiere aprobación).
