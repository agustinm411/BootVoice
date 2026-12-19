package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/agustinm411/bootvoice/internal/a11y"
	"github.com/agustinm411/bootvoice/internal/audio"
	"github.com/agustinm411/bootvoice/internal/config"
	"github.com/agustinm411/bootvoice/internal/grubenv"
	"github.com/agustinm411/bootvoice/internal/i18n"
	"github.com/agustinm411/bootvoice/internal/images"
	"github.com/agustinm411/bootvoice/internal/install"
	"github.com/agustinm411/bootvoice/internal/keys"
	"github.com/agustinm411/bootvoice/internal/selector"
	"github.com/agustinm411/bootvoice/internal/speech"
	"github.com/agustinm411/bootvoice/internal/system"
	"github.com/agustinm411/bootvoice/internal/ventoyjson"
)

const defaultMount = "/mnt/ventoy"

// logger escribe en la pantalla (para personas videntes que ayuden) y en el
// puerto serie (registro y pruebas automáticas).
type logger struct{ serial *os.File }

func newLogger() *logger {
	l := &logger{}
	if f, err := os.OpenFile("/dev/ttyS0", os.O_WRONLY|unix.O_NOCTTY|unix.O_NONBLOCK, 0); err == nil {
		l.serial = f
	}
	return l
}

func (l *logger) Printf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	fmt.Fprintf(os.Stdout, "%s\r\n", line)
	if l.serial != nil {
		fmt.Fprintf(l.serial, "BOOTVOICE: %s\r\n", line)
	}
}

type actions struct {
	root     string
	noReboot bool
	eng      *speech.Engine
	log      *logger
	// Accesibilidad de la imagen destino.
	target bool
	rules  []*a11y.Rule
	mode   string
	cat    *i18n.Catalog
	lang   string // idioma actual del selector
}

func (a *actions) request(target string) error {
	if err := install.SetNext(a.root, target); err != nil {
		a.log.Printf("error al escribir grubenv: %v", err)
		return err
	}
	a.log.Printf("pedido one-shot: %s", target)
	return nil
}

