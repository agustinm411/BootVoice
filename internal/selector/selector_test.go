package selector

import (
	"errors"
	"strings"
	"testing"

	"github.com/agustinm411/speech-enabled-boot/internal/config"
	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
	"github.com/agustinm411/speech-enabled-boot/internal/images"
	"github.com/agustinm411/speech-enabled-boot/internal/keys"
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
	scanned []string
	found   map[string][]images.Image
}

func (a *fakeAct) Scan(k string) []images.Image { a.scanned = append(a.scanned, k); return a.found[k] }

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
	if s.Done() || !strings.HasPrefix(out.last(), "No se pudo guardar") {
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
	// L alterna entre español e inglés.
	for _, want := range []string{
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
	if !strings.HasPrefix(out.last(), "Usa las flechas arriba") || !strings.HasSuffix(out.last(), "1 de 1, A") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Idle()
	if !strings.HasPrefix(out.last(), "¿Arrancar") {
		t.Fatal(out.last())
	}
}

func TestHelp(t *testing.T) {
	s, out, _ := setup(t, "/a.iso", "/b.iso")
	s.Start()
	s.Handle(ck(keys.Down))
	s.Handle(ck(keys.F1))
	h := out.last()
	if !strings.HasPrefix(h, "Manual de usuario, ") || !strings.Contains(h, "Sección 1 de ") {
		t.Fatal(h)
	}
	sec := s.help
	// Abajo recorre los párrafos y pasa a la sección siguiente; la flecha
	// derecha salta de sección.
	s.Handle(ck(keys.Down))
	want := sec[0].Paragraphs
	if len(want) > 0 && out.last() != want[0] {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Right))
	if !strings.HasPrefix(out.last(), "Sección 2 de ") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Left))
	s.Handle(ck(keys.Left))
	if !strings.HasPrefix(out.last(), "Principio del manual.") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.End))
	s.Handle(ck(keys.Down))
	if !strings.HasPrefix(out.last(), "Fin del manual.") {
		t.Fatal(out.last())
	}
	// Las teclas de la lista no actúan dentro del manual.
	s.Handle(ck(keys.Enter))
	if s.confirm {
		t.Fatal("Enter confirmó dentro del manual")
	}
	// Escape cierra el manual y vuelve a la entrada en que estaba.
	s.Handle(ck(keys.Esc))
	if out.last() != "Manual cerrado. 2 de 2, B" || s.Done() {
		t.Fatal(out.last())
	}
	// H también abre y cierra.
	s.Handle(rk('h'))
	s.Handle(rk('h'))
	if out.last() != "Manual cerrado. 2 de 2, B" {
		t.Fatal(out.last())
	}
}

func TestHelpEveryLanguage(t *testing.T) {
	s, out, _ := setup(t, "/a.iso")
	for i := 0; i < 2; i++ {
		s.Handle(rk('l'))
		s.Handle(ck(keys.F1))
		if len(s.help) < 2 {
			t.Fatalf("%s: manual vacío", s.lang.Code)
		}
		s.Handle(ck(keys.Esc))
	}
	_ = out
}

func diskSetup(t *testing.T, last string) (*Selector, *fakeOut, *fakeAct) {
	c := config.Default()
	c.LocalDisk = false
	c.LastDisk = last
	s, out, act := setupCfg(t, c)
	act.found = map[string][]images.Image{
		VentoyDisk: {{Path: "/iso/alpha.iso"}},
		"S123":     {{Path: images.DrivePath("u1", "/iso/gamma.iso")}},
		AllDisks:   {{Path: "/iso/alpha.iso"}, {Path: images.DrivePath("u1", "/iso/gamma.iso")}},
	}
	s.SetDisks([]Disk{
		{Key: VentoyDisk, Kind: KindVentoy, Model: "SanDisk Ultra", Size: 32_000_000_000},
		{Key: "S123", Kind: KindInternal, Model: "Samsung SSD 970", Size: 512_110_190_592},
	})
	return s, out, act
}

