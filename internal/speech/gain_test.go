package speech

import (
	"encoding/binary"
	"testing"
)

func TestApplyGain(t *testing.T) {
	b := make([]byte, 6)
	for i, v := range []int16{1000, -2000, 300} {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(v))
	}
	applyGain(b, 50)
	for i, want := range []int16{500, -1000, 150} {
		if got := int16(binary.LittleEndian.Uint16(b[2*i:])); got != want {
			t.Errorf("muestra %d: %d, quiero %d", i, got, want)
		}
	}
}
