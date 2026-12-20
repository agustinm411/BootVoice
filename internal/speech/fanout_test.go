package speech

import (
	"bytes"
	"io"
	"sync"
	"testing"
	"time"
)

// stuckWriter imita un aplay trabado: Write no vuelve hasta Close.
type stuckWriter struct {
	once   sync.Once
	closed chan struct{}
}

func (s *stuckWriter) Write(p []byte) (int, error) { <-s.closed; return 0, bytes.ErrTooLarge }
func (s *stuckWriter) Close() error                { s.once.Do(func() { close(s.closed) }); return nil }

type syncBuf struct {
	mu     sync.Mutex
	b      bytes.Buffer
	closed bool
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) Close() error                { s.mu.Lock(); s.closed = true; s.mu.Unlock(); return nil }

// Una salida adicional trabada (HDMI) no debe frenar la principal.
func TestFanOutStuckExtra(t *testing.T) {
	data := bytes.Repeat([]byte{1, 2, 3, 4}, 1<<18) // 1 MiB, unos 24 s de voz
	var main, good syncBuf
	stuck := &stuckWriter{closed: make(chan struct{})}
	done := make(chan struct{})
	go func() { fanOut(bytes.NewReader(data), &main, []io.WriteCloser{stuck, &good}); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("la salida principal quedó esperando a la adicional trabada")
	}
	if !bytes.Equal(main.b.Bytes(), data) || !main.closed {
		t.Fatalf("salida principal incompleta: %d de %d bytes", main.b.Len(), len(data))
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		good.mu.Lock()
		n, c := good.b.Len(), good.closed
		good.mu.Unlock()
		if c {
			if n != len(data) {
				t.Fatalf("salida adicional sana incompleta: %d de %d", n, len(data))
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("la salida adicional sana no se cerró")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
