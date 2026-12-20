package speech

import (
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agustinm411/speech-enabled-boot/internal/selector"
)

// Procesos de ayuda: el binario de pruebas hace de aplay y de espeak-ng.
func TestMain(m *testing.M) {
	switch os.Getenv("SEB_HELPER") {
	case "sink":
		sink(os.Getenv("SEB_FILE"))
		os.Exit(0)
	case "speak":
		n, _ := strconv.Atoi(os.Getenv("SEB_SAMPLES"))
		speak(n)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// sink imita aplay: consume muestras al ritmo real y las guarda.
func sink(file string) {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		os.Exit(1)
	}
	buf := make([]byte, chunkBytes)
	for {
		n, err := io.ReadFull(os.Stdin, buf)
		if n > 0 {
			f.Write(buf[:n])
		}
		if err != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// speak imita espeak-ng --stdout: cabecera WAV y n muestras de valor 1000.
func speak(n int) {
	hdr := make([]byte, wavHeader)
	copy(hdr, "RIFF")
	out := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(out[2*i:], 1000)
	}
	os.Stdout.Write(hdr)
	os.Stdout.Write(out)
}

type fixture struct {
	dir    string
	starts atomic.Int32
}

func setup(t *testing.T, samples int) *fixture {
	t.Helper()
	fx := &fixture{dir: t.TempDir()}
	oldA, oldE := aplayCommand, espeakCommand
	t.Cleanup(func() { aplayCommand, espeakCommand = oldA, oldE })
	aplayCommand = func(dev string) *exec.Cmd {
		fx.starts.Add(1)
		c := exec.Command(os.Args[0])
		c.Env = append(os.Environ(), "SEB_HELPER=sink", "SEB_FILE="+filepath.Join(fx.dir, dev))
		if dev == "roto" {
			c = exec.Command("false")
		}
		return c
	}
	espeakCommand = func(voice string, rate int, text string) *exec.Cmd {
		c := exec.Command(os.Args[0])
		c.Env = append(os.Environ(), "SEB_HELPER=speak", "SEB_SAMPLES="+strconv.Itoa(samples))
		return c
	}
	return fx
}

// voiced cuenta las muestras distintas de cero que recibió una salida.
func (fx *fixture) voiced(dev string) (n int, vals map[int16]bool) {
	b, _ := os.ReadFile(filepath.Join(fx.dir, dev))
	vals = map[int16]bool{}
	for i := 0; i+1 < len(b); i += 2 {
		if v := int16(binary.LittleEndian.Uint16(b[i:])); v != 0 {
			n++
			vals[v] = true
		}
	}
	return n, vals
}

func cue() selector.Cue { return selector.Cue{Kind: selector.CueItem} }

// La frase suena completa y la salida queda abierta entre frases.
func TestSayCompleteAndPersistent(t *testing.T) {
	fx := setup(t, 11025) // medio segundo
	e := New("principal", nil, NewBeeper())
	defer e.Close()
	for i := 0; i < 2; i++ {
		e.Say("hola", cue())
		e.Wait(5 * time.Second)
	}
	n, _ := fx.voiced("principal")
	if n != 2*11025 {
		t.Fatalf("muestras con voz: %d, quiero %d", n, 2*11025)
	}
	if s := fx.starts.Load(); s != 1 {
		t.Fatalf("aplay se abrió %d veces, quiero 1", s)
	}
	if !e.AudioOK() {
		t.Fatal("AudioOK falso")
	}
}

// Una frase nueva corta la anterior enseguida.
func TestSayInterrupts(t *testing.T) {
	fx := setup(t, 22050*20) // 20 segundos
	e := New("principal", nil, NewBeeper())
	defer e.Close()
	e.Say("larga", cue())
	time.Sleep(300 * time.Millisecond)
	start := time.Now()
	e.Stop()
	if d := time.Since(start); d > time.Second {
		t.Fatalf("Stop tardó %v", d)
	}
	time.Sleep(500 * time.Millisecond)
	n, _ := fx.voiced("principal")
	if n >= 22050*5 {
		t.Fatalf("siguió sonando después de Stop: %d muestras", n)
	}
}

// Las salidas HDMI reciben la frase completa, con el volumen aplicado.
func TestExtraOutputs(t *testing.T) {
	fx := setup(t, 11025)
	e := New("principal", nil, NewBeeper())
	defer e.Close()
	e.SetVolume(50)
	e.SetExtra(func() []string { return []string{"hdmi"} })
	e.Say("hola", cue())
	e.Wait(5 * time.Second)
	time.Sleep(200 * time.Millisecond)
	n, vals := fx.voiced("hdmi")
	if n != 11025 || !vals[500] || len(vals) != 1 {
		t.Fatalf("hdmi: %d muestras, valores %v", n, vals)
	}
	if n, _ := fx.voiced("principal"); n != 11025 {
		t.Fatalf("principal: %d muestras", n)
	}
}

// Si la salida no funciona, se pasa a los pitidos.
func TestBrokenDevice(t *testing.T) {
	setup(t, 1000)
	e := New("roto", nil, NewBeeper())
	defer e.Close()
	if err := e.Tone(880, 100*time.Millisecond); err == nil {
		t.Fatal("Tone no dio error con una salida rota")
	}
	for i := 0; i < 3; i++ {
		e.Say("hola", cue())
		e.Wait(3 * time.Second)
	}
	if e.AudioOK() {
		t.Fatal("AudioOK sigue verdadero con la salida rota")
	}
}