func TestDiskChoice(t *testing.T) {
	s, out, act := diskSetup(t, "")
	s.Start()
	if out.said[0] != "Speech-Enabled Boot, selector hablado de imágenes. ¿En qué disco busco las imágenes? "+
		"Usa las flechas arriba y abajo para elegir y Enter para aceptar. H para el manual. "+
		"1 de 3, Memoria Ventoy, SanDisk Ultra, 32 gigabytes" {
		t.Fatal(out.said[0])
	}
	s.Handle(ck(keys.Down))
	if out.last() != "2 de 3, Disco interno, Samsung SSD 970, 512 gigabytes" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Down))
	if out.last() != "3 de 3, Todos los discos" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Up))
	s.Handle(ck(keys.Enter))
	if act.scanned[0] != "S123" || act.saved[len(act.saved)-1].LastDisk != "S123" {
		t.Fatalf("%v", act.scanned)
	}
	if !strings.HasPrefix(out.last(), "Se encontró una imagen en Disco interno, Samsung SSD 970, 512 gigabytes. Usa") ||
		!strings.Contains(out.last(), "Retroceso para cambiar de disco") || !strings.HasSuffix(out.last(), "1 de 1, Gamma, en otro disco") {
		t.Fatal(out.last())
	}
	// Retroceso vuelve a la pregunta, en el disco elegido.
	s.Handle(ck(keys.Backspace))
	if out.last() != "¿En qué disco busco las imágenes? 2 de 3, Disco interno, Samsung SSD 970, 512 gigabytes" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.End))
	s.Handle(ck(keys.Enter))
	if len(s.Images()) != 2 || !strings.HasPrefix(out.last(), "Se encontraron 2 imágenes. ") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != "/iso/alpha.iso" {
		t.Fatal(act.booted)
	}
}

func TestDiskRemembered(t *testing.T) {
	s, out, _ := diskSetup(t, AllDisks)
	s.Start()
	if !strings.HasSuffix(out.said[0], "3 de 3, Todos los discos") {
		t.Fatal(out.said[0])
	}
	// Una clave que ya no está (otro equipo): se empieza por la memoria.
	s, out, _ = diskSetup(t, "OTRO")
	s.Start()
	if !strings.HasSuffix(out.said[0], "1 de 3, Memoria Ventoy, SanDisk Ultra, 32 gigabytes") {
		t.Fatal(out.said[0])
	}
}

func TestDiskEmpty(t *testing.T) {
	s, out, act := diskSetup(t, "")
	act.found["S123"] = nil
	s.Start()
	s.Handle(ck(keys.Down))
	s.Handle(ck(keys.Enter))
	if !strings.HasPrefix(out.last(), "No se encontraron imágenes en este disco. Pulsa Retroceso") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Backspace))
	s.Handle(ck(keys.Home))
	s.Handle(ck(keys.Enter))
	if !strings.HasSuffix(out.last(), "1 de 1, Alpha") {
		t.Fatal(out.last())
	}
}

func TestOneDisk(t *testing.T) {
	s, out, _ := setup(t, "/iso/alpha.iso")
	s.SetDisks([]Disk{{Key: VentoyDisk, Kind: KindVentoy, Model: "Kingston", Size: 7_800_000_000}})
	s.Start()
	if !strings.Contains(out.said[0], "Se encontró una imagen en Memoria Ventoy, Kingston, 7,8 gigabytes.") {
		t.Fatal(out.said[0])
	}
	s.Handle(ck(keys.Backspace))
	if !strings.HasPrefix(out.last(), "Solo hay un disco") {
		t.Fatal(out.last())
	}
}

