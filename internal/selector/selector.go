// Package selector contiene la lógica del selector hablado, sin depender del
// hardware: recibe teclas y produce mensajes y acciones. Así se puede probar.
//
// Tiene tres modos:
//   - discos: si hay más de un disco, pregunta en cuál buscar las imágenes;
//   - imágenes: la lista de imágenes para arrancar;
//   - ayuda: el manual de usuario, leído por secciones y párrafos.
package selector

import (
	"strconv"
	"strings"

	"github.com/agustinm411/speech-enabled-boot/internal/config"
	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
	"github.com/agustinm411/speech-enabled-boot/internal/images"
	"github.com/agustinm411/speech-enabled-boot/internal/keys"
	"github.com/agustinm411/speech-enabled-boot/internal/manual"
	"github.com/agustinm411/speech-enabled-boot/internal/names"
)

// CueKind indica el significado de un mensaje, para los pitidos de respaldo.
type CueKind int

const (
	CueInfo    CueKind = iota // instrucciones, ayuda, avisos
	CueItem                   // lectura de una entrada (Pos/Total)
	CueEdge                   // principio o fin de la lista
	CueConfirm                // pregunta de confirmación
	CueOK                     // acción aceptada (arranque)
	CueError                  // error o sin resultados
)

type Cue struct {
	Kind       CueKind
	Pos, Total int // 1..Total para CueItem
}

// Output es la salida de voz (con pitidos de respaldo).
type Output interface {
	Say(text string, cue Cue)
	SetVoice(voice string)
	SetRate(rate int)
	SetVolume(percent int)
}

// Actions son las acciones con efectos fuera del selector.
type Actions interface {
	Boot(path string) error // escribe el pedido one-shot y reinicia
	VentoyMenu() error      // pide el menú normal de Ventoy y reinicia
	SaveConfig(c config.Config)
	// Scan busca las imágenes del disco elegido (Disk.Key, o AllDisks).
	Scan(diskKey string) []images.Image
}

// LocalDisk es la ruta especial de la entrada "Arrancar desde el disco del
// equipo". El despachador de GRUB la reconoce.
const LocalDisk = "LOCAL_DISK"

// Tipos de disco (Disk.Kind).
const (
	KindVentoy   = "ventoy"   // la memoria con Ventoy
	KindInternal = "internal" // disco interno (SATA, NVMe)
	KindUSB      = "usb"      // otra memoria o disco USB
	KindCard     = "card"     // tarjeta de memoria (SD)
)

// Claves especiales de la elección de disco.
const (
	VentoyDisk = "ventoy" // Disk.Key de la memoria Ventoy
	AllDisks   = "all"    // "Todos los discos"
)

// Disk es un disco donde se pueden buscar imágenes.
type Disk struct {
	Key   string // identificador estable (número de serie, o modelo y tamaño)
	Kind  string
	Model string
	Size  int64 // bytes
}

type mode int

const (
	modeImages mode = iota
	modeDisks
	modeHelp
)

type Selector struct {
	cat     *i18n.Catalog
	lang    *i18n.Lang
	cfg     config.Config
	all     []images.Image    // todas las encontradas, con o sin aviso
	imgs    []images.Image    // las que se listan (más la entrada del disco local)
	hidden  int               // imágenes con aviso ocultas
	aliases map[string]string // ruta -> alias (ventoy.json + configuración)
	notice  string            // aviso que se dice antes de la bienvenida
	real    int               // imágenes encontradas (sin la entrada del disco local)
	cur     int
	confirm bool
	done    bool
	out     Output
	act     Actions

	mode     mode
	disks    []Disk // con "Todos los discos" al final; vacío si hay un solo disco
	diskCur  int
	diskName string // disco elegido, para los mensajes

	help     []manual.Section
	helpSec  int
	helpPar  int  // -1: el título de la sección
	helpFrom mode // modo al que se vuelve al cerrar la ayuda
}

// New crea el selector. aliases: alias de menu_alias de Ventoy; los de
// cfg.Aliases tienen prioridad.
func New(cat *i18n.Catalog, cfg config.Config, imgs []images.Image, ventoyAliases map[string]string, out Output, act Actions) *Selector {
	s := &Selector{cat: cat, cfg: cfg, out: out, act: act, aliases: map[string]string{}}
	for k, v := range ventoyAliases {
		s.aliases[k] = v
	}
	for k, v := range cfg.Aliases {
		s.aliases[k] = v
	}
	s.lang = cat.Get(cfg.Language)
	s.setImages(imgs)
	s.setLang(s.lang)
	out.SetRate(cfg.Rate)
	out.SetVolume(cfg.Volume)
	return s
}

