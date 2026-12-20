package speech

import (
	"encoding/binary"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Formato de la voz: el de espeak-ng (22050 Hz, 16 bits, mono).
const (
	sampleRate = 22050
	// chunkBytes son 20 ms de sonido: lo que se escribe de una vez.
	chunkBytes = sampleRate * 2 / 50
	// pipeBytes es el tamaño de la tubería hacia aplay. Pequeño, para que el
	// silencio que espera ahí no atrase la frase siguiente (unos 90 ms).
	pipeBytes = 4096
	// bufferUS es el búfer de ALSA de aplay, en microsegundos.
	bufferUS = 150000
	// playLatency es lo que tarda en sonar lo último que se escribió
	// (tubería más búfer de ALSA, con margen).
	playLatency = 300 * time.Millisecond
)

// aplayCommand arma el aplay de una salida. Variable para las pruebas.
var aplayCommand = func(dev string) *exec.Cmd {
	return exec.Command("aplay", "-q", "-t", "raw", "-f", "S16_LE", "-r", strconv.Itoa(sampleRate), "-c", "1",
		"--buffer-time="+strconv.Itoa(bufferUS), "-D", dev)
}

// player mantiene una salida de sonido abierta todo el tiempo. Entre frases
// escribe silencio. Así no se abre y se cierra el dispositivo en cada frase:
// un monitor HDMI tarda casi un segundo en activar el sonido cada vez que se
// abre, y se perdía el comienzo de cada frase.
type player struct {
	dev   string
	scale bool // aplicar el volumen a las muestras (salidas sin mezclador)
	cmd   *exec.Cmd
	w     *os.File

	mu     sync.Mutex
	q      []byte        // muestras de la frase actual que faltan
	ending bool          // la frase actual ya no recibe más muestras
	done   chan struct{} // se cierra cuando la frase actual terminó de sonar
	gain   int
	dead   bool

	exited chan struct{}
	err    error // resultado de aplay, válido después de exited
}

func startPlayer(dev string, scale bool, gain int) (*player, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	// Fd() deja la tubería en modo bloqueante: la escribe una sola gorrutina.
	_, _ = unix.FcntlInt(w.Fd(), unix.F_SETPIPE_SZ, pipeBytes)
	cmd := aplayCommand(dev)
	cmd.Stdin = r
	if err := cmd.Start(); err != nil {
		r.Close()
		w.Close()
		return nil, err
	}
	r.Close()
	p := &player{dev: dev, scale: scale, cmd: cmd, w: w, gain: gain, exited: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.exited)
	}()
	go p.pump()
	return p, nil
}

func (p *player) pump() {
	silence := make([]byte, chunkBytes)
	buf := make([]byte, chunkBytes)
	for {
		p.mu.Lock()
		n := copy(buf, p.q) &^ 1
		p.q = p.q[n:]
		var finished chan struct{}
		if n == 0 && p.ending && p.done != nil {
			finished, p.done, p.q, p.ending = p.done, nil, nil, false
		}
		gain := p.gain
		p.mu.Unlock()
		if finished != nil {
			time.AfterFunc(playLatency, func() { close(finished) })
		}
		out := silence
		if n > 0 {
			out = buf[:n]
			if p.scale && gain != 100 {
				applyGain(out, gain)
			}
		}
		if _, err := p.w.Write(out); err != nil {
			p.mu.Lock()
			p.dead = true
			if p.done != nil {
				close(p.done)
				p.done = nil
			}
			p.q = nil
			p.mu.Unlock()
			p.w.Close()
			return
		}
	}
}

// begin empieza una frase y da el canal que se cierra cuando terminó de
// sonar (o se cortó, o la salida dejó de funcionar).
func (p *player) begin() chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done != nil {
		close(p.done)
	}
	done := make(chan struct{})
	if p.dead {
		close(done)
		return done
	}
	p.q, p.ending, p.done = nil, false, done
	return done
}

// push agrega muestras a la frase actual.
func (p *player) push(b []byte) {
	p.mu.Lock()
	if p.done != nil && !p.ending {
		p.q = append(p.q, b...)
	}
	p.mu.Unlock()
}

// end indica que la frase actual no tiene más muestras.
func (p *player) end() {
	p.mu.Lock()
	if p.done != nil {
		p.ending = true
	}
	p.mu.Unlock()
}

// flush corta la frase actual (lo que ya está en el búfer de ALSA suena igual).
func (p *player) flush() {
	p.mu.Lock()
	if p.done != nil {
		close(p.done)
		p.done = nil
	}
	p.q, p.ending = nil, false
	p.mu.Unlock()
}

func (p *player) setGain(g int) {
	p.mu.Lock()
	p.gain = g
	p.mu.Unlock()
}

func (p *player) alive() bool {
	select {
	case <-p.exited:
		return false
	default:
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.dead
}

// exitErr da el motivo por el que aplay terminó (nil si sigue funcionando).
func (p *player) exitErr() error {
	select {
	case <-p.exited:
		if p.err == nil {
			return os.ErrClosed
		}
		return p.err
	default:
		return nil
	}
}

func (p *player) close() {
	p.flush()
	if p.cmd.Process != nil {
		p.cmd.Process.Signal(syscall.SIGKILL)
	}
	<-p.exited
}

// applyGain aplica un volumen (0–100) a muestras S16_LE, en el lugar.
func applyGain(b []byte, gain int) {
	for i := 0; i+1 < len(b); i += 2 {
		v := int32(int16(binary.LittleEndian.Uint16(b[i:])))
		binary.LittleEndian.PutUint16(b[i:], uint16(int16(v*int32(gain)/100)))
	}
}
