package speech

import (
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/agustinm411/speech-enabled-boot/internal/selector"
)

const kiocsound = 0x4B2F // ioctl de la consola de Linux: tono del altavoz interno

// Beeper toca pitidos en el altavoz interno del PC (módulo pcspkr).
type Beeper struct {
	mu     sync.Mutex
	f      *os.File
	cancel chan struct{}
	done   chan struct{}
}

// NewBeeper abre la consola. Si no se puede, los pitidos se ignoran.
func NewBeeper() *Beeper {
	b := &Beeper{}
	for _, p := range []string{"/dev/tty0", "/dev/console"} {
		if f, err := os.OpenFile(p, os.O_WRONLY, 0); err == nil {
			b.f = f
			break
		}
	}
	return b
}

type note struct {
	hz int
	ms int
}

func (b *Beeper) tone(hz int) {
	if b.f == nil {
		return
	}
	arg := 0
	if hz > 0 {
		arg = 1193180 / hz
	}
	unix.IoctlSetInt(int(b.f.Fd()), kiocsound, arg)
}

// Play toca una secuencia de notas (interrumpe la anterior).
func (b *Beeper) Play(notes ...note) {
	if b == nil {
		return
	}
	b.mu.Lock()
	if b.cancel != nil {
		close(b.cancel)
		<-b.done
	}
	cancel, done := make(chan struct{}), make(chan struct{})
	b.cancel, b.done = cancel, done
	b.mu.Unlock()
	go func() {
		defer close(done)
		defer b.tone(0)
		for _, n := range notes {
			b.tone(n.hz)
			select {
			case <-cancel:
				return
			case <-time.After(time.Duration(n.ms) * time.Millisecond):
			}
		}
	}()
}

// Wait espera a que termine la secuencia en curso.
func (b *Beeper) Wait(d time.Duration) {
	if b == nil {
		return
	}
	b.mu.Lock()
	done := b.done
	b.mu.Unlock()
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(d):
	}
}

// Start es el pitido de arranque.
func (b *Beeper) Start() { b.Play(note{880, 150}, note{0, 50}, note{1320, 150}) }

// Cue traduce un mensaje a pitidos:
//   - entrada: un tono cuya altura indica la posición (grave = arriba, agudo = abajo)
//   - principio/fin de lista: dos tonos graves
//   - confirmación: dos tonos ascendentes
//   - aceptado: tres tonos ascendentes
//   - error: tono grave largo
//   - información: un tono medio
func (b *Beeper) Cue(c selector.Cue) {
	switch c.Kind {
	case selector.CueItem:
		hz := 400
		if c.Total > 1 {
			hz = 400 + 1200*(c.Pos-1)/(c.Total-1)
		}
		b.Play(note{hz, 120})
	case selector.CueEdge:
		b.Play(note{250, 100}, note{0, 60}, note{250, 100})
	case selector.CueConfirm:
		b.Play(note{500, 120}, note{0, 40}, note{800, 200})
	case selector.CueOK:
		b.Play(note{500, 100}, note{650, 100}, note{900, 200})
	case selector.CueError:
		b.Play(note{180, 400})
	default:
		b.Play(note{600, 80})
	}
}