// SetDisks ofrece elegir el disco al empezar, si hay más de uno. disks debe
// empezar por la memoria Ventoy. Se llama antes de Start.
func (s *Selector) SetDisks(disks []Disk) {
	if len(disks) < 2 {
		s.disks = nil
		if len(disks) == 1 {
			s.diskName = s.diskText(disks[0])
		}
		return
	}
	s.disks = append(append([]Disk(nil), disks...), Disk{Key: AllDisks})
	s.diskCur = 0
	for i, d := range s.disks {
		if d.Key == s.cfg.LastDisk {
			s.diskCur = i
		}
	}
	s.mode = modeDisks
}

// setImages cambia la lista de imágenes (más la entrada del disco local) y
// sitúa el cursor en la última elegida, si corresponde.
func (s *Selector) setImages(imgs []images.Image) {
	s.all = append([]images.Image(nil), imgs...)
	keep := ""
	if s.cfg.RememberLast {
		keep = s.cfg.LastImage
	}
	s.listImages(keep)
}

// listImages arma la lista a partir de s.all: oculta las imágenes con aviso
// (salvo cfg.ShowUnbootable) y deja el cursor en keep, si está en la lista.
func (s *Selector) listImages(keep string) {
	s.imgs, s.hidden = nil, 0
	for _, img := range s.all {
		if img.Problem != "" && !s.cfg.ShowUnbootable {
			s.hidden++
			continue
		}
		s.imgs = append(s.imgs, img)
	}
	s.real = len(s.imgs)
	if s.cfg.LocalDisk {
		s.imgs = append(s.imgs, images.Image{Path: LocalDisk})
	}
	s.cur = 0
	if keep != "" {
		for i, img := range s.imgs {
			if img.Path == keep {
				s.cur = i
				break
			}
		}
	}
	s.nameImages()
}

// unbootable cuenta las imágenes con aviso, se muestren o no.
func (s *Selector) unbootable() int {
	n := 0
	for _, img := range s.all {
		if img.Problem != "" {
			n++
		}
	}
	return n
}

// toggleUnbootable muestra u oculta las imágenes que no parecen arrancables
// (tecla F2) y guarda la elección.
func (s *Selector) toggleUnbootable() {
	if s.unbootable() == 0 && s.mode == modeImages {
		s.sayThenItem(s.t("no_unbootable"), CueInfo)
		return
	}
	keep := ""
	if len(s.imgs) > 0 {
		keep = s.imgs[s.cur].Path
	}
	s.cfg.ShowUnbootable = !s.cfg.ShowUnbootable
	s.act.SaveConfig(s.cfg)
	msg := s.t("unbootable_hidden")
	if s.cfg.ShowUnbootable {
		msg = s.t("unbootable_shown")
	}
	if s.mode == modeDisks {
		s.say(msg+" "+s.diskItemText(), s.diskCue())
		return
	}
	s.listImages(keep)
	if s.real == 0 {
		s.sayThenItem(msg+" "+s.noneText(), CueInfo)
		return
	}
	s.sayThenItem(msg, CueInfo)
}

// hiddenText avisa cuántas imágenes están ocultas ("" si ninguna).
func (s *Selector) hiddenText() string {
	switch s.hidden {
	case 0:
		return ""
	case 1:
		return " " + s.t("hidden_one")
	}
	return " " + s.t("hidden_many", "n", strconv.Itoa(s.hidden))
}

// SetNotice hace que Start diga primero el mensaje key (por ejemplo, un fallo
// del arranque anterior).
func (s *Selector) SetNotice(key string) { s.notice = key }

func (s *Selector) confirmText() string {
	return s.t("confirm", "name", s.imgs[s.cur].Name)
}

func (s *Selector) setLang(l *i18n.Lang) {
	s.lang = l
	s.cfg.Language = l.Code
	voice := s.cfg.Voice
	if voice == "" {
		voice = l.Voice
	}
	s.out.SetVoice(voice)
	s.nameImages()
	if s.mode == modeHelp {
		s.help = manual.For(l.Code)
		s.helpSec, s.helpPar = 0, -1
	}
}

