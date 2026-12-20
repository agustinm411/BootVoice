package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/agustinm411/speech-enabled-boot/internal/a11y"
	"github.com/agustinm411/speech-enabled-boot/internal/audio"
	"github.com/agustinm411/speech-enabled-boot/internal/config"
	"github.com/agustinm411/speech-enabled-boot/internal/grubenv"
	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
	"github.com/agustinm411/speech-enabled-boot/internal/images"
	"github.com/agustinm411/speech-enabled-boot/internal/install"
	"github.com/agustinm411/speech-enabled-boot/internal/keys"
	"github.com/agustinm411/speech-enabled-boot/internal/selector"
	"github.com/agustinm411/speech-enabled-boot/internal/speech"
	"github.com/agustinm411/speech-enabled-boot/internal/system"
	"github.com/agustinm411/speech-enabled-boot/internal/ventoyjson"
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
		fmt.Fprintf(l.serial, "SEB: %s\r\n", line)
	}
}

type actions struct {
	root     string
	noReboot bool
	eng      *speech.Engine
	log      *logger
	drives   []system.Drive // otras unidades montadas
	usbImgs  []images.Image // imágenes de la memoria Ventoy
}

// Scan busca las imágenes del disco elegido (ver selector.Actions).
func (a *actions) Scan(key string) []images.Image {
	var out []images.Image
	if key == selector.VentoyDisk || key == selector.AllDisks {
		out = append(out, a.usbImgs...)
	}
	for _, d := range a.drives {
		if key != selector.AllDisks && system.DescribeDisk(d.Disk).Key != key {
			continue
		}
		found, err := images.Scan(d.Mount, images.Options{Other: true, MaxDepth: 4,
			Deadline: time.Now().Add(4 * time.Second)})
		if err != nil {
			a.log.Printf("%s: %v", d.Dev, err)
		}
		a.log.Printf("otra unidad %s (%s, %s): %d imágenes", d.Dev, d.FS, d.UUID, len(found))
		for _, im := range found {
			out = append(out, images.Image{Path: images.DrivePath(d.UUID, im.Path)})
		}
	}
	a.log.Printf("disco elegido: %s, %d imágenes", key, len(out))
	return out
}

