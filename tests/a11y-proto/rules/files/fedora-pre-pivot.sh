#!/bin/sh
# Bootvoice: activa el lector de pantalla Orca en la sesión live de Fedora.
# Hook pre-pivot de dracut (se ejecuta con "." con el sistema en $NEWROOT,
# antes de arrancarlo). No usa exit: terminaría el hook de dracut.
bv_r=${NEWROOT:-/sysroot}
bv_s=$bv_r/usr/share/glib-2.0/schemas
bv_log() { echo "bootvoice-a11y: $*" > /dev/kmsg 2>/dev/null; }
if [ -d "$bv_s" ]; then
    printf '[org.gnome.desktop.a11y.applications]\nscreen-reader-enabled=true\n' > "$bv_s/90_bootvoice.gschema.override"
    chroot "$bv_r" glib-compile-schemas /usr/share/glib-2.0/schemas && bv_log "esquemas compilados"
    mkdir -p "$bv_r/usr/local/bin" "$bv_r/etc/xdg/autostart"
    cat > "$bv_r/usr/local/bin/bootvoice-orca" <<'EOS'
#!/bin/sh
# Si Orca no está corriendo (por ejemplo, abortó al iniciar en una máquina
# lenta), se relanza: hasta 10 veces en 20 minutos. Si la persona lo apaga
# (Super+Alt+S), se respeta.
k=org.gnome.desktop.a11y.applications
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
    # SELinux: los archivos nuevos no tienen etiqueta; se etiquetan con
    # setfiles del propio sistema (funciona sin la política cargada).
    bv_fc=$bv_r/etc/selinux/targeted/contexts/files/file_contexts
    if [ -f "$bv_fc" ] && [ -x "$bv_r/usr/sbin/setfiles" ]; then
        chroot "$bv_r" /usr/sbin/setfiles -F /etc/selinux/targeted/contexts/files/file_contexts \
            /usr/share/glib-2.0/schemas /usr/local/bin/bootvoice-orca /etc/xdg/autostart/bootvoice-orca.desktop \
            && bv_log "etiquetas SELinux puestas" || bv_log "setfiles falló"
    fi
    bv_log "Orca activado"
else
    bv_log "no se encontró $bv_s"
fi
unset bv_r bv_s bv_fc
