#!/bin/sh
# Bootvoice: activa el lector de pantalla Orca en la sesión live de Fedora.
# Hook pre-pivot de dracut (se ejecuta con "." con el sistema en $NEWROOT,
# antes de arrancarlo). No usa exit: terminaría el hook de dracut.
#
# Variante: sin override global (GDM no lanza Orca); el autostart de la sesión
# activa la clave la primera vez y vigila que Orca corra.
bv_r=${NEWROOT:-/sysroot}
bv_log() { echo "bootvoice-a11y: $*" > /dev/kmsg 2>/dev/null; }
mkdir -p "$bv_r/usr/local/bin" "$bv_r/etc/xdg/autostart"
cat > "$bv_r/usr/local/bin/bootvoice-orca" <<'EOS'
#!/bin/sh
# Activa Orca al iniciar la sesión (solo la primera vez) y, si no corre, lo
# relanza: hasta 10 veces en 20 minutos. Si la persona lo apaga
# (Super+Alt+S), se respeta.
k=org.gnome.desktop.a11y.applications
m=${XDG_CACHE_HOME:-$HOME/.cache}/bootvoice-orca
if [ ! -e "$m" ]; then
    mkdir -p "${m%/*}" && : > "$m"
    gsettings set $k screen-reader-enabled true
fi
n=0
for i in $(seq 40); do
    sleep 30
    [ "$(gsettings get $k screen-reader-enabled)" = true ] || exit 0
    pgrep -f /usr/bin/orca >/dev/null && continue
    n=$((n + 1))
    [ $n -gt 10 ] && exit 0
    gsettings set $k screen-reader-enabled false
    sleep 2
    gsettings set $k screen-reader-enabled true
    # Si el escritorio no lanza Orca al cambiar la clave, se lanza aquí.
    sleep 5
    pgrep -f /usr/bin/orca >/dev/null || setsid orca --replace >/dev/null 2>&1 &
done
EOS
chmod 755 "$bv_r/usr/local/bin/bootvoice-orca"
printf '[Desktop Entry]\nType=Application\nName=Bootvoice Orca\nExec=/usr/local/bin/bootvoice-orca\nNoDisplay=true\n' \
    > "$bv_r/etc/xdg/autostart/bootvoice-orca.desktop"
# SELinux: los archivos nuevos no tienen etiqueta; se etiquetan con setfiles
# del propio sistema (funciona sin la política cargada).
bv_fc=$bv_r/etc/selinux/targeted/contexts/files/file_contexts
if [ -f "$bv_fc" ] && [ -x "$bv_r/usr/sbin/setfiles" ]; then
    chroot "$bv_r" /usr/sbin/setfiles -F /etc/selinux/targeted/contexts/files/file_contexts \
        /usr/local/bin/bootvoice-orca /etc/xdg/autostart/bootvoice-orca.desktop \
        && bv_log "etiquetas SELinux puestas" || bv_log "setfiles falló"
fi
bv_log "Orca activado"
unset bv_r bv_fc
