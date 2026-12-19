package selector

import (
	"errors"
	"strings"
	"testing"

	"github.com/agustinm411/bootvoice/internal/config"
	"github.com/agustinm411/bootvoice/internal/i18n"
	"github.com/agustinm411/bootvoice/internal/images"
	"github.com/agustinm411/bootvoice/internal/keys"
)

type fakeOut struct {
	said   []string
	cues   []Cue
	voice  string
	rate   int
	volume int
}

func (f *fakeOut) Say(t string, c Cue) { f.said = append(f.said, t); f.cues = append(f.cues, c) }
func (f *fakeOut) SetVoice(v string)   { f.voice = v }
func (f *fakeOut) SetRate(r int)       { f.rate = r }
func (f *fakeOut) SetVolume(p int)     { f.volume = p }
func (f *fakeOut) last() string        { return f.said[len(f.said)-1] }

type fakeAct struct {
	booted  string
	ventoy  bool
	saved   []config.Config
	bootErr error
}

func (a *fakeAct) Boot(p string) error        { a.booted = p; return a.bootErr }
func (a *fakeAct) VentoyMenu() error          { a.ventoy = true; return nil }
func (a *fakeAct) SaveConfig(c config.Config) { a.saved = append(a.saved, c) }

func rk(r rune) keys.Key      { return keys.Key{Code: keys.Rune, Rune: r} }
func ck(c keys.Code) keys.Key { return keys.Key{Code: c} }

// setup crea un selector sin la entrada del disco local (ver setupLocal).
func setup(t *testing.T, paths ...string) (*Selector, *fakeOut, *fakeAct) {
	c := config.Default()
	c.LocalDisk = false
	return setupCfg(t, c, paths...)
}

func setupCfg(t *testing.T, c config.Config, paths ...string) (*Selector, *fakeOut, *fakeAct) {
	cat, err := i18n.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var imgs []images.Image
	for _, p := range paths {
		imgs = append(imgs, images.Image{Path: p})
	}
	out, act := &fakeOut{}, &fakeAct{}
	s := New(cat, c, imgs, map[string]string{"/iso/win.iso": "Windows de casa"}, out, act)
	return s, out, act
}

func TestStartAndNavigate(t *testing.T) {
	s, out, _ := setup(t, "/iso/alpine-3.20-x86_64.iso", "/iso/ubuntu-24.04.1-desktop-amd64.iso", "/iso/win.iso")
	s.Start()
	if len(out.said) != 1 || !strings.Contains(out.said[0], "Se encontraron 3 imágenes") ||
		!strings.HasSuffix(out.said[0], "Escape para el menú de Ventoy. 1 de 3, Alpine 3.20, 64 bits") {
		t.Fatal(out.said)
	}
	if out.voice != "es-419" {
		t.Fatal(out.voice)
	}
	s.Handle(ck(keys.Down))
	if out.last() != "2 de 3, Ubuntu 24.04.1 escritorio, 64 bits" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Down))
	if out.last() != "3 de 3, Windows de casa" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Down)) // fin
	if out.last() != "Fin de la lista. 3 de 3, Windows de casa" {
		t.Fatal(out.last())
	}
	if c := out.cues[len(out.cues)-1]; c.Kind != CueEdge {
		t.Fatalf("%+v", c)
	}
	s.Handle(rk('a'))
	if out.last() != "1 de 3, Alpine 3.20, 64 bits" {
		t.Fatal(out.last())
	}
	s.Handle(rk('z'))
	if out.last() != "Ninguna imagen empieza con Z." {
		t.Fatal(out.last())
	}
	s.Handle(rk('r'))
	if out.last() != "1 de 3, Alpine 3.20, 64 bits" {
		t.Fatal(out.last())
	}
	if c := out.cues[len(out.cues)-1]; c.Kind != CueItem || c.Pos != 1 || c.Total != 3 {
		t.Fatalf("%+v", c)
	}
}

func TestConfirmBoot(t *testing.T) {
	s, out, act := setup(t, "/a.iso", "/b.iso")
	s.Start()
	s.Handle(ck(keys.Down))
	s.Handle(ck(keys.Enter))
	if out.last() != "¿Arrancar B? Enter para sí, Escape para no." {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Esc))
	if act.ventoy || act.booted != "" || s.Done() {
		t.Fatal("Escape en confirmación no debe arrancar nada")
	}
	if out.last() != "Cancelado. 2 de 2, B" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != "/b.iso" || !s.Done() {
		t.Fatalf("%q", act.booted)
	}
}

