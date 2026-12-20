package winsetup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agustinm411/speech-enabled-boot/internal/install"
)

// Platform es lo que el instalador necesita del sistema.
type Platform interface {
	// Disks lista los discos físicos con sus volúmenes.
	Disks() ([]Disk, error)
	// RunElevated ejecuta exe con permiso de administrador (aviso UAC) en la
	// carpeta dir y espera a que termine; tick se llama cada medio segundo.
	// Devuelve ErrDenied si el usuario no dio el permiso.
	RunElevated(exe, params, dir string, tick func()) (exitCode uint32, err error)
	Sleep(d time.Duration)
}

// ErrDenied: el usuario respondió No al aviso de permisos de Windows.
var ErrDenied = errors.New("permiso de administrador denegado")

// ErrReported: el error ya se explicó al usuario.
var ErrReported = errors.New("error ya informado")

// Archivos de Ventoy2Disk en modo VTOYCLI (junto a Ventoy2Disk.exe).
const (
	cliDone    = "cli_done.txt"
	cliPercent = "cli_percent.txt"
	cliLog     = "log.txt"
)

// App es una ejecución del instalador.
type App struct {
	P       Platform
	In      *bufio.Reader
	Out     io.Writer
	Lang    string // "es" o "en"
	Dir     string // carpeta con speech-enabled-boot.iso y ventoy_grub.cfg
	Version string
	// VolumeWait es cuánto se espera a que Windows muestre la partición de
	// Ventoy después de instalarlo.
	VolumeWait time.Duration
}

// VentoyOpts son las opciones para preparar una memoria con Ventoy.
type VentoyOpts struct {
	GPT  bool // tabla GPT en vez de MBR
	NoSB bool // sin soporte de Secure Boot
	All  bool // ofrecer también discos que no son USB (nunca el de Windows)
}

// T traduce un mensaje.
func (a *App) T(key string, args ...any) string { return a.t(key, args...) }

func (a *App) t(key string, args ...any) string {
	m, ok := msgs[a.Lang]
	if !ok {
		m = msgs["es"]
	}
	s, ok := m[key]
	if !ok {
		s = msgs["es"][key]
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

func (a *App) say(key string, args ...any) { fmt.Fprintln(a.Out, a.t(key, args...)) }

// ask lee una línea; al final de la entrada devuelve "".
func (a *App) ask() string {
	s, _ := a.In.ReadString('\n')
	return strings.TrimSpace(s)
}

func (a *App) yes() bool {
	r := strings.ToLower(a.ask())
	return r == a.t("yes_letter") || r == "sí" || r == "si" || r == "yes"
}

func (a *App) fail(err error) error {
	if errors.Is(err, ErrReported) {
		return err
	}
	a.say("error", err)
	return ErrReported
}

// Title muestra el nombre y la versión.
func (a *App) Title() { a.say("title", a.Version) }

// Menu muestra las opciones y ejecuta la elegida.
func (a *App) Menu(o VentoyOpts) error {
	for {
		a.say("menu")
		a.say("ask_number")
		switch a.ask() {
		case "1":
			return a.Install("", false, false)
		case "2":
			return a.Ventoy(o)
		case "3":
			return a.Uninstall("", false, false)
		case "4":
			return a.Status()
		case "0", "":
			return nil
		default:
			a.say("invalid")
		}
	}
}

// Describe es la línea que presenta un disco.
func (a *App) Describe(d Disk) string {
	parts := []string{sizeText(d.Size, a.Lang)}
	if d.USB {
		parts = append(parts, a.t("usb"))
	} else {
		parts = append(parts, a.t("not_usb"))
	}
	if data, _, ok := d.Ventoy(); ok {
		ver := d.VentoyVersion
		if ver == "" {
			ver = a.t("ventoy_unknown")
		}
		where := data.Name()
		if len(data.Letters) == 0 {
			where = a.t("no_letter")
		}
		parts = append(parts, a.t("ventoy_on", ver, where))
		if install.HasLegacy(data.Root()) {
			parts = append(parts, a.t("bv_old"))
		} else if HasInstall(data.Root()) {
			parts = append(parts, a.t("bv_yes"))
		} else {
			parts = append(parts, a.t("bv_no"))
		}
	} else {
		parts = append(parts, a.t("without_ventoy"))
	}
	return a.t("disk_desc", d.Number, d.Model(), strings.Join(parts, ", "))
}

func (a *App) disks() ([]Disk, error) {
	a.say("searching")
	ds, err := a.P.Disks()
	if err != nil {
		return nil, a.fail(err)
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i].Number < ds[j].Number })
	return ds, nil
}

