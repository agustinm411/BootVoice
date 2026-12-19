// Package selector contiene la lógica del selector hablado, sin depender del
// hardware: recibe teclas y produce mensajes y acciones. Así se puede probar.
package selector

import (
	"strconv"
	"strings"

	"github.com/agustinm411/bootvoice/internal/config"
	"github.com/agustinm411/bootvoice/internal/i18n"
	"github.com/agustinm411/bootvoice/internal/images"
	"github.com/agustinm411/bootvoice/internal/keys"
	"github.com/agustinm411/bootvoice/internal/names"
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
}

// LocalDisk es la ruta especial de la entrada "Arrancar desde el disco del
// equipo". El despachador de GRUB la reconoce.
const LocalDisk = "LOCAL_DISK"

// Describer dice si una imagen arrancará con voz y, si no, la clave del
// mensaje con el atajo para activarla ("" si no se sabe). Puede leer la ISO:
// el selector guarda el resultado.
type Describer func(path string) (speech bool, hintKey string)

type a11yInfo struct {
	speech bool
	hint   string
}

type Selector struct {
	describe Describer
	info     map[string]a11yInfo
	cat      *i18n.Catalog
	lang     *i18n.Lang
	cfg      config.Config
	imgs     []images.Image
	aliases  map[string]string // ruta -> alias (ventoy.json + bootvoice.json)
	notice   string            // aviso que se dice antes de la bienvenida
	real     int               // imágenes de la memoria (sin la entrada del disco local)
	cur      int
	confirm  bool
	done     bool
	out      Output
	act      Actions
}

// New crea el selector. aliases: alias de menu_alias de Ventoy; los de
// cfg.Aliases tienen prioridad.
func New(cat *i18n.Catalog, cfg config.Config, imgs []images.Image, ventoyAliases map[string]string, out Output, act Actions) *Selector {
	s := &Selector{cat: cat, cfg: cfg, imgs: imgs, out: out, act: act, aliases: map[string]string{}}
	for k, v := range ventoyAliases {
		s.aliases[k] = v
	}
	for k, v := range cfg.Aliases {
		s.aliases[k] = v
	}
	s.real = len(imgs)
	if cfg.LocalDisk {
		s.imgs = append(append([]images.Image(nil), imgs...), images.Image{Path: LocalDisk})
	}
	if cfg.RememberLast && cfg.LastImage != "" {
		for i, img := range s.imgs {
			if img.Path == cfg.LastImage {
				s.cur = i
				break
			}
		}
	}
	s.setLang(cat.Get(cfg.Language))
	out.SetRate(cfg.Rate)
	out.SetVolume(cfg.Volume)
	return s
}

// SetNotice hace que Start diga primero el mensaje key (por ejemplo, un fallo
// del arranque anterior).
func (s *Selector) SetNotice(key string) { s.notice = key }

// SetDescriber activa los anuncios de accesibilidad de la imagen destino.
func (s *Selector) SetDescriber(d Describer) {
	s.describe = d
	s.info = map[string]a11yInfo{}
}

func (s *Selector) a11y(i int) a11yInfo {
	if s.describe == nil {
		return a11yInfo{}
	}
	p := s.imgs[i].Path
	if p == LocalDisk {
		return a11yInfo{}
	}
	if inf, ok := s.info[p]; ok {
		return inf
	}
	sp, h := s.describe(p)
	inf := a11yInfo{speech: sp, hint: h}
	s.info[p] = inf
	return inf
}

// spokenName es el nombre con ", arranca con voz" si corresponde.
func (s *Selector) spokenName(i int) string {
	if s.a11y(i).speech {
		return s.imgs[i].Name + ", " + s.t("with_speech")
	}
	return s.imgs[i].Name
}

// hint es la frase con el atajo para activar la voz, o "".
func (s *Selector) hint(i int) string {
	if inf := s.a11y(i); !inf.speech && inf.hint != "" {
		return s.t(inf.hint) + " "
	}
	return ""
}

func (s *Selector) confirmText() string {
	return s.hint(s.cur) + s.t("confirm", "name", s.spokenName(s.cur))
}

func (s *Selector) setLang(l *i18n.Lang) {
	s.lang = l
	s.cfg.Language = l.Code
	voice := s.cfg.Voice
	if voice == "" {
		voice = l.Voice
	}
	s.out.SetVoice(voice)
	for i := range s.imgs {
		if s.imgs[i].Path == LocalDisk {
			s.imgs[i].Name = s.t("local_disk")
			continue
		}
		if a, ok := s.aliases[s.imgs[i].Path]; ok && a != "" {
			s.imgs[i].Name = a
		} else {
			s.imgs[i].Name = names.Spoken(s.imgs[i].Path, l)
		}
	}
}

