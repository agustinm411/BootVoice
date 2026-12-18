// Package speech habla con espeak-ng (a través de aplay) y, si no hay audio,
// usa pitidos del altavoz interno del PC para no dejar nunca al usuario en silencio.
package speech

import (
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/agustinm411/bootvoice/internal/selector"
)

// Engine implementa selector.Output.
type Engine struct {
	mu       sync.Mutex
	voice    string
	rate     int
	volume   int
	device   string // dispositivo ALSA, vacío = sin audio
	vol      func(int)
	beep     *Beeper
	cur      *utterance
	failures int
	Log      func(format string, args ...any)
}

type utterance struct {
	espeak, aplay *exec.Cmd
	done          chan struct{}
	killed        bool
}

// New crea el motor. device es el dispositivo ALSA ("" si no hay tarjeta);
// setVolume regula el mezclador (puede ser nil).
func New(device string, setVolume func(int), beep *Beeper) *Engine {
	return &Engine{device: device, vol: setVolume, beep: beep, rate: 160, voice: "es-419",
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
	e.mu.Lock()
	es := exec.Command("espeak-ng", "-v", e.voice, "-s", strconv.Itoa(e.rate), "--stdout", text)
	ap := exec.Command("aplay", "-q", "-D", e.device)
	e.mu.Unlock()
	pipe, err := es.StdoutPipe()
	if err != nil {
		e.fail(cue, err)
		return
	}
	ap.Stdin = pipe
	if err := es.Start(); err != nil {
		e.fail(cue, err)
		return
	}
	if err := ap.Start(); err != nil {
		es.Process.Kill()
		es.Wait()
		e.fail(cue, err)
		return
	}
	u := &utterance{espeak: es, aplay: ap, done: make(chan struct{})}
	e.mu.Lock()
	e.cur = u
	e.mu.Unlock()
	go func() {
		errE := es.Wait()
		errA := ap.Wait()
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
	cmd := exec.Command("aplay", "-q", "-D", e.device, "-t", "raw", "-f", "S16_LE", "-r", strconv.Itoa(rate), "-c", "1")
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
