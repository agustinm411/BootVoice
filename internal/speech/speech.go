// Package speech habla con espeak-ng (a través de aplay) y, si no hay audio,
// usa pitidos del altavoz interno del PC para no dejar nunca al usuario en silencio.
package speech

import (
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/agustinm411/speech-enabled-boot/internal/selector"
)

// Engine implementa selector.Output.
type Engine struct {
	mu       sync.Mutex
	voice    string
	rate     int
	volume   int
	device   string          // dispositivo ALSA, vacío = sin audio
	extra    func() []string // salidas adicionales (HDMI con monitor), puede ser nil
	vol      func(int)
	beep     *Beeper
	main     *player
	extras   map[string]*player
	cur      *utterance
	failures int
	Log      func(format string, args ...any)
}

type utterance struct {
	espeak *exec.Cmd
	done   chan struct{}
	killed bool
}

// espeakCommand arma el espeak-ng de una frase. Variable para las pruebas.
var espeakCommand = func(voice string, rate int, text string) *exec.Cmd {
	return exec.Command("espeak-ng", "-m", "-v", voice, "-s", strconv.Itoa(rate), "--stdout", Markup(text, voice))
}

// New crea el motor. device es el dispositivo ALSA ("" si no hay tarjeta);
// setVolume regula el mezclador (puede ser nil).
func New(device string, setVolume func(int), beep *Beeper) *Engine {
	return &Engine{device: device, vol: setVolume, beep: beep, rate: 160, volume: 80, voice: "es-419",
		extras: map[string]*player{}, Log: func(string, ...any) {}}
}

// SetDevice cambia el dispositivo ALSA (cuando la tarjeta aparece tarde).
func (e *Engine) SetDevice(device string, setVolume func(int)) {
	e.Stop()
	e.mu.Lock()
	old := e.main
	if device != e.device {
		e.main = nil
	} else {
		old = nil
	}
	e.device, e.vol, e.failures = device, setVolume, 0
	vol := e.volume
	e.mu.Unlock()
	if old != nil {
		old.close()
	}
	if setVolume != nil && vol > 0 {
		setVolume(vol)
	}
}

// SetExtra fija la función que da las salidas adicionales (por ejemplo HDMI
// con un monitor conectado). Se consulta en cada frase: los monitores pueden
// aparecer tarde. Esas salidas no tienen mezclador: el volumen se aplica a
// las muestras.
func (e *Engine) SetExtra(f func() []string) { e.mu.Lock(); e.extra = f; e.mu.Unlock() }

func (e *Engine) SetVoice(v string) { e.mu.Lock(); e.voice = v; e.mu.Unlock() }
func (e *Engine) SetRate(r int)     { e.mu.Lock(); e.rate = r; e.mu.Unlock() }
func (e *Engine) SetVolume(p int) {
	e.mu.Lock()
	e.volume = p
	vol := e.vol
	for _, x := range e.extras {
		x.setGain(p)
	}
	e.mu.Unlock()
	if vol != nil {
		vol(p)
	}
}

// AudioOK indica si la voz está disponible.
func (e *Engine) AudioOK() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.device != "" && e.failures < 2
}

// mainPlayer da la salida principal, abriéndola si hace falta.
func (e *Engine) mainPlayer() (*player, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.main != nil && e.main.alive() {
		return e.main, nil
	}
	if e.main != nil {
		e.Log("la salida %s se cerró (%v); se abre de nuevo", e.main.dev, e.main.exitErr())
		go e.main.close()
		e.main = nil
	}
	p, err := startPlayer(e.device, false, 100)
	if err != nil {
		return nil, err
	}
	e.main = p
	return p, nil
}

