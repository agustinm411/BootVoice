package speech

import (
	"bytes"
	"encoding/binary"
	"testing"
)

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

func TestGainWriter(t *testing.T) {
	var b bytes.Buffer
	g := &gainWriter{w: nopCloser{&b}, gain: 50, skip: 4}
	hdr := []byte("RIFF")
	s := make([]byte, 6)
	binary.LittleEndian.PutUint16(s[0:], uint16(1000))
	v := int16(-2000)
	binary.LittleEndian.PutUint16(s[2:], uint16(v))
	binary.LittleEndian.PutUint16(s[4:], uint16(300))
	in := append(hdr, s...)
	// Escrituras partidas en bytes impares.
	g.Write(in[:5])
	g.Write(in[5:7])
	g.Write(in[7:])
	out := b.Bytes()
	if string(out[:4]) != "RIFF" || len(out) != 10 {
		t.Fatalf("%q", out)
	}
	for i, want := range []int16{500, -1000, 150} {
		if got := int16(binary.LittleEndian.Uint16(out[4+2*i:])); got != want {
			t.Errorf("muestra %d: %d, quiero %d", i, got, want)
		}
	}
}
