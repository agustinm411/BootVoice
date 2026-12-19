# Fase 3C-1: más sistemas con voz — informe

Prueba en QEMU con KVM (GitHub Actions, workflow "Voz en ISOs reales",
`.github/workflows/a11y.yml`), igual que en 2A: Bootvoice elige la ISO "con
voz", la ISO arranca y se mide el sonido durante 15 minutos, pulsando Tab cada
minuto. Se exigen 10 s de voz. "Base" es la ISO sin Bootvoice ni reglas.

Reglas prototipo en `tests/a11y-proto/rules` (se copian a la memoria en
`/bootvoice/a11y/rules`). Run final: 50470411635 (commit c2b2b7d).

## Matriz

| Sistema | Mecanismo | Base | Con regla (UEFI / BIOS) | Resultado |
|---|---|---|---|---|
| Debian live 13.8 GNOME | Menú: `locales=`, tiempo de espera 2 s. Script `init-bottom` (initramfs-tools) que activa Orca en el sistema live | 0 s (se queda en el menú, sin tiempo de espera) | 229.9 s / 224.0 s | **Funciona** |
| Linux Mint 27 Cinnamon | Menú: `locale=`, tiempo 2 s. Sustituye `casper-bottom/30accessibility` (como Ubuntu). Activa la clave de GNOME **y la de Cinnamon** | 1.0 s (sonido de inicio) | 51.9 s / 50.4 s | **Funciona** |
| Fedora 45 Workstation live | Menú: entrada 0, tiempo 2 s. Hook `pre-pivot` de dracut; etiquetas SELinux con `setfiles` | 0 s | 5.6 s / 6.5 s | **Parcial**: llega al escritorio, Orca dice algo y calla |
| openSUSE Leap 16.1 (Agama) | — | — | — | **No viable**: la imagen no trae Orca, speech-dispatcher ni espeak |
| Kali | — | — | — | Sin probar: sus espejos no están permitidos en este entorno |
| Instalador de Windows 10/11 | — | — | — | Sin probar (sin ISO); ver abajo |

Criterio de la fase (al menos 2 sistemas nuevos con voz en QEMU): **cumplido**
con Debian live y Linux Mint, en UEFI y BIOS.

## Detalle por sistema

### Debian live (GNOME)

- Sin regla, el menú no tiene tiempo de espera: una persona ciega queda ante
  un menú mudo. La regla pone 2 s y elige "Live system".
- El script `bootvoice-a11y` va en `scripts/init-bottom` con un `ORDER` nuevo
  (inyección de Ventoy). Escribe el override de GSettings, compila esquemas y
  agrega el keepalive de Orca.
- Alternativa sin regla: la entrada "Start installer with speech synthesis"
  (debian-installer con voz) del mismo menú. Sirve para instalar, no para
  usar el sistema live.
- Riesgos: el `ORDER` inyectado reemplaza al original (hoy: udev y plymouth);
  si Debian agrega scripts a `init-bottom`, hay que actualizarlo. En 3C-2 se
  puede generar sin reemplazar, agregando una línea.

### Linux Mint (Cinnamon)

- Igual que Ubuntu (casper). En la primera prueba no habló: Cinnamon copia su
  clave `org.cinnamon.desktop.a11y.applications screen-reader-enabled` (falsa)
  sobre la de GNOME al iniciar. Con las dos claves activadas, habla.
- El override de Cinnamon solo se escribe si ese esquema existe (si no,
  `glib-compile-schemas` falla).
- Riesgos: menos voz que GNOME (50 s frente a 225 s): Cinnamon con Orca es
  más pobre (reportes de usuarios recomiendan MATE). El instalador
  (live-installer, GTK) no se probó con Orca.

### Fedora Workstation

- El hook se ejecuta y el escritorio arranca; antes, en BIOS, quedó una vez en
  la pantalla de acceso (GDM habló 20 s). Ahora llega al escritorio en los
  dos modos pero Orca habla unos 6 s y calla, aun con el keepalive que lo
  relanza.
- Sin registro del sistema en la prueba: no hay consola serie del kernel.
  Para 3C-2: un diagnóstico temporal que vuelque el journal (Orca,
  speech-dispatcher, PipeWire, SELinux) por el puerto serie.
- Riesgos: SELinux en modo enforcing, GNOME 50 en Wayland, la ventana de
  bienvenida que toma el foco. Hay reportes de que el atajo de Orca falla en
  el live de Fedora 44. El instalador (Anaconda web) tiene mala accesibilidad
  según reportes.
- Mientras tanto queda la regla actual (solo aviso: "Super+Alt+S activa
  Orca").

### openSUSE Leap 16.1

- El instalador Agama corre como interfaz web en Firefox sobre gnome-kiosk.
  La lista de paquetes de la imagen (`LiveOS/.packages.gz`) no tiene Orca,
  speech-dispatcher ni espeak: no hay qué activar.
- Reportes dicen que Agama 26 (Tumbleweed) incluiría Orca y BRLTTY; no se pudo
  descargar Tumbleweed desde los espejos permitidos.
- Propuesta: solo aviso, sin regla de voz.

### Kali

- No se pudo descargar (espejos no permitidos). Su instalador es
  debian-installer: es probable que la regla `debian-installer` existente o
  una similar sirva. Queda sin verificar.

### Instalador de Windows 10/11

- No se probó: no hay ISO de Windows (descarga con sesión de Microsoft).
- Fuentes públicas: Ctrl+Win+Enter inicia el Narrador durante la
  instalación (no hay confirmación oficial para WinPE). Microsoft reconoció
  un problema en 23H2 en el que el Narrador no respondía durante la
  instalación. 24H2 trae un instalador nuevo.
- No hay forma segura de activarlo solo: requeriría modificar `boot.wim`
  (WIM, no ISO9660), que `conf_replace` de Ventoy no permite.
- Propuesta: mantener el aviso actual ("Ctrl+Win+Enter activa el Narrador").

## Cambios de la prueba

- Workflow `a11y.yml`: matriz de 3 ISOs × base/regla (UEFI) + regla en BIOS.
  ISOs con SHA-256 fijo y caché.
- `tests/e2e/a11y_qemu.sh`: `DESKTOP`, `RULES_DIR`, `BASELINE=1`, `SHOT=1`
  (captura final en base64), tiempos por variable.
- Keepalive de Orca: si cambiar la clave no lanza Orca, lo lanza directamente
  (`setsid orca --replace`).
- Corrección: el artefacto del workflow no incluía `bootvoice.exe` y la
  instalación fallaba al verificar `SHA256SUMS`.

## Propuesta para 3C-2

1. Pasar a `internal/a11y/rules` las reglas de **Debian live** y **Linux
   Mint**, con pruebas unitarias. Generalizar el script de casper (Ubuntu y
   Mint comparten uno, con la clave de Cinnamon condicional).
2. `ORDER` de Debian sin perder entradas futuras (si es posible).
3. Fedora: una iteración de diagnóstico; si no se resuelve, queda con aviso.
4. E2E: agregar Debian live y Mint a `a11y_qemu.sh` por defecto y al
   workflow.
5. Avisos (sin voz automática) para openSUSE/Agama y Kali.