func (a *actions) Boot(path string) error {
	if a.target && path != selector.LocalDisk {
		prepareA11y(a.root, a.rules, path, a.mode, vars(a.cat, a.lang), a.log.Printf)
	}
	return a.request(path)
}
func (a *actions) VentoyMenu() error { return a.request("VENTOY_MENU") }
func (a *actions) SaveConfig(c config.Config) {
	a.lang = c.Language
	if err := config.Save(filepath.Join(a.root, "bootvoice.json"), c); err != nil {
		a.log.Printf("no se pudo guardar bootvoice.json: %v", err)
	}
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	root := fs.String("root", "", "partición de Ventoy ya montada (por defecto se busca y monta)")
	noReboot := fs.Bool("no-reboot", false, "no reiniciar al terminar (pruebas)")
	fs.Parse(args)
	log := newLogger()
	log.Printf("Bootvoice %s", version)

	// 1. Pitido inmediato y audio.
	beeper := speech.NewBeeper()
	beeper.Start()
	// Los controladores de sonido pueden tardar unos segundos en aparecer.
	eng := speech.New("", nil, beeper)
	eng.Log = log.Printf
	diag := &diagLog{}
	initAudio := func() bool {
		dev, err := audio.Init(config.Default().Volume)
		if err != nil {
			return false
		}
		for _, l := range dev.Log {
			log.Printf("%s", l)
		}
		eng.SetDevice(dev.ALSA(), dev.SetVolume)
		err = eng.Tone(880, 200*time.Millisecond)
		if err != nil && dev.UCM() {
			log.Printf("tono inicial falló con %s: %v", dev.ALSA(), err)
			dev.DropUCM()
			eng.SetDevice(dev.ALSA(), dev.SetVolume)
			err = eng.Tone(880, 200*time.Millisecond)
		}
		if err != nil {
			log.Printf("tono inicial falló: %v", err)
		}
		log.Printf("audio: %s (%s)", dev.ALSA(), dev.Name)
		diag.SetAudio(dev, err)
		return true
	}
	ok := false
	for i := 0; i < 16 && !ok; i++ {
		if ok = initAudio(); !ok {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if !ok {
		log.Printf("sin audio por ahora, se usan pitidos; se sigue buscando una tarjeta")
		go func() {
			for i := 0; i < 30; i++ {
				time.Sleep(2 * time.Second)
				if initAudio() {
					return
				}
			}
		}()
	}

	// 2. Memoria USB.
	cat, err := i18n.Load("")
	if err != nil {
		return err
	}
	mounted := ""
	if *root == "" {
		*root = defaultMount
		l := cat.Get("es")
		eng.SetVoice(l.Voice)
		system.WaitAndMount(*root, time.Second, func(i int) {
			switch {
			case i == 2:
				eng.Say(l.T("searching"), selector.Cue{Kind: selector.CueInfo})
			case i > 0 && i%20 == 0:
				eng.Say(l.T("usb_not_found"), selector.Cue{Kind: selector.CueError})
			}
		})
		mounted = *root
		log.Printf("memoria montada en %s", *root)
	}
	diag.SetRoot(*root)

	// 3. Configuración, idiomas e imágenes.
	cfg, err := config.Load(filepath.Join(*root, "bootvoice.json"))
	if err != nil {
		log.Printf("bootvoice.json inválido, se usan valores por defecto: %v", err)
	}
	if c, err := i18n.Load(filepath.Join(*root, "bootvoice", "lang")); err == nil {
		cat = c
	}
	// Si el pedido anterior sigue en grubenv, GRUB no pudo borrarlo (save_env
	// falla en esta memoria) y por seguridad no arrancó la imagen.
	staleNext := ""
	if env, err := grubenv.Load(filepath.Join(*root, "bootvoice", "grubenv")); err == nil {
		staleNext = env.Get("bv_next")
	}
	if staleNext != "" {
		log.Printf("aviso: GRUB no pudo borrar el pedido anterior (%s); se borra desde Linux", staleNext)
		if err := install.SetNext(*root, ""); err != nil {
			log.Printf("no se pudo borrar el pedido: %v", err)
		}
	}
	// Quita las entradas de voz del arranque anterior (one-shot).
	if changed, err := a11y.Cleanup(*root); err != nil {
		log.Printf("a11y: no se pudieron quitar las entradas anteriores: %v", err)
	} else if changed {
		log.Printf("a11y: entradas anteriores quitadas de ventoy.json")
	}
	mode := a11y.Legacy
	if system.UEFI() {
		mode = a11y.UEFI
	}
	rules, rerrs := a11y.LoadRules(rulesDir(*root))
	for _, e := range rerrs {
		log.Printf("a11y: regla ignorada: %v", e)
	}
	vj, err := ventoyjson.Load(filepath.Join(*root, "ventoy", "ventoy.json"))
	if err != nil {
		log.Printf("ventoy.json ilegible: %v", err)
	}
	imgs, err := images.Scan(*root, images.Options{
		UEFI:       system.UEFI(),
		SearchRoot: ventoyjson.ControlValue(vj, "VTOY_DEFAULT_SEARCH_ROOT"),
	})
	if err != nil {
		log.Printf("error al buscar imágenes: %v", err)
	}

	act := &actions{root: *root, noReboot: *noReboot, eng: eng, log: log,
		target: cfg.TargetAccessibility, rules: rules, mode: mode, cat: cat, lang: cfg.Language}
	sel := selector.New(cat, cfg, imgs, ventoyjson.Aliases(vj), eng, act)
	if cfg.TargetAccessibility {
		sel.SetDescriber(func(p string) (bool, string) {
			_, st, err := inspect(*root, rules, p, mode, vars(cat, act.lang))
			if err != nil {
				log.Printf("a11y: %s: %v", p, err)
			}
			return st.Speech, st.Hint
		})
	}
	if staleNext != "" {
		sel.SetNotice("oneshot_failed")
	}
	for i, im := range sel.Images() {
		log.Printf("%d. %s  [%s]", i+1, im.Name, im.Path)
	}
	sel.Start()

	// 4. Bucle de teclado.
	restore := rawMode(int(os.Stdin.Fd()))
	defer restore()
	chunks := make(chan []byte)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				b := make([]byte, n)
				copy(b, buf[:n])
				chunks <- b
			}
			if err != nil {
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()
	var parser keys.Parser
	idleEvery := time.Duration(cfg.IdleRepeat) * time.Second
	idle := newTimer(idleEvery)
	escWait := newTimer(0)
	for !sel.Done() {
		select {
		case b := <-chunks:
			for _, k := range parser.Feed(b) {
				sel.Handle(k)
			}
			if parser.Pending() {
				escWait.Reset(80 * time.Millisecond)
			}
			idle.Reset(idleEvery)
		case <-escWait.C():
			for _, k := range parser.Timeout() {
				sel.Handle(k)
			}
		case <-idle.C():
			sel.Idle()
			idle.Reset(idleEvery)
		}
	}

	// 5. Reinicio.
	eng.Wait(10 * time.Second)
	if *noReboot {
		return nil
	}
	restore()
	bootNext(log.Printf)
	log.Printf("reiniciando")
	return system.Reboot(mounted)
}

// timer es un temporizador que se puede desactivar (d == 0).
type timer struct{ t *time.Timer }

func newTimer(d time.Duration) *timer {
	t := &timer{t: time.NewTimer(time.Hour)}
	t.t.Stop()
	t.Reset(d)
	return t
}

func (t *timer) Reset(d time.Duration) {
	if !t.t.Stop() {
		select {
		case <-t.t.C:
		default:
		}
	}
	if d > 0 {
		t.t.Reset(d)
	}
}

func (t *timer) C() <-chan time.Time { return t.t.C }

// rawMode pone la terminal en modo crudo (sin eco, sin líneas, sin Ctrl+C).
func rawMode(fd int) func() {
	old, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return func() {}
	}
	t := *old
	t.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG | unix.IEXTEN
	t.Iflag &^= unix.ICRNL | unix.IXON
	t.Cc[unix.VMIN] = 1
	t.Cc[unix.VTIME] = 0
	unix.IoctlSetTermios(fd, unix.TCSETS, &t)
	return func() { unix.IoctlSetTermios(fd, unix.TCSETS, old) }
}

// bootNext hace que el reinicio vuelva a la memoria aunque se haya elegido
// con el menú de arranque del equipo (solo UEFI).
func bootNext(logf func(string, ...any)) {
	if n, err := system.BootNextCurrent(); err != nil {
		logf("BootNext: %v", err)
	} else if n != 0 {
		logf("BootNext = Boot%04X", n)
	}
}