// pickVentoy elige una memoria con Ventoy que cumpla keep.
func (a *App) pickVentoy(keep func(Disk, *Volume) bool, noneKey string) (*Volume, error) {
	ds, err := a.disks()
	if err != nil {
		return nil, err
	}
	var list []Disk
	var vols []*Volume
	for _, d := range ds {
		if data, _, ok := d.Ventoy(); ok && !d.System && keep(d, data) {
			list = append(list, d)
			vols = append(vols, data)
		}
	}
	switch len(list) {
	case 0:
		a.say(noneKey)
		return nil, ErrReported
	case 1:
		a.say("found_one")
		fmt.Fprintln(a.Out, a.Describe(list[0]))
		return vols[0], nil
	}
	a.say("found_many", len(list))
	for i, d := range list {
		a.say("disk_line", i+1, a.Describe(d))
	}
	a.say("choose")
	n, err := strconv.Atoi(a.ask())
	if err != nil || n < 0 || n > len(list) {
		a.say("invalid")
		return nil, ErrReported
	}
	if n == 0 {
		return nil, nil
	}
	return vols[n-1], nil
}

// NormRoot convierte "E" o "E:" en "E:\".
func NormRoot(t string) string {
	t = strings.TrimSpace(t)
	if len(t) == 1 && isLetter(t[0]) {
		t += ":"
	}
	if len(t) == 2 && t[1] == ':' && isLetter(t[0]) {
		t += `\`
	}
	return t
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// findTarget busca la partición de datos de Ventoy con esa raíz.
func (a *App) findTarget(root string) (*Volume, error) {
	ds, err := a.disks()
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		data, _, ok := d.Ventoy()
		if !ok || d.System {
			continue
		}
		for _, r := range append([]string{data.Path}, data.Letters...) {
			if strings.EqualFold(r, root) {
				return data, nil
			}
		}
	}
	a.say("not_ventoy_tgt", root)
	return nil, ErrReported
}

func (a *App) files() (iso, cfg string, err error) {
	iso = filepath.Join(a.Dir, "speech-enabled-boot.iso")
	cfg = filepath.Join(a.Dir, "ventoy_grub.cfg")
	for _, f := range []string{iso, cfg} {
		if _, e := os.Stat(f); e != nil {
			a.say("missing_file", f)
			return "", "", ErrReported
		}
	}
	return iso, cfg, nil
}

// Install instala Speech-Enabled Boot. target vacío: se busca la memoria. force: no se
// comprueba que target sea una memoria con Ventoy (pruebas).
func (a *App) Install(target string, yes, force bool) error {
	iso, cfg, err := a.files()
	if err != nil {
		return err
	}
	var root, name string
	switch {
	case target != "" && force:
		root, name = NormRoot(target), target
	case target != "":
		v, err := a.findTarget(NormRoot(target))
		if err != nil {
			return err
		}
		root, name = v.Root(), v.Name()
	default:
		v, err := a.pickVentoy(func(Disk, *Volume) bool { return true }, "no_ventoy")
		if err != nil || v == nil {
			if v == nil && err == nil {
				a.say("cancelled")
			}
			return err
		}
		root, name = v.Root(), v.Name()
	}
	if !yes {
		a.say("confirm_install", name)
		if !a.yes() {
			a.say("cancelled")
			return nil
		}
	}
	return a.installTo(root, name, iso, cfg)
}

func (a *App) installTo(root, name, iso, cfg string) error {
	a.say("copying", name)
	if err := install.Install(root, iso, cfg); err != nil {
		return a.fail(err)
	}
	a.say("installed", name)
	a.say("eject")
	return nil
}

// Uninstall quita Speech-Enabled Boot. force: como en Install.
func (a *App) Uninstall(target string, yes, force bool) error {
	var root, name string
	if target != "" && force {
		root, name = NormRoot(target), target
	} else if target != "" {
		v, err := a.findTarget(NormRoot(target))
		if err != nil {
			return err
		}
		root, name = v.Root(), v.Name()
	} else {
		v, err := a.pickVentoy(func(_ Disk, v *Volume) bool { return HasInstall(v.Root()) }, "no_install")
		if err != nil || v == nil {
			if v == nil && err == nil {
				a.say("cancelled")
			}
			return err
		}
		root, name = v.Root(), v.Name()
	}
	if !yes {
		a.say("confirm_remove", name)
		if !a.yes() {
			a.say("cancelled")
			return nil
		}
	}
	if err := install.Uninstall(root); err != nil {
		return a.fail(err)
	}
	a.say("removed", name)
	a.say("eject")
	return nil
}

// Status muestra las memorias USB y las que tienen Ventoy.
func (a *App) Status() error {
	ds, err := a.disks()
	if err != nil {
		return err
	}
	var list []Disk
	for _, d := range ds {
		_, _, ok := d.Ventoy()
		if !d.System && (d.USB || ok) {
			list = append(list, d)
		}
	}
	if len(list) == 0 {
		a.say("status_none")
		return nil
	}
	a.say("status_head")
	for _, d := range list {
		fmt.Fprintln(a.Out, a.Describe(d))
	}
	return nil
}

var reVentoyDir = regexp.MustCompile(`(?i)ventoy-(\d+(?:\.\d+)+)`)

// FindVentoy2Disk busca Ventoy2Disk.exe en dir o en las carpetas del ZIP
// oficial descomprimido dentro (ventoy-X.Y.Z o ventoy-X.Y.Z-windows\ventoy-X.Y.Z).
func FindVentoy2Disk(dir string) (exe, version string) {
	var found []string
	if _, err := os.Stat(filepath.Join(dir, "Ventoy2Disk.exe")); err == nil {
		found = append(found, filepath.Join(dir, "Ventoy2Disk.exe"))
	}
	for _, pat := range []string{"*", filepath.Join("*", "*")} {
		m, _ := filepath.Glob(filepath.Join(dir, pat, "Ventoy2Disk.exe"))
		sort.Strings(m)
		found = append(found, m...)
	}
	if len(found) == 0 {
		return "", ""
	}
	// La versión más nueva si hay varias carpetas ventoy-X.Y.Z.
	best, bestVer := found[0], ""
	for _, f := range found {
		if m := reVentoyDir.FindStringSubmatch(filepath.Dir(f)); m != nil && verLess(bestVer, m[1]) {
			best, bestVer = f, m[1]
		}
	}
	if bestVer == "" {
		bestVer = "?"
	}
	return best, bestVer
}

// verLess compara versiones X.Y.Z numéricamente ("" es la menor).
func verLess(x, y string) bool {
	if x == "" {
		return y != ""
	}
	xs, ys := strings.Split(x, "."), strings.Split(y, ".")
	for i := 0; i < len(xs) || i < len(ys); i++ {
		var xi, yi int
		if i < len(xs) {
			xi, _ = strconv.Atoi(xs[i])
		}
		if i < len(ys) {
			yi, _ = strconv.Atoi(ys[i])
		}
		if xi != yi {
			return xi < yi
		}
	}
	return false
}

// VentoyParams arma los parámetros de VTOYCLI.
func VentoyParams(update bool, disk int, o VentoyOpts, usb bool) string {
	op := "/I"
	if update {
		op = "/U"
	}
	p := []string{"VTOYCLI", op, fmt.Sprintf("/PhyDrive:%d", disk)}
	if !update {
		if o.GPT {
			p = append(p, "/GPT")
		}
		if o.NoSB {
			p = append(p, "/NoSB")
		}
	}
	if !usb {
		p = append(p, "/NoUSBCheck")
	}
	return strings.Join(p, " ")
}

// Ventoy prepara una memoria con Ventoy2Disk (VTOYCLI) e instala Speech-Enabled Boot.
func (a *App) Ventoy(o VentoyOpts) error {
	iso, cfg, err := a.files()
	if err != nil {
		return err
	}
	exe, ver := FindVentoy2Disk(a.Dir)
	if exe == "" {
		a.say("v2d_missing", a.Dir)
		return ErrReported
	}
	vdir := filepath.Dir(exe)
	a.say("v2d_found", ver, vdir)

	ds, err := a.disks()
	if err != nil {
		return err
	}
	var cands []Disk
	for _, d := range ds {
		if !d.System && (d.USB || o.All) {
			cands = append(cands, d)
		}
	}
	if len(cands) == 0 {
		a.say("no_usb")
		return ErrReported
	}
	a.say("usb_list")
	for _, d := range cands {
		fmt.Fprintln(a.Out, a.Describe(d))
	}
	a.say("choose_disk")
	n, err := strconv.Atoi(a.ask())
	if err != nil {
		a.say("invalid")
		return ErrReported
	}
	if n == 0 {
		a.say("cancelled")
		return nil
	}
	var disk *Disk
	for i := range ds {
		if ds[i].Number == n {
			if ds[i].System {
				a.say("system_disk", n)
				return ErrReported
			}
			disk = &ds[i]
		}
	}
	if disk == nil || (!disk.USB && !o.All) {
		a.say("invalid")
		return ErrReported
	}

	update := false
	if _, _, ok := disk.Ventoy(); ok {
		v := disk.VentoyVersion
		if v == "" {
			v = a.t("ventoy_unknown")
		}
		a.say("has_ventoy", v)
		a.say("ask_number")
		switch a.ask() {
		case "1":
			update = true
		case "2":
		default:
			a.say("cancelled")
			return nil
		}
	}
	if update {
		a.say("update_confirm", n)
		if !a.yes() {
			a.say("cancelled")
			return nil
		}
	} else {
		a.say("erase_warn", n, disk.Model()+", "+sizeText(disk.Size, a.Lang))
		a.say("erase_confirm")
		if a.ask() != a.t("erase_word") {
			a.say("cancelled")
			return nil
		}
	}

	// El disco no debe haber cambiado entre la lista y ahora.
	again, err := a.P.Disks()
	if err != nil {
		return a.fail(err)
	}
	same := false
	for _, d := range again {
		if d.Number == n && !d.System && d.Size == disk.Size && d.Model() == disk.Model() {
			same = true
		}
	}
	if !same {
		a.say("disk_gone", n)
		return ErrReported
	}

	os.Remove(filepath.Join(vdir, cliDone))
	os.Remove(filepath.Join(vdir, cliPercent))
	a.say("uac")
	a.say("working")
	last := -1
	tick := func() {
		b, err := os.ReadFile(filepath.Join(vdir, cliPercent))
		if err != nil {
			return
		}
		p, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err != nil || p < 0 || p > 100 {
			return
		}
		if step := p / 25 * 25; step > last && step > 0 && step < 100 {
			last = step
			a.say("progress", step)
		}
	}
	_, err = a.P.RunElevated(exe, VentoyParams(update, n, o, disk.USB), vdir, tick)
	if errors.Is(err, ErrDenied) {
		a.say("uac_denied")
		return ErrReported
	}
	if err != nil {
		return a.fail(err)
	}
	done, _ := os.ReadFile(filepath.Join(vdir, cliDone))
	if strings.TrimSpace(string(done)) != "0" {
		a.say("v2d_failed", filepath.Join(vdir, cliLog))
		return ErrReported
	}
	if update {
		a.say("v2d_upd_ok", n)
	} else {
		a.say("v2d_ok", n)
	}

	data := a.waitVentoy(n)
	if data == nil {
		a.say("vol_timeout")
		return ErrReported
	}
	return a.installTo(data.Root(), data.Name(), iso, cfg)
}

// waitVentoy espera a que Windows muestre la partición de datos del disco n
// (con letra, si llega a tenerla dentro del plazo).
func (a *App) waitVentoy(n int) *Volume {
	wait := a.VolumeWait
	if wait == 0 {
		wait = 60 * time.Second
	}
	a.say("waiting_vol")
	var best *Volume
	for t := time.Duration(0); ; t += 2 * time.Second {
		if ds, err := a.P.Disks(); err == nil {
			for _, d := range ds {
				if d.Number != n {
					continue
				}
				if data, _, ok := d.Ventoy(); ok {
					v := *data
					best = &v
					if len(v.Letters) > 0 {
						return best
					}
				}
			}
		}
		if t >= wait {
			return best
		}
		a.P.Sleep(2 * time.Second)
	}
}