// Images devuelve la lista actual (con nombres hablados).
func (s *Selector) Images() []images.Image { return s.imgs }

// Done indica que se pidió un arranque y el selector terminó.
func (s *Selector) Done() bool { return s.done }

func (s *Selector) t(key string, args ...string) string { return s.lang.T(key, args...) }

// Start anuncia la bienvenida, las instrucciones y la primera entrada
// (en una sola frase: cada mensaje nuevo interrumpe al anterior).
func (s *Selector) Start() {
	text := s.t("welcome") + " " + s.countText() + " " + s.t("instructions")
	if s.notice != "" {
		text = s.t(s.notice) + " " + text
	}
	s.sayThenItem(text, CueInfo)
}

// Idle se llama cuando pasan N segundos sin teclas: repite las instrucciones.
func (s *Selector) Idle() {
	if s.done {
		return
	}
	if s.confirm {
		s.say(s.confirmText(), Cue{Kind: CueConfirm})
		return
	}
	if s.real == 0 {
		s.sayThenItem(s.t("none"), CueInfo)
		return
	}
	s.sayThenItem(s.t("instructions"), CueInfo)
}

func (s *Selector) countText() string {
	switch s.real {
	case 0:
		return s.t("none")
	case 1:
		return s.t("found_one")
	}
	return s.t("found_many", "total", strconv.Itoa(s.real))
}

func (s *Selector) say(text string, cue Cue) { s.out.Say(text, cue) }

func (s *Selector) itemText() string {
	return s.t("position", "n", strconv.Itoa(s.cur+1), "total", strconv.Itoa(len(s.imgs)),
		"name", s.spokenName(s.cur))
}

func (s *Selector) readCurrent() { s.sayThenItem("", CueItem) }

// sayThenItem dice prefix seguido de la entrada actual (si hay entradas).
// Para los pitidos de respaldo se usa la señal de prefix, o la de la entrada.
func (s *Selector) sayThenItem(prefix string, kind CueKind) {
	if len(s.imgs) == 0 {
		if prefix == "" {
			s.say(s.t("none"), Cue{Kind: CueError})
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
	if s.confirm {
		s.handleConfirm(k)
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
	case keys.PgUp:
		s.volume(config.StepVol)
	case keys.PgDn:
		s.volume(-config.StepVol)
	case keys.F1:
		s.say(s.t("help"), Cue{Kind: CueInfo})
	case keys.Enter:
		if len(s.imgs) == 0 {
			s.say(s.t("none"), Cue{Kind: CueError})
			return
		}
		s.confirm = true
		s.say(s.confirmText(), Cue{Kind: CueConfirm})
	case keys.Esc:
		s.say(s.t("to_ventoy"), Cue{Kind: CueOK})
		if err := s.act.VentoyMenu(); err != nil {
			s.say(s.t("save_error"), Cue{Kind: CueError})
			return
		}
		s.done = true
	case keys.Rune:
		s.handleRune(k.Rune)
	}
}

func (s *Selector) handleRune(r rune) {
	switch r {
	case '+', '=':
		s.rate(config.StepRate)
		return
	case '-', '_':
		s.rate(-config.StepRate)
		return
	}
	// h, l y r minúsculas son órdenes; con Mayúsculas (Shift+H...) saltan a
	// las imágenes que empiezan con esa letra, como las demás letras.
	switch r {
	case 'r':
		s.readCurrent()
	case 'h', '?':
		s.say(s.t("help"), Cue{Kind: CueInfo})
	case 'l':
		s.setLang(s.cat.Next(s.lang.Code))
		s.act.SaveConfig(s.cfg)
		s.sayThenItem(s.t("language"), CueInfo)
	default:
		s.letter(names.Fold(r))
	}
}

func (s *Selector) handleConfirm(k keys.Key) {
	switch k.Code {
	case keys.Enter:
		img := s.imgs[s.cur]
		s.say(strings.TrimSpace(s.t("booting", "name", img.Name)+" "+s.hint(s.cur)), Cue{Kind: CueOK})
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
		s.say(s.t("none"), Cue{Kind: CueError})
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
		s.say(s.t("none"), Cue{Kind: CueError})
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