func TestBootErrorStays(t *testing.T) {
	s, out, act := setup(t, "/a.iso")
	act.bootErr = errors.New("disco")
	s.Start()
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if s.Done() || !strings.HasPrefix(out.last(), "Error") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Down)) // sigue funcionando
}

func TestEscVentoy(t *testing.T) {
	s, _, act := setup(t, "/a.iso")
	s.Start()
	s.Handle(ck(keys.Esc))
	if !act.ventoy || !s.Done() {
		t.Fatal("no pidió el menú de Ventoy")
	}
}

func TestLanguageRateVolume(t *testing.T) {
	s, out, act := setup(t, "/iso/ubuntu-24.04-desktop-amd64.iso")
	s.Start()
	// L recorre los idiomas en orden alfabético de código: es, fr, pt, en.
	for _, want := range []string{
		"Langue : français. 1 sur 1, Ubuntu 24.04 bureau, 64 bits",
		"Idioma: português. 1 de 1, Ubuntu 24.04 desktop, 64 bits",
		"Language: English. 1 of 1, Ubuntu 24.04 desktop, 64 bit",
	} {
		s.Handle(rk('l'))
		if out.last() != want {
			t.Fatal(out.last())
		}
	}
	if out.voice != "en-us" || act.saved[len(act.saved)-1].Language != "en" {
		t.Fatal("voz/idioma no guardado")
	}
	s.Handle(rk('+'))
	if out.rate != 180 || out.last() != "Rate 180." {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.PgDn))
	if out.volume != 70 || out.last() != "Volume 70 percent." || act.saved[len(act.saved)-1].Volume != 70 {
		t.Fatal(out.last())
	}
	for i := 0; i < 20; i++ {
		s.Handle(ck(keys.PgUp))
	}
	if out.volume != config.MaxVol {
		t.Fatal(out.volume)
	}
}

func TestEmptyList(t *testing.T) {
	s, out, act := setup(t)
	s.Start()
	if !strings.Contains(out.said[0], "No se encontraron") {
		t.Fatal(out.said[0])
	}
	s.Handle(ck(keys.Down))
	s.Handle(ck(keys.Enter))
	s.Handle(rk('a'))
	if act.booted != "" {
		t.Fatal("arrancó algo")
	}
	s.Idle()
	if !strings.Contains(out.last(), "No se encontraron") {
		t.Fatal(out.last())
	}
}

func TestIdleRepeats(t *testing.T) {
	s, out, _ := setup(t, "/a.iso")
	s.Start()
	s.Idle()
	if !strings.HasPrefix(out.last(), "Use flechas arriba") || !strings.HasSuffix(out.last(), "1 de 1, A") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Idle()
	if !strings.HasPrefix(out.last(), "¿Arrancar") {
		t.Fatal(out.last())
	}
}

func TestHelp(t *testing.T) {
	s, out, _ := setup(t, "/a.iso")
	s.Handle(ck(keys.F1))
	h := out.last()
	s.Handle(rk('h'))
	if out.last() != h || !strings.HasPrefix(h, "Ayuda.") {
		t.Fatal(h)
	}
}

func TestTargetAccessibility(t *testing.T) {
	s, out, act := setup(t, "/iso/ubuntu-24.04.1-desktop-amd64.iso", "/iso/win.iso", "/iso/otra.iso")
	calls := 0
	s.SetDescriber(func(p string) (bool, string) {
		calls++
		switch p {
		case "/iso/ubuntu-24.04.1-desktop-amd64.iso":
			return true, ""
		case "/iso/win.iso":
			return false, "hint_narrator"
		}
		return false, ""
	})
	s.Start()
	if !strings.HasSuffix(out.last(), "1 de 3, Ubuntu 24.04.1 escritorio, 64 bits, arranca con voz") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if out.last() != "¿Arrancar Ubuntu 24.04.1 escritorio, 64 bits, arranca con voz? Enter para sí, Escape para no." {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Esc))
	s.Handle(ck(keys.Down))
	if out.last() != "2 de 3, Windows de casa" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if out.last() != "Para activar el Narrador, pulse Control, Windows y Enter. ¿Arrancar Windows de casa? Enter para sí, Escape para no." {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if act.booted != "/iso/win.iso" || out.last() != "Arrancando Windows de casa. Reiniciando. Para activar el Narrador, pulse Control, Windows y Enter." {
		t.Fatal(act.booted, out.last())
	}
	if calls != 2 {
		t.Errorf("se consultó %d veces (debía guardarse el resultado)", calls)
	}
}