// diskList arma la lista de discos para elegir: primero la memoria Ventoy,
// después los discos internos y luego los USB y tarjetas que tengan alguna
// partición legible.
func diskList(usbDev string, drives []system.Drive, log *logger) []selector.Disk {
	var out []selector.Disk
	if usbDev != "" {
		d := system.DescribeDisk(system.DiskOf(usbDev))
		out = append(out, selector.Disk{Key: selector.VentoyDisk, Kind: selector.KindVentoy, Model: d.Model, Size: d.Size})
	}
	seen := map[string]bool{}
	var internal, other []selector.Disk
	for _, dr := range drives {
		if seen[dr.Disk] {
			continue
		}
		seen[dr.Disk] = true
		d := system.DescribeDisk(dr.Disk)
		log.Printf("disco %s: %s, %s, %d bytes, clave %s", d.Name, d.Kind, d.Model, d.Size, d.Key)
		sd := selector.Disk{Key: d.Key, Kind: d.Kind, Model: d.Model, Size: d.Size}
		if d.Kind == selector.KindInternal {
			internal = append(internal, sd)
		} else {
			other = append(other, sd)
		}
	}
	return append(append(out, internal...), other...)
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
	uuid, p, other := images.ParseDrivePath(path)
	if !other {
		return a.request(path)
	}
	for _, d := range a.drives {
		if d.UUID != uuid {
			continue
		}
		st, err := os.Stat(filepath.Join(d.Mount, filepath.FromSlash(p)))
		if err != nil {
			a.log.Printf("%s: %v", path, err)
			return err
		}
		if err := install.SetNextDrive(a.root, uuid, p, images.VentoyType(p), st.Size()); err != nil {
			a.log.Printf("error al escribir grubenv: %v", err)
			return err
		}
		a.log.Printf("pedido one-shot: %s (%s, %d bytes)", path, d.Dev, st.Size())
		return nil
	}
	return fmt.Errorf("no está la unidad %s", uuid)
}
func (a *actions) VentoyMenu() error { return a.request("VENTOY_MENU") }
func (a *actions) SaveConfig(c config.Config) {
	if err := config.Save(filepath.Join(a.root, "speech-enabled-boot.json"), c); err != nil {
		a.log.Printf("no se pudo guardar speech-enabled-boot.json: %v", err)
	}
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	root := fs.String("root", "", "partición de Ventoy ya montada (por defecto se busca y monta)")
	noReboot := fs.Bool("no-reboot", false, "no reiniciar al terminar (pruebas)")
	fs.Parse(args)
	log := newLogger()
	log.Printf("Speech-Enabled Boot %s", version)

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
	mounted, usbDev := "", ""
	if *root == "" {
		*root = defaultMount
		l := cat.Get("es")
		eng.SetVoice(l.Voice)
		usbDev = system.WaitAndMount(*root, time.Second, func(i int) {
			switch {
			case i == 2:
				eng.Say(l.T("searching"), selector.Cue{Kind: selector.CueInfo})
			case i > 0 && i%20 == 0:
				eng.Say(l.T("usb_not_found"), selector.Cue{Kind: selector.CueError})
			}
		})
		mounted = *root
		log.Printf("memoria montada en %s (%s)", *root, usbDev)
	}
	diag.SetRoot(*root)

	// 3. Configuración, idiomas e imágenes.
	cfg, err := config.Load(filepath.Join(*root, "speech-enabled-boot.json"))
	if err != nil {
		log.Printf("speech-enabled-boot.json inválido, se usan valores por defecto: %v", err)
	}
	if cfg.HDMIAudio {
		eng.SetExtra(audio.HDMIOutputs)
	}
	if c, err := i18n.Load(filepath.Join(*root, "speech-enabled-boot", "lang")); err == nil {
		cat = c
	}
	// Si el pedido anterior sigue en grubenv, GRUB no pudo borrarlo (save_env
	// falla en esta memoria) y por seguridad no arrancó la imagen.
	staleNext, grubErr := "", ""
	if env, err := grubenv.Load(filepath.Join(*root, "speech-enabled-boot", "grubenv")); err == nil {
		staleNext = env.Get("bv_next")
		grubErr = env.Get("bv_err")
	}
	if grubErr != "" {
		log.Printf("aviso: el arranque anterior falló: %s", grubErr)
		if err := grubenv.Update(filepath.Join(*root, "speech-enabled-boot", "grubenv"), func(e *grubenv.Env) { e.Set("bv_err", "") }); err != nil {
			log.Printf("no se pudo borrar bv_err: %v", err)
		}
	}
	if staleNext != "" {
		log.Printf("aviso: GRUB no pudo borrar el pedido anterior (%s); se borra desde Linux", staleNext)
		if err := install.SetNext(*root, ""); err != nil {
			log.Printf("no se pudo borrar el pedido: %v", err)
		}
	}
	// Quita las entradas de voz que dejaron versiones anteriores.
	if changed, err := a11y.Cleanup(*root); err != nil {
		log.Printf("no se pudieron quitar las entradas de voz anteriores: %v", err)
	} else if changed {
		log.Printf("entradas de voz anteriores quitadas de ventoy.json")
	}
	vj, err := ventoyjson.Load(filepath.Join(*root, "ventoy", "ventoy.json"))
	if err != nil {
		log.Printf("ventoy.json ilegible: %v", err)
	}
	usbImgs, err := images.Scan(*root, images.Options{
		UEFI:       system.UEFI(),
		SearchRoot: ventoyjson.ControlValue(vj, "VTOY_DEFAULT_SEARCH_ROOT"),
	})
	if err != nil {
		log.Printf("error al buscar imágenes: %v", err)
	}

	// Otras unidades (discos internos, otras memorias), montadas solo para
	// lectura. Solo en UEFI: en BIOS antiguo Ventoy no llega a arrancar una
	// imagen de otro disco (probado en QEMU con Ventoy 1.1.19).
	var drives []system.Drive
	if cfg.OtherDrives && usbDev != "" && system.UEFI() {
		drives = system.MountOthers(usbDev, "/mnt/otras")
	}
	disks := diskList(usbDev, drives, log)

	act := &actions{root: *root, noReboot: *noReboot, eng: eng, log: log, drives: drives, usbImgs: usbImgs}
	sel := selector.New(cat, cfg, usbImgs, ventoyjson.Aliases(vj), eng, act)
	sel.SetDisks(disks)
	if staleNext != "" {
		sel.SetNotice("oneshot_failed")
	} else if grubErr != "" {
		sel.SetNotice("boot_failed")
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
	eng.Close()
	if *noReboot {
		return nil
	}
	restore()
	diag.write() // otra vez: algunos controladores (HDMI) aparecen tarde
	system.UnmountOthers(drives)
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
