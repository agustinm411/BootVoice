# Fase 3 — Plan

Alcance acordado: instalar desde Windows, CI y publicación, y más sistemas con
voz. Queda fuera: ARM64 (solo x86_64) y Piper.

Orden de trabajo y puntos de control:

1. 3A CI y publicación.
2. 3B-1 Investigación: instalar Ventoy y Bootvoice desde Windows con lector de
   pantalla → **informe y pausa** para elegir enfoque.
3. 3B-2 Instalador para Windows.
4. 3C-1 Investigación de más sistemas con voz → **informe y pausa**.
5. 3C-2 Reglas y pruebas de los sistemas elegidos.
6. Resumen final de la fase y pausa.

## 3A. CI y publicación

- GitHub Actions (Ubuntu 24.04):
  - En cada push y pull request: `go vet`, `go test ./...`, compilación
    cruzada para Windows (prepara 3B).
  - Compilación de `bootvoice.iso` dos veces y comparación de SHA-256
    (reproducibilidad).
  - E2E en QEMU con KVM: `e2e_qemu.sh all`, `FS=ntfs|fat32|ext4` y
    `secureboot_qemu.sh`. Si el runner no tiene KVM, se marcan como pendientes,
    no como fallidas.
  - Las E2E con ISOs reales (2A) quedan como tarea manual: descargan varios GB.
- Publicación al crear una etiqueta `vX.Y.Z`: ZIP para Linux y para Windows
  (cuando exista 3B) con la ISO, el instalador, `SHA256SUMS` y notas de la
  versión en español e inglés.
- `CHANGELOG.md` y número de versión dentro del programa (`bootvoice --version`,
  y en `diag.log`).
- Riesgos: el entorno no puede crear la etiqueta ni ver los runners sin
  permisos de GitHub; los pasos de publicación se prueban en una rama.

## 3B. Instalar desde Windows

### 3B-1. Investigación

- ¿Ventoy2Disk.exe se puede usar con NVDA y el Narrador? Botones, avisos,
  elección de la memoria. Alternativas: Ventoy2Disk en línea de comandos
  (`VTOYCLI`), guía de teclas.
- Cómo encontrar la memoria Ventoy en Windows (etiqueta del volumen,
  partición VTOYEFI) sin confundirse con otros discos.
- Formato de entrega: programa de consola (lo leen bien los lectores de
  pantalla) frente a ventana simple.

Entregable: informe con lo encontrado, opciones y riesgos.

### 3B-2. Implementación (tras la confirmación)

- `bootvoice.exe` (Go, sin dependencias): `install`, `uninstall`, `status`,
  con mensajes cortos en español e inglés, sin tablas ni dibujos, y pedido de
  confirmación antes de escribir.
- `instalar.cmd` / `desinstalar.cmd` de doble clic.
- La misma lógica que en Linux (`internal/install`, edición segura de
  `ventoy.json`), con pruebas unitarias de rutas de Windows.
- Pruebas: unitarias en CI; ejecución con Wine si es posible; prueba manual
  en Windows real descrita paso a paso.

## 3C. Más sistemas con voz

### 3C-1. Investigación

- Linux Mint (Cinnamon, Orca en vivo), Fedora Workstation live (Orca),
  openSUSE, y otras que se encuentren (por ejemplo Debian live, Kali).
- Instalador de Windows 10/11: si el Narrador se puede activar solo.
- Prueba en QEMU como en 2A. Descargar ISOs requiere permitir los hosts de sus
  espejos en la red de este entorno (se pedirá al usuario).

Entregable: matriz por sistema con mecanismo, resultado y riesgos.

### 3C-2. Implementación

- Reglas JSON nuevas o corregidas, con pruebas unitarias.
- E2E `a11y_qemu.sh` ampliada a los sistemas elegidos.

## Criterios de aceptación de la fase

- Todas las pruebas unitarias y E2E anteriores siguen pasando.
- CI en verde en la rama; publicación probada.
- Instalación y desinstalación desde Windows probadas al menos con Wine o
  con una guía de prueba manual verificable.
- Al menos 2 sistemas nuevos arrancan con voz en QEMU.
- `bootvoice.iso` < 100 MB y build reproducible.
- README (es, en) actualizado.