func TestLocalDiskEntry(t *testing.T) {
	s, out, act := setupCfg(t, config.Default(), "/iso/alpine-3.20-x86_64.iso", "/iso/win.iso")
	s.Start()
	if !strings.Contains(out.said[0], "Se encontraron 2 imágenes") {
		t.Fatal(out.said[0])
	}
	s.Handle(ck(keys.End))
	if out.last() != "3 de 3, Disco interno del equipo" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if out.last() != "¿Arrancar Disco interno del equipo? Enter para sí, Escape para no." {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if act.booted != LocalDisk || !s.Done() {
		t.Fatal(act.booted)
	}
	if len(s.Images()) != 3 {
		t.Fatal(len(s.Images()))
	}
}

func TestLocalDiskOnlyEntry(t *testing.T) {
	s, out, act := setupCfg(t, config.Default())
	s.Start()
	if !strings.Contains(out.said[0], "No se encontraron") || !strings.HasSuffix(out.said[0], "1 de 1, Disco interno del equipo") {
		t.Fatal(out.said[0])
	}
	s.Idle()
	if !strings.HasPrefix(out.last(), "No se encontraron") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != LocalDisk {
		t.Fatal(act.booted)
	}
}

func TestShiftLetters(t *testing.T) {
	s, out, _ := setup(t, "/iso/arch.iso", "/iso/haiku.iso", "/iso/linuxmint.iso", "/iso/rocky.iso")
	s.Start()
	s.Handle(rk('H'))
	if out.last() != "2 de 4, Haiku" {
		t.Fatal(out.last())
	}
	s.Handle(rk('L'))
	if out.last() != "3 de 4, Linux Mint" {
		t.Fatal(out.last())
	}
	s.Handle(rk('R'))
	if out.last() != "4 de 4, Rocky" {
		t.Fatal(out.last())
	}
	// En minúscula siguen siendo órdenes.
	s.Handle(rk('r'))
	if out.last() != "4 de 4, Rocky" {
		t.Fatal(out.last())
	}
	s.Handle(rk('h'))
	if !strings.HasPrefix(out.last(), "Ayuda.") {
		t.Fatal(out.last())
	}
}

func TestNotice(t *testing.T) {
	s, out, _ := setup(t, "/a.iso")
	s.SetNotice("oneshot_failed")
	s.Start()
	if !strings.HasPrefix(out.said[0], "Atención: no se pudo arrancar") || !strings.HasSuffix(out.said[0], "1 de 1, A") {
		t.Fatal(out.said[0])
	}
}

func TestRememberLast(t *testing.T) {
	paths := []string{"/iso/a.iso", "/iso/b.iso", "/iso/c.iso"}
	c := config.Default()
	c.LocalDisk = false
	c.LastImage = "/iso/b.iso"
	s, out, act := setupCfg(t, c, paths...)
	s.Start()
	if !strings.HasSuffix(out.last(), "2 de 3, B") {
		t.Fatal(out.last())
	}
	// Elegir otra: se guarda antes del pedido de arranque.
	s.Handle(ck(keys.Down))
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != "/iso/c.iso" || len(act.saved) != 1 || act.saved[0].LastImage != "/iso/c.iso" {
		t.Fatalf("%q %+v", act.booted, act.saved)
	}

	// La misma de antes: no hace falta guardar.
	s, _, act = setupCfg(t, c, paths...)
	s.Start()
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != "/iso/b.iso" || len(act.saved) != 0 {
		t.Fatalf("%q %+v", act.booted, act.saved)
	}

	// Una imagen que ya no está: empieza por la primera.
	c.LastImage = "/iso/borrada.iso"
	s, out, _ = setupCfg(t, c, paths...)
	s.Start()
	if !strings.HasSuffix(out.last(), "1 de 3, A") {
		t.Fatal(out.last())
	}

	// Desactivado: empieza por la primera y no guarda.
	c.RememberLast, c.LastImage = false, "/iso/b.iso"
	s, out, act = setupCfg(t, c, paths...)
	s.Start()
	if !strings.HasSuffix(out.last(), "1 de 3, A") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != "/iso/a.iso" || len(act.saved) != 0 {
		t.Fatalf("%q %+v", act.booted, act.saved)
	}
}