func TestLocalDiskEntry(t *testing.T) {
	s, out, act := setupCfg(t, config.Default(), "/iso/alpine-3.20-x86_64.iso", "/iso/win.iso")
	s.Start()
	if !strings.Contains(out.said[0], "Se encontraron 2 imágenes") {
		t.Fatal(out.said[0])
	}
	s.Handle(ck(keys.End))
	if out.last() != "3 de 3, Arrancar desde el disco interno" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if out.last() != "¿Arrancar Arrancar desde el disco interno? Enter para sí, Escape para no." {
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
	if !strings.Contains(out.said[0], "No se encontraron") || !strings.HasSuffix(out.said[0], "1 de 1, Arrancar desde el disco interno") {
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
	if !strings.HasPrefix(out.last(), "Manual de usuario") {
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

func TestOtherDrive(t *testing.T) {
	p := images.DrivePath("01d2a3b4c5d6e7f8", "/Users/ana/Downloads/ubuntu-24.04.1-desktop-amd64.iso")
	s, out, act := setup(t, "/iso/alpha.iso", p)
	s.Start()
	s.Handle(ck(keys.Down))
	if out.last() != "2 de 2, Ubuntu 24.04.1 escritorio, 64 bits, en otro disco" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	s.Handle(ck(keys.Enter))
	if act.booted != p {
		t.Fatal(act.booted)
	}
}

func problemSetup(t *testing.T, imgs ...images.Image) (*Selector, *fakeOut, *fakeAct) {
	cat, err := i18n.Load("")
	if err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	c.LocalDisk = false
	out, act := &fakeOut{}, &fakeAct{}
	return New(cat, c, imgs, nil, out, act), out, act
}

// Por defecto se ocultan las imágenes que no parecen arrancables; F2 las
// muestra, con el aviso después del nombre, y vuelve a ocultarlas.
func TestUnbootableHidden(t *testing.T) {
	s, out, act := problemSetup(t,
		images.Image{Path: "/iso/alpha.iso", Problem: images.Truncated},
		images.Image{Path: "/iso/beta.iso"},
		images.Image{Path: "/iso/datos.iso", Problem: images.NotBootable})
	s.Start()
	if !strings.Contains(out.last(), "Se encontró una imagen. 2 imágenes no parecen arrancables y están ocultas. Pulsa F2 para mostrarlas.") ||
		!strings.HasSuffix(out.last(), "1 de 1, Beta") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.F2))
	if out.last() != "Se muestran también las imágenes que no parecen arrancables. 2 de 3, Beta" {
		t.Fatal(out.last())
	}
	if !act.saved[len(act.saved)-1].ShowUnbootable {
		t.Fatal("no se guardó show_unbootable")
	}
	s.Handle(ck(keys.Up))
	if out.last() != "1 de 3, Alpha, archivo incompleto, puede no arrancar" {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Enter))
	if !strings.HasPrefix(out.last(), "¿Arrancar Alpha, archivo incompleto, puede no arrancar?") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.Esc))
	s.Handle(ck(keys.End))
	if out.last() != "Fin de la lista. 3 de 3, Datos, no es arrancable" && !strings.HasSuffix(out.last(), "3 de 3, Datos, no es arrancable") {
		t.Fatal(out.last())
	}
	// Ocultar desde una imagen con aviso: el cursor va al principio.
	s.Handle(ck(keys.F2))
	if out.last() != "Se ocultan las imágenes que no parecen arrancables. 1 de 1, Beta" {
		t.Fatal(out.last())
	}
	if act.saved[len(act.saved)-1].ShowUnbootable {
		t.Fatal("no se guardó show_unbootable falso")
	}
	s.Handle(rk('l'))
	s.Handle(ck(keys.F2))
	s.Handle(ck(keys.Home))
	if out.last() != "Top of the list. 1 of 3, Alpha, incomplete file, may not start" && !strings.HasSuffix(out.last(), "1 of 3, Alpha, incomplete file, may not start") {
		t.Fatal(out.last())
	}
}

// Activado en la configuración, se muestran desde el principio.
func TestUnbootableShownByConfig(t *testing.T) {
	cat, _ := i18n.Load("")
	c := config.Default()
	c.LocalDisk, c.ShowUnbootable = false, true
	out := &fakeOut{}
	s := New(cat, c, []images.Image{{Path: "/iso/alpha.iso", Problem: images.Unknown}}, nil, out, &fakeAct{})
	s.Start()
	if !strings.HasSuffix(out.last(), "1 de 1, Alpha, formato no reconocido, puede estar dañado") || strings.Contains(out.last(), "ocult") {
		t.Fatal(out.last())
	}
}

// Si todas tienen aviso, se dice que no hay imágenes arrancables y cómo verlas.
func TestOnlyUnbootable(t *testing.T) {
	s, out, _ := problemSetup(t, images.Image{Path: "/iso/alpha.iso", Problem: images.Unknown})
	s.Start()
	if !strings.Contains(out.last(), "No se encontraron imágenes que parezcan arrancables. Una imagen no parece arrancable y está oculta. Pulsa F2 para mostrarla.") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.F2))
	if out.last() != "Se muestran también las imágenes que no parecen arrancables. 1 de 1, Alpha, formato no reconocido, puede estar dañado" {
		t.Fatal(out.last())
	}
}

// Sin imágenes con aviso, F2 solo lo dice.
func TestNoUnbootable(t *testing.T) {
	s, out, act := problemSetup(t, images.Image{Path: "/iso/beta.iso"})
	s.Start()
	if strings.Contains(out.last(), "ocult") {
		t.Fatal(out.last())
	}
	s.Handle(ck(keys.F2))
	if out.last() != "Todas las imágenes parecen arrancables. 1 de 1, Beta" || len(act.saved) != 0 {
		t.Fatal(out.last(), act.saved)
	}
}