func (s *Selector) nameImages() {
	for i := range s.imgs {
		if s.imgs[i].Path == LocalDisk {
			s.imgs[i].Name = s.t("local_disk")
			continue
		}
		if a, ok := s.aliases[s.imgs[i].Path]; ok && a != "" {
			s.imgs[i].Name = a
		} else {
			s.imgs[i].Name = names.Spoken(s.imgs[i].Path, s.lang)
		}
		if _, _, other := images.ParseDrivePath(s.imgs[i].Path); other {
			s.imgs[i].Name += ", " + s.t("other_drive")
		}
		// Aviso de la revisión de la cabecera: se oye al recorrer la lista y
		// en la confirmación.
		if p := s.imgs[i].Problem; p != "" {
			s.imgs[i].Name += ", " + s.t("img_"+p)
		}
	}
}

// Images devuelve la lista actual (con nombres hablados).
func (s *Selector) Images() []images.Image { return s.imgs }

// Done indica que se pidió un arranque y el selector terminó.
func (s *Selector) Done() bool { return s.done }

func (s *Selector) t(key string, args ...string) string { return s.lang.T(key, args...) }

// Start anuncia la bienvenida y, según el caso, la pregunta del disco o las
// instrucciones y la primera entrada (en una sola frase: cada mensaje nuevo
// interrumpe al anterior).
func (s *Selector) Start() {
	text := s.t("welcome")
	if s.notice != "" {
		text = s.t(s.notice) + " " + text
	}
	if s.mode == modeDisks {
		s.say(text+" "+s.t("disk_question")+" "+s.t("disk_instructions")+" "+s.diskItemText(), s.diskCue())
		return
	}
	s.sayThenItem(text+" "+s.countText()+" "+s.instructions(), CueInfo)
}

// Idle se llama cuando pasan N segundos sin teclas: repite las instrucciones.
func (s *Selector) Idle() {
	switch {
	case s.done || s.mode == modeHelp:
		return
	case s.mode == modeDisks:
		s.say(s.t("disk_question")+" "+s.t("disk_instructions")+" "+s.diskItemText(), s.diskCue())
	case s.confirm:
		s.say(s.confirmText(), Cue{Kind: CueConfirm})
	case s.real == 0:
		s.sayThenItem(s.noneText(), CueInfo)
	default:
		s.sayThenItem(s.instructions(), CueInfo)
	}
}

func (s *Selector) countText() string {
	where := ""
	if s.diskName != "" {
		where = s.diskName
	}
	switch {
	case s.real == 0:
		return s.noneText()
	case s.real == 1 && where != "":
		return s.t("found_one_in", "disk", where) + s.hiddenText()
	case s.real == 1:
		return s.t("found_one") + s.hiddenText()
	case where != "":
		return s.t("found_many_in", "total", strconv.Itoa(s.real), "disk", where) + s.hiddenText()
	}
	return s.t("found_many", "total", strconv.Itoa(s.real)) + s.hiddenText()
}

func (s *Selector) instructions() string {
	if len(s.disks) > 0 {
		return s.t("instructions_disks")
	}
	return s.t("instructions")
}

func (s *Selector) noneText() string {
	if s.hidden > 0 {
		return s.t("none_bootable") + s.hiddenText()
	}
	if len(s.disks) > 0 {
		return s.t("none_disks")
	}
	return s.t("none")
}

func (s *Selector) say(text string, cue Cue) { s.out.Say(text, cue) }

func (s *Selector) itemText() string {
	return s.t("position", "n", strconv.Itoa(s.cur+1), "total", strconv.Itoa(len(s.imgs)),
		"name", s.imgs[s.cur].Name)
}

func (s *Selector) readCurrent() { s.sayThenItem("", CueItem) }

// sayThenItem dice prefix seguido de la entrada actual (si hay entradas).
// Para los pitidos de respaldo se usa la señal de prefix, o la de la entrada.
func (s *Selector) sayThenItem(prefix string, kind CueKind) {
	if len(s.imgs) == 0 {
		if prefix == "" {
			s.say(s.noneText(), Cue{Kind: CueError})
		} else {
			s.say(prefix, Cue{Kind: kind})
		}
		return
	}
	text := s.itemText()
	if prefix != "" {
		text = prefix + " " + text
	}
	cue := Cue{Kind: kind}
	if kind == CueItem || kind == CueInfo {
		cue = Cue{Kind: CueItem, Pos: s.cur + 1, Total: len(s.imgs)}
	}
	s.say(text, cue)
}

