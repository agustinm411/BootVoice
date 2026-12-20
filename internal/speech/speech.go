// Package speech habla con espeak-ng (a través de aplay) y, si no hay audio,
// usa pitidos del altavoz interno del PC para no dejar nunca al usuario en silencio.
package speech

import (
	"encoding/binary"
	"io"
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
	cur      *utterance
	failures int
	Log      func(format string, args ...any)
}

type utterance struct {
	espeak, aplay *exec.Cmd
	extras        []*exec.Cmd
	done          chan struct{}
	killed        bool
}

// New crea el motor. device es el dispositivo ALSA ("" si no hay tarjeta);
// setVolume regula el mezclador (puede ser nil).
func New(device string, setVolume func(int), beep *Beeper) *Engine {
	return &Engine{device: device, vol: setVolume, beep: beep, rate: 160, volume: 80, voice: "es-419",
		Log: func(string, ...any) {}}
}

// SetDevice cambia el dispositivo ALSA (cuando la tarjeta aparece tarde).
func (e *Engine) SetDevice(device string, setVolume func(int)) {
	e.mu.Lock()
	e.device, e.vol, e.failures = device, setVolume, 0
	vol := e.volume
	e.mu.Unlock()
	if setVolume != nil && vol > 0 {
		setVolume(vol)
	}
}

// SetExtra fija la función que da las salidas adicionales (por ejemplo HDMI
// con un monitor conectado). Se consulta en cada frase: los monitores pueden
// aparecer tarde. Esas salidas no tienen mezclador: el volumen se aplica a
// las muestras.
func (e *Engine) SetExtra(f func() []string) { e.mu.Lock(); e.extra = f; e.mu.Unlock() }

func (e *Engine) extraDevices() []string {
	e.mu.Lock()
	f, dev := e.extra, e.device
	e.mu.Unlock()
	if f == nil {
		return nil
	}
	var out []string
	for _, d := range f() {
		if d != dev {
			out = append(out, d)
		}
	}
	return out
}