// extraPlayers abre las salidas adicionales nuevas y cierra las que ya no están.
func (e *Engine) extraPlayers() []*player {
	e.mu.Lock()
	f, dev, gain := e.extra, e.device, e.volume
	e.mu.Unlock()
	want := map[string]bool{}
	if f != nil {
		for _, d := range f() {
			if d != dev {
				want[d] = true
			}
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []*player
	for d, x := range e.extras {
		if !want[d] || !x.alive() {
			go x.close()
			delete(e.extras, d)
		}
	}
	for d := range want {
		x, ok := e.extras[d]
		if !ok {
			var err error
			if x, err = startPlayer(d, true, gain); err != nil {
				continue
			}
			e.extras[d] = x
			e.Log("salida adicional: %s", d)
		}
		out = append(out, x)
	}
	return out
}

// Say interrumpe lo que se esté diciendo y dice text. Si no hay audio, pita.
func (e *Engine) Say(text string, cue selector.Cue) {
	e.Stop()
	e.Log("decir: %s", text)
	if !e.AudioOK() {
		e.beep.Cue(cue)
		return
	}
	main, err := e.mainPlayer()
	if err != nil {
		e.fail(cue, err)
		return
	}
	extras := e.extraPlayers()
	e.mu.Lock()
	es := espeakCommand(e.voice, e.rate, text)
	e.mu.Unlock()
	out, err := es.StdoutPipe()
	if err != nil {
		e.fail(cue, err)
		return
	}
	if err := es.Start(); err != nil {
		e.fail(cue, err)
		return
	}
	mainDone := main.begin()
	for _, x := range extras {
		x.begin()
	}
	u := &utterance{espeak: es, done: make(chan struct{})}
	e.mu.Lock()
	e.cur = u
	e.mu.Unlock()
	go func() {
		skip := wavHeader
		buf := make([]byte, 8192)
		for {
			n, rerr := out.Read(buf)
			b := buf[:n]
			if skip > 0 {
				k := min(skip, len(b))
				skip -= k
				b = b[k:]
			}
			if len(b) > 0 {
				main.push(b)
				for _, x := range extras {
					x.push(b)
				}
			}
			if rerr != nil {
				break
			}
		}
		errE := es.Wait()
		main.end()
		for _, x := range extras {
			x.end()
		}
		<-mainDone
		e.mu.Lock()
		killed := u.killed
		if e.cur == u {
			e.cur = nil
		}
		e.mu.Unlock()
		if !killed {
			if errE != nil || !main.alive() {
				e.Log("fallo de voz: espeak=%v aplay=%v", errE, main.exitErr())
				e.fail(cue, nil)
			} else {
				e.mu.Lock()
				e.failures = 0
				e.mu.Unlock()
			}
		}
		close(u.done)
	}()
}

func (e *Engine) fail(cue selector.Cue, err error) {
	if err != nil {
		e.Log("fallo de voz: %v", err)
	}
	e.mu.Lock()
	e.failures++
	e.mu.Unlock()
	e.beep.Cue(cue)
}

// Stop corta la frase en curso.
func (e *Engine) Stop() {
	e.mu.Lock()
	u := e.cur
	e.cur = nil
	if u != nil {
		u.killed = true
	}
	players := []*player{}
	if e.main != nil {
		players = append(players, e.main)
	}
	for _, x := range e.extras {
		players = append(players, x)
	}
	e.mu.Unlock()
	if u == nil {
		return
	}
	if u.espeak.Process != nil {
		u.espeak.Process.Signal(syscall.SIGKILL)
	}
	for _, p := range players {
		p.flush()
	}
	<-u.done
}

// Wait espera a que termine la frase en curso (como máximo d).
func (e *Engine) Wait(d time.Duration) {
	e.mu.Lock()
	u := e.cur
	e.mu.Unlock()
	if u == nil {
		e.beep.Wait(d)
		return
	}
	select {
	case <-u.done:
	case <-time.After(d):
	}
}

// Close cierra las salidas de sonido.
func (e *Engine) Close() {
	e.Stop()
	e.mu.Lock()
	ps := []*player{}
	if e.main != nil {
		ps = append(ps, e.main)
	}
	for d, x := range e.extras {
		ps = append(ps, x)
		delete(e.extras, d)
	}
	e.main = nil
	e.mu.Unlock()
	for _, p := range ps {
		p.close()
	}
}

// Tone reproduce un tono por ALSA (pitido inicial de "audio listo"). Da error
// si la salida no funciona.
func (e *Engine) Tone(freq float64, d time.Duration) error {
	e.mu.Lock()
	dev := e.device
	e.mu.Unlock()
	if dev == "" {
		return os.ErrNotExist
	}
	e.Stop()
	n := int(float64(sampleRate) * d.Seconds())
	buf := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		env := 1.0
		if fade := sampleRate / 100; i < fade {
			env = float64(i) / float64(fade)
		} else if i > n-fade {
			env = float64(n-i) / float64(fade)
		}
		v := int16(0.5 * env * 32767 * math.Sin(2*math.Pi*freq*float64(i)/sampleRate))
		binary.LittleEndian.PutUint16(buf[2*i:], uint16(v))
	}
	main, err := e.mainPlayer()
	if err != nil {
		return err
	}
	done := main.begin()
	main.push(buf)
	main.end()
	for _, x := range e.extraPlayers() {
		x.begin()
		x.push(buf)
		x.end()
	}
	select {
	case <-done:
	case <-time.After(d + 3*time.Second):
	}
	if !main.alive() {
		if err := main.exitErr(); err != nil {
			return err
		}
		return os.ErrClosed
	}
	return nil
}

// wavHeader es el tamaño de la cabecera WAV que escribe espeak-ng --stdout.
const wavHeader = 44

// ProductName es el nombre del programa, que se dice siempre con la voz
// inglesa (con la voz de otro idioma se deforma).
const ProductName = "Speech-Enabled Boot"

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

// Markup convierte text en SSML para espeak-ng (-m): escapa los caracteres
// especiales de XML y, si la voz no es inglesa, marca el nombre del programa
// para que se diga con la voz inglesa. El resto del texto se marca con la voz
// original: sin eso, espeak-ng 1.51 no vuelve a la voz española después del
// nombre (sí a la portuguesa y la francesa).
func Markup(text, voice string) string {
	lang, _, _ := strings.Cut(voice, "+")
	if strings.HasPrefix(lang, "en") || !strings.Contains(text, ProductName) {
		return "<speak>" + xmlEscaper.Replace(text) + "</speak>"
	}
	var b strings.Builder
	b.WriteString("<speak>")
	for i, part := range strings.Split(text, ProductName) {
		if i > 0 {
			b.WriteString(`<voice xml:lang="en-us">` + ProductName + `</voice>`)
		}
		if part != "" {
			b.WriteString(`<voice xml:lang="` + xmlEscaper.Replace(lang) + `">` + xmlEscaper.Replace(part) + `</voice>`)
		}
	}
	b.WriteString("</speak>")
	return b.String()
}