// Handle procesa una tecla.
func (s *Selector) Handle(k keys.Key) {
	if s.done {
		return
	}
	switch {
	case s.mode == modeHelp:
		s.handleHelp(k)
		return
	case s.confirm:
		s.handleConfirm(k)
		return
	}
	// Teclas comunes a los discos y las imágenes.
	switch k.Code {
	case keys.PgUp:
		s.volume(config.StepVol)
		return
	case keys.PgDn:
		s.volume(-config.StepVol)
		return
	case keys.F1:
		s.openHelp()
		return
	case keys.F2:
		s.toggleUnbootable()
		return
	case keys.Esc:
		s.say(s.t("to_ventoy"), Cue{Kind: CueOK})
		if err := s.act.VentoyMenu(); err != nil {
			s.say(s.t("save_error"), Cue{Kind: CueError})
			return
		}
		s.done = true
		return
	case keys.Rune:
		switch k.Rune {
		case '+', '=':
			s.rate(config.StepRate)
			return
		case '-', '_':
			s.rate(-config.StepRate)
			return
		// h, l y r minúsculas son órdenes; con Mayúsculas (Shift+H...)
		// saltan a las entradas que empiezan con esa letra.
		case 'h', '?':
			s.openHelp()
			return
		case 'l':
			s.setLang(s.cat.Next(s.lang.Code))
			s.act.SaveConfig(s.cfg)
			if s.mode == modeDisks {
				s.say(s.t("language")+" "+s.diskItemText(), s.diskCue())
			} else {
				s.sayThenItem(s.t("language"), CueInfo)
			}
			return
		}
	}
	if s.mode == modeDisks {
		s.handleDisks(k)
		return
	}
	switch k.Code {
	case keys.Up:
		s.move(-1)
	case keys.Down:
		s.move(1)
	case keys.Home:
		s.jump(0)
	case keys.End:
		s.jump(len(s.imgs) - 1)
	case keys.Backspace:
		if len(s.disks) == 0 {
			s.say(s.t("one_disk"), Cue{Kind: CueError})
			return
		}
		s.mode = modeDisks
		s.say(s.t("disk_question")+" "+s.diskItemText(), s.diskCue())
	case keys.Enter:
		if len(s.imgs) == 0 {
			s.say(s.noneText(), Cue{Kind: CueError})
			return
		}
		s.confirm = true
		s.say(s.confirmText(), Cue{Kind: CueConfirm})
	case keys.Rune:
		if k.Rune == 'r' {
			s.readCurrent()
			return
		}
		s.letter(names.Fold(k.Rune))
	}
}

func (s *Selector) handleConfirm(k keys.Key) {
	switch k.Code {
	case keys.Enter:
		img := s.imgs[s.cur]
		s.say(s.t("booting", "name", img.Name), Cue{Kind: CueOK})
		if s.cfg.RememberLast && s.cfg.LastImage != img.Path {
			// Antes del pedido de arranque: después se reinicia.
			s.cfg.LastImage = img.Path
			s.act.SaveConfig(s.cfg)
		}
		if err := s.act.Boot(img.Path); err != nil {
			s.confirm = false
			s.say(s.t("save_error"), Cue{Kind: CueError})
			return
		}
		s.done = true
	case keys.Esc:
		s.confirm = false
		s.sayThenItem(s.t("cancelled"), CueInfo)
	case keys.Rune:
		if names.Fold(k.Rune) == 'r' {
			s.say(s.confirmText(), Cue{Kind: CueConfirm})
		}
	}
}

func (s *Selector) move(d int) {
	if len(s.imgs) == 0 {
		s.say(s.noneText(), Cue{Kind: CueError})
		return
	}
	n := s.cur + d
	if n < 0 {
		s.sayThenItem(s.t("top"), CueEdge)
		return
	}
	if n >= len(s.imgs) {
		s.sayThenItem(s.t("bottom"), CueEdge)
		return
	}
	s.cur = n
	s.readCurrent()
}

func (s *Selector) jump(i int) {
	if len(s.imgs) == 0 {
		s.say(s.noneText(), Cue{Kind: CueError})
		return
	}
	s.cur = i
	s.readCurrent()
}