func (e *Engine) SetVoice(v string) { e.mu.Lock(); e.voice = v; e.mu.Unlock() }
func (e *Engine) SetRate(r int)     { e.mu.Lock(); e.rate = r; e.mu.Unlock() }
func (e *Engine) SetVolume(p int) {
	e.mu.Lock()
	e.volume = p
	vol := e.vol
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

// Say interrumpe lo que se esté diciendo y dice text. Si no hay audio, pita.
func (e *Engine) Say(text string, cue selector.Cue) {
	e.Stop()
	e.Log("decir: %s", text)
	if !e.AudioOK() {
		e.beep.Cue(cue)
		return
	}
	extras := e.extraDevices()
	e.mu.Lock()
	es := exec.Command("espeak-ng", "-m", "-v", e.voice, "-s", strconv.Itoa(e.rate), "--stdout", Markup(text, e.voice))
	ap := exec.Command("aplay", "-q", "-D", e.device)
	gain := e.volume
	e.mu.Unlock()
	pipe, err := es.StdoutPipe()
	if err != nil {
		e.fail(cue, err)
		return
	}
	var xcmds []*exec.Cmd
	var xins []io.WriteCloser
	if len(extras) == 0 {
		ap.Stdin = pipe
	} else {
		apIn, err := ap.StdinPipe()
		if err != nil {
			e.fail(cue, err)
			return
		}
		for _, d := range extras {
			x := exec.Command("aplay", "-q", "-D", d)
			in, err := x.StdinPipe()
			if err != nil || x.Start() != nil {
				continue
			}
			xcmds = append(xcmds, x)
			xins = append(xins, &gainWriter{w: in, gain: gain, skip: wavHeader})
		}
		go fanOut(pipe, apIn, xins)
	}
	if err := es.Start(); err != nil {
		killAll(xcmds)
		e.fail(cue, err)
		return
	}
	if err := ap.Start(); err != nil {
		es.Process.Kill()
		es.Wait()
		killAll(xcmds)
		e.fail(cue, err)
		return
	}
	u := &utterance{espeak: es, aplay: ap, extras: xcmds, done: make(chan struct{})}
	e.mu.Lock()
	e.cur = u
	e.mu.Unlock()
	go func() {
		errE := es.Wait()
		errA := ap.Wait()
		waitExtras(xcmds, extraGrace)
		e.mu.Lock()
		killed := u.killed
		if e.cur == u {
			e.cur = nil
		}
		e.mu.Unlock()
		if !killed && (errE != nil || errA != nil) {
			e.Log("fallo de voz: espeak=%v aplay=%v", errE, errA)
			e.fail(cue, nil)
		} else if !killed {
			e.mu.Lock()
			e.failures = 0
			e.mu.Unlock()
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
	e.mu.Unlock()
	if u == nil {
		return
	}
	if u.espeak.Process != nil {
		u.espeak.Process.Signal(syscall.SIGKILL)
	}
	if u.aplay.Process != nil {
		u.aplay.Process.Signal(syscall.SIGKILL)
	}
	killAll(u.extras)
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

// Tone reproduce un tono por ALSA (pitido inicial de "audio listo").
func (e *Engine) Tone(freq float64, d time.Duration) error {
	if e.device == "" {
		return os.ErrNotExist
	}
	const rate = 22050
	n := int(float64(rate) * d.Seconds())
	buf := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		env := 1.0
		if fade := rate / 100; i < fade {
			env = float64(i) / float64(fade)
		} else if i > n-fade {
			env = float64(n-i) / float64(fade)
		}
		v := int16(0.5 * env * 32767 * math.Sin(2*math.Pi*freq*float64(i)/rate))
		binary.LittleEndian.PutUint16(buf[2*i:], uint16(v))
	}
	args := []string{"-q", "-t", "raw", "-f", "S16_LE", "-r", strconv.Itoa(rate), "-c", "1", "-D"}
	e.mu.Lock()
	dev, gain := e.device, e.volume
	e.mu.Unlock()
	var xcmds []*exec.Cmd
	for _, d := range e.extraDevices() {
		x := exec.Command("aplay", append(args, d)...)
		in, err := x.StdinPipe()
		if err != nil || x.Start() != nil {
			continue
		}
		xcmds = append(xcmds, x)
		go func() {
			g := &gainWriter{w: in, gain: gain}
			g.Write(buf)
			g.Close()
		}()
	}
	defer func() {
		for _, x := range xcmds {
			x.Wait()
		}
	}()
	cmd := exec.Command("aplay", append(args, dev)...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	in.Write(buf)
	in.Close()
	return cmd.Wait()
}

// wavHeader es el tamaño de la cabecera WAV que escribe espeak-ng --stdout.
const wavHeader = 44

// extraGrace es cuánto se espera a las salidas adicionales después de que
// termina la principal (HDMI empieza con algo de retraso).
const extraGrace = 3 * time.Second

// waitExtras espera a las salidas adicionales como máximo d; las que siguen
// después (un HDMI trabado) se terminan.
func waitExtras(cmds []*exec.Cmd, d time.Duration) {
	if len(cmds) == 0 {
		return
	}
	done := make(chan struct{})
	go func() {
		for _, x := range cmds {
			x.Wait()
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
		killAll(cmds)
		<-done
	}
}

func killAll(cmds []*exec.Cmd) {
	for _, c := range cmds {
		if c.Process != nil {
			c.Process.Signal(syscall.SIGKILL)
		}
	}
}

// fanOut copia la voz a la salida principal y a las adicionales. La salida
// principal nunca espera a las adicionales: cada adicional tiene su propia
// cola, así un HDMI lento o trabado no corta la voz principal. Una salida
// adicional que falla, o se atrasa más de maxSpool bytes, se deja de lado; si
// falla la principal, se corta.
func fanOut(r io.Reader, main io.WriteCloser, extras []io.WriteCloser) {
	spools := make([]*spool, len(extras))
	for i, x := range extras {
		spools[i] = newSpool(x)
	}
	buf := make([]byte, 8192)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			b := append([]byte(nil), buf[:n]...)
			for _, s := range spools {
				s.push(b)
			}
			if _, werr := main.Write(b); werr != nil {
				break
			}
		}
		if err != nil {
			break
		}
	}
	main.Close()
	for _, s := range spools {
		s.close()
	}
}

// maxSpool es lo máximo que se guarda para una salida adicional atrasada:
// unos 3 minutos de voz (22050 Hz, 16 bits, mono).
const maxSpool = 8 << 20

// spool es la cola de una salida adicional, escrita por su propia gorrutina.
type spool struct {
	mu     sync.Mutex
	cond   *sync.Cond
	w      io.WriteCloser
	bufs   [][]byte
	size   int
	closed bool
	dead   bool
}

func newSpool(w io.WriteCloser) *spool {
	s := &spool{w: w}
	s.cond = sync.NewCond(&s.mu)
	go s.run()
	return s
}

func (s *spool) push(b []byte) {
	s.mu.Lock()
	if s.dead {
		s.mu.Unlock()
		return
	}
	if s.size+len(b) > maxSpool {
		s.dead, s.bufs = true, nil
		s.cond.Signal()
		s.mu.Unlock()
		s.w.Close() // destraba un Write en curso
		return
	}
	s.bufs = append(s.bufs, b)
	s.size += len(b)
	s.cond.Signal()
	s.mu.Unlock()
}

func (s *spool) close() {
	s.mu.Lock()
	s.closed = true
	s.cond.Signal()
	s.mu.Unlock()
}

func (s *spool) run() {
	for {
		s.mu.Lock()
		for len(s.bufs) == 0 && !s.closed && !s.dead {
			s.cond.Wait()
		}
		if s.dead || len(s.bufs) == 0 {
			s.mu.Unlock()
			s.w.Close()
			return
		}
		b := s.bufs[0]
		s.bufs = s.bufs[1:]
		s.size -= len(b)
		s.mu.Unlock()
		if _, err := s.w.Write(b); err != nil {
			s.mu.Lock()
			s.dead, s.bufs = true, nil
			s.mu.Unlock()
			s.w.Close()
			return
		}
	}
}

// gainWriter aplica un volumen (0–100) a muestras S16_LE, después de dejar
// pasar skip bytes sin cambiar (la cabecera WAV).
type gainWriter struct {
	w     io.WriteCloser
	gain  int
	skip  int
	carry []byte
}

func (g *gainWriter) Write(p []byte) (int, error) {
	n := len(p)
	if g.skip > 0 {
		k := min(g.skip, len(p))
		if _, err := g.w.Write(p[:k]); err != nil {
			return 0, err
		}
		g.skip -= k
		p = p[k:]
	}
	data := append(g.carry, p...)
	even := len(data) &^ 1
	out := make([]byte, even)
	for i := 0; i < even; i += 2 {
		v := int32(int16(binary.LittleEndian.Uint16(data[i:])))
		binary.LittleEndian.PutUint16(out[i:], uint16(int16(v*int32(g.gain)/100)))
	}
	g.carry = append([]byte(nil), data[even:]...)
	if _, err := g.w.Write(out); err != nil {
		return 0, err
	}
	return n, nil
}

func (g *gainWriter) Close() error { return g.w.Close() }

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
