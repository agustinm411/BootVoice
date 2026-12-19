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
exec 2>>/tmp/bootvoice-orca.state
echo "inicio $(date +%T) $(id -un) $XDG_SESSION_TYPE $(gsettings get $k screen-reader-enabled)" >&2
if [ ! -e "$m" ]; then
    mkdir -p "${m%/*}" && : > "$m"
    gsettings set $k screen-reader-enabled true
fi
n=0
for i in $(seq 40); do
    sleep 30
    [ "$(gsettings get $k screen-reader-enabled)" = true ] || exit 0
    echo "$(date +%T) clave=$(gsettings get $k screen-reader-enabled) orca=$(pgrep -f /usr/bin/orca | tr '\n' ' ')" >&2
    pgrep -f /usr/bin/orca >/dev/null && continue
    n=$((n + 1))
    [ $n -gt 10 ] && exit 0
    gsettings set $k screen-reader-enabled false
    sleep 2
    gsettings set $k screen-reader-enabled true
    # Si el escritorio no lanza Orca al cambiar la clave, se lanza aquí.
    sleep 5
    pgrep -f /usr/bin/orca >/dev/null || setsid orca --replace >/tmp/bootvoice-orca.log 2>&1 &
done
EOS
chmod 755 "$bv_r/usr/local/bin/bootvoice-orca"
printf '[Desktop Entry]\nType=Application\nName=Bootvoice Orca\nExec=/usr/local/bin/bootvoice-orca\nNoDisplay=true\n' \
    > "$bv_r/etc/xdg/autostart/bootvoice-orca.desktop"
# DIAGNÓSTICO TEMPORAL (solo prototipo): a los 7 minutos vuelca estado y
# journal por el puerto serie.
cat > "$bv_r/usr/local/bin/bootvoice-diag" <<'EOS'
#!/bin/sh
echo "bootvoice-diag: espera" > /dev/kmsg
sleep 420
u=$(id -un 1000 2>/dev/null)
bus=unix:path=/run/user/1000/bus
{
echo "==== BVDIAG ps"
ps -eo user,pid,etimes,args | grep -iE 'orca|speech|spd|pipewire|wireplumber|gnome-shell|gnome-session|bootvoice|at-spi' | grep -v grep
echo "==== BVDIAG clave ($u)"
runuser -u "$u" -- env DBUS_SESSION_BUS_ADDRESS=$bus gsettings get org.gnome.desktop.a11y.applications screen-reader-enabled
echo "==== BVDIAG audio"
runuser -u "$u" -- env XDG_RUNTIME_DIR=/run/user/1000 wpctl status 2>&1 | head -40
echo "==== BVDIAG keepalive"
cat /tmp/bootvoice-orca.state 2>&1 | tail -40
echo "==== BVDIAG orca.log"
tail -40 /tmp/bootvoice-orca.log 2>&1
echo "==== BVDIAG archivos"
ls -lZ /usr/local/bin /etc/xdg/autostart/bootvoice-orca.desktop
echo "==== BVDIAG journal"
journalctl -b --no-pager -o short-monotonic | grep -iE 'orca|speech|spd|bootvoice|avc:|at-spi|pipewire|wireplumber|a11y|screen.reader|autostart' | tail -200
echo "==== BVDIAG fin"
} > /dev/ttyS0 2>&1
EOS
chmod 755 "$bv_r/usr/local/bin/bootvoice-diag"
printf '[Unit]\nDescription=Bootvoice diag\n[Service]\nExecStart=/usr/local/bin/bootvoice-diag\n[Install]\nWantedBy=graphical.target\n' \
    > "$bv_r/usr/lib/systemd/system/bootvoice-diag.service"
# En /usr/lib: los presets del primer arranque borran los enlaces de /etc.
mkdir -p "$bv_r/usr/lib/systemd/system/graphical.target.wants"
ln -sf ../bootvoice-diag.service "$bv_r/usr/lib/systemd/system/graphical.target.wants/bootvoice-diag.service"
# SELinux: los archivos nuevos no tienen etiqueta; se etiquetan con setfiles
# del propio sistema (funciona sin la política cargada).
bv_fc=$bv_r/etc/selinux/targeted/contexts/files/file_contexts
if [ -f "$bv_fc" ] && [ -x "$bv_r/usr/sbin/setfiles" ]; then
    chroot "$bv_r" /usr/sbin/setfiles -F /etc/selinux/targeted/contexts/files/file_contexts \
        /usr/local/bin /etc/xdg/autostart/bootvoice-orca.desktop \
        /usr/lib/systemd/system/bootvoice-diag.service /usr/lib/systemd/system/graphical.target.wants \
        && bv_log "etiquetas SELinux puestas" || bv_log "setfiles falló"
fi
bv_log "Orca activado"
unset bv_r bv_fc