// letter salta a la siguiente imagen (en ciclo) que empiece con r.
func (s *Selector) letter(r rune) {
	n := len(s.imgs)
	for i := 1; i <= n; i++ {
		j := (s.cur + i) % n
		if names.FirstLetter(s.imgs[j].Name) == r {
			s.cur = j
			s.readCurrent()
			return
		}
	}
	s.say(s.t("no_letter", "letter", strings.ToUpper(string(r))), Cue{Kind: CueError})
}

func (s *Selector) rate(d int) {
	s.cfg.Rate += d
	s.cfg.Clamp()
	s.out.SetRate(s.cfg.Rate)
	s.act.SaveConfig(s.cfg)
	s.say(s.t("rate", "value", strconv.Itoa(s.cfg.Rate)), Cue{Kind: CueInfo})
}

func (s *Selector) volume(d int) {
	s.cfg.Volume += d
	s.cfg.Clamp()
	s.out.SetVolume(s.cfg.Volume)
	s.act.SaveConfig(s.cfg)
	s.say(s.t("volume", "value", strconv.Itoa(s.cfg.Volume)), Cue{Kind: CueInfo})
}

// ---- Discos ----

// diskText es el nombre hablado de un disco: tipo, modelo y tamaño.
func (s *Selector) diskText(d Disk) string {
	if d.Key == AllDisks {
		return s.t("disk_all")
	}
	parts := []string{s.t("disk_" + d.Kind)}
	if m := strings.TrimSpace(d.Model); m != "" {
		parts = append(parts, m)
	}
	if d.Size > 0 {
		parts = append(parts, s.sizeText(d.Size))
	}
	return strings.Join(parts, ", ")
}

// sizeText dice un tamaño en gigabytes o terabytes, sin decimales desde 10.
func (s *Selector) sizeText(n int64) string {
	key, v := "size_gb", float64(n)/1e9
	if v >= 1000 {
		key, v = "size_tb", v/1000
	}
	var num string
	if v >= 10 {
		num = strconv.FormatFloat(v, 'f', 0, 64)
	} else {
		num = strconv.FormatFloat(v, 'f', 1, 64)
		num = strings.TrimSuffix(num, ".0")
		num = strings.Replace(num, ".", s.t("decimal"), 1)
	}
	return s.t(key, "n", num)
}

func (s *Selector) diskItemText() string {
	return s.t("position", "n", strconv.Itoa(s.diskCur+1), "total", strconv.Itoa(len(s.disks)),
		"name", s.diskText(s.disks[s.diskCur]))
}

func (s *Selector) diskCue() Cue {
	return Cue{Kind: CueItem, Pos: s.diskCur + 1, Total: len(s.disks)}
}

func (s *Selector) handleDisks(k keys.Key) {
	n := len(s.disks)
	switch k.Code {
	case keys.Up, keys.Down:
		d := 1
		if k.Code == keys.Up {
			d = -1
		}
		i := s.diskCur + d
		switch {
		case i < 0:
			s.say(s.t("top")+" "+s.diskItemText(), Cue{Kind: CueEdge})
		case i >= n:
			s.say(s.t("bottom")+" "+s.diskItemText(), Cue{Kind: CueEdge})
		default:
			s.diskCur = i
			s.say(s.diskItemText(), s.diskCue())
		}
	case keys.Home:
		s.diskCur = 0
		s.say(s.diskItemText(), s.diskCue())
	case keys.End:
		s.diskCur = n - 1
		s.say(s.diskItemText(), s.diskCue())
	case keys.Enter:
		s.chooseDisk()
	case keys.Rune:
		if k.Rune == 'r' {
			s.say(s.diskItemText(), s.diskCue())
			return
		}
		r := names.Fold(k.Rune)
		for i := 1; i <= n; i++ {
			j := (s.diskCur + i) % n
			if names.FirstLetter(s.diskText(s.disks[j])) == r {
				s.diskCur = j
				s.say(s.diskItemText(), s.diskCue())
				return
			}
		}
		s.say(s.t("no_letter_disk", "letter", strings.ToUpper(string(k.Rune))), Cue{Kind: CueError})
	}
}

func (s *Selector) chooseDisk() {
	d := s.disks[s.diskCur]
	s.diskName = s.diskText(d)
	if d.Key == AllDisks {
		s.diskName = ""
	}
	if s.cfg.LastDisk != d.Key {
		s.cfg.LastDisk = d.Key
		s.act.SaveConfig(s.cfg)
	}
	s.mode = modeImages
	s.setImages(s.act.Scan(d.Key))
	s.sayThenItem(s.countText()+" "+s.instructions(), CueInfo)
}

// ---- Ayuda (manual) ----

func (s *Selector) openHelp() {
	s.help = manual.For(s.lang.Code)
	if len(s.help) == 0 {
		s.say(s.t("help_missing"), Cue{Kind: CueError})
		return
	}
	s.helpFrom = s.mode
	s.mode = modeHelp
	s.helpSec, s.helpPar = 0, -1
	s.say(s.t("help_open", "total", strconv.Itoa(len(s.help)))+" "+s.helpText(), Cue{Kind: CueInfo})
}

func (s *Selector) closeHelp() {
	s.mode = s.helpFrom
	switch {
	case s.mode == modeDisks:
		s.say(s.t("help_closed")+" "+s.diskItemText(), s.diskCue())
	case s.confirm:
		s.say(s.t("help_closed")+" "+s.confirmText(), Cue{Kind: CueConfirm})
	default:
		s.sayThenItem(s.t("help_closed"), CueInfo)
	}
}

// helpText es el texto actual: el título de la sección (con su número) o un
// párrafo.
func (s *Selector) helpText() string {
	sec := s.help[s.helpSec]
	if s.helpPar < 0 {
		title := sec.Title
		if title == "" {
			title = s.t("help_untitled")
		}
		return s.t("help_section", "n", strconv.Itoa(s.helpSec+1),
			"total", strconv.Itoa(len(s.help)), "title", title)
	}
	return sec.Paragraphs[s.helpPar]
}

func (s *Selector) handleHelp(k keys.Key) {
	switch k.Code {
	case keys.Esc, keys.F1, keys.Backspace:
		s.closeHelp()
	case keys.Down:
		s.helpStep(1)
	case keys.Up:
		s.helpStep(-1)
	case keys.Right:
		s.helpSection(1)
	case keys.Left:
		s.helpSection(-1)
	case keys.Home:
		s.helpSec, s.helpPar = 0, -1
		s.say(s.helpText(), Cue{Kind: CueInfo})
	case keys.End:
		s.helpSec = len(s.help) - 1
		s.helpPar = len(s.help[s.helpSec].Paragraphs) - 1
		s.say(s.helpText(), Cue{Kind: CueInfo})
	case keys.Enter:
		s.say(s.helpText(), Cue{Kind: CueInfo})
	case keys.PgUp:
		s.volume(config.StepVol)
	case keys.PgDn:
		s.volume(-config.StepVol)
	case keys.Rune:
		switch k.Rune {
		case 'h', 'H', '?':
			s.closeHelp()
		case 'r', 'R':
			s.say(s.helpText(), Cue{Kind: CueInfo})
		case '+', '=':
			s.rate(config.StepRate)
		case '-', '_':
			s.rate(-config.StepRate)
		}
	}
}

// helpStep avanza o retrocede un párrafo; al terminar una sección pasa al
// título de la siguiente.
func (s *Selector) helpStep(d int) {
	sec, par := s.helpSec, s.helpPar+d
	if par >= len(s.help[sec].Paragraphs) {
		sec, par = sec+1, -1
	}
	if par < -1 {
		sec--
		if sec >= 0 {
			par = len(s.help[sec].Paragraphs) - 1
		}
	}
	if sec < 0 {
		s.say(s.t("help_top")+" "+s.helpText(), Cue{Kind: CueEdge})
		return
	}
	if sec >= len(s.help) {
		s.say(s.t("help_end"), Cue{Kind: CueEdge})
		return
	}
	s.helpSec, s.helpPar = sec, par
	s.say(s.helpText(), Cue{Kind: CueInfo})
}

func (s *Selector) helpSection(d int) {
	sec := s.helpSec + d
	if sec < 0 {
		s.helpPar = -1
		s.say(s.t("help_top")+" "+s.helpText(), Cue{Kind: CueEdge})
		return
	}
	if sec >= len(s.help) {
		s.say(s.t("help_end"), Cue{Kind: CueEdge})
		return
	}
	s.helpSec, s.helpPar = sec, -1
	s.say(s.helpText(), Cue{Kind: CueInfo})
}
