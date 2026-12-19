package winsetup

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

// layoutBuf arma un DRIVE_LAYOUT_INFORMATION_EX como lo devuelve Windows x64.
func layoutBuf(gpt bool, parts []Part, empty int) []byte {
	n := len(parts) + empty
	b := make([]byte, 48+144*n)
	if gpt {
		binary.LittleEndian.PutUint32(b[0:], 1)
	}
	binary.LittleEndian.PutUint32(b[4:], uint32(n))
	// Las entradas vacías primero: el orden de Windows no tiene por qué ser
	// el del disco.
	for i, p := range parts {
		e := b[48+144*(empty+len(parts)-1-i):]
		binary.LittleEndian.PutUint64(e[8:], uint64(p.Offset))
		binary.LittleEndian.PutUint64(e[16:], uint64(p.Length))
		binary.LittleEndian.PutUint32(e[24:], uint32(i+1))
		if gpt {
			for j, c := range utf16.Encode([]rune(p.Name)) {
				binary.LittleEndian.PutUint16(e[72+2*j:], c)
			}
		} else {
			e[32] = p.MBRType
		}
	}
	return b
}

func TestParseLayoutGPT(t *testing.T) {
	want := []Part{
		{Offset: 1 << 20, Length: 31 * gb, Name: "Ventoy"},
		{Offset: 1<<20 + 31*gb, Length: 32 << 20, Name: "VTOYEFI"},
	}
	got := parseLayout(layoutBuf(true, want, 126))
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("%+v", got)
	}
	d := Disk{Parts: got, Volumes: []Volume{{Offset: 1 << 20, Length: 31 * gb, Letters: []string{`E:\`}}}}
	if data, _, ok := d.Ventoy(); !ok || data.Name() != "E:" {
		t.Fatal("no reconoce Ventoy desde la tabla GPT")
	}
}

func TestParseLayoutMBR(t *testing.T) {
	want := []Part{
		{Offset: 1 << 20, Length: 15 * gb, MBRType: 0x07},
		{Offset: 1<<20 + 15*gb, Length: 32 << 20, MBRType: 0xEF},
	}
	got := parseLayout(layoutBuf(false, want, 2))
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("%+v", got)
	}
	if parseLayout(make([]byte, 20)) != nil {
		t.Fatal("búfer corto")
	}
	// PartitionCount mayor que el búfer: no debe leer fuera.
	b := layoutBuf(false, want, 0)
	binary.LittleEndian.PutUint32(b[4:], 50)
	if got := parseLayout(b); len(got) != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestParseDeviceDescriptor(t *testing.T) {
	b := make([]byte, 128)
	b[10] = 1
	binary.LittleEndian.PutUint32(b[12:], 40)
	binary.LittleEndian.PutUint32(b[16:], 60)
	binary.LittleEndian.PutUint32(b[28:], busTypeUsb)
	copy(b[40:], "SanDisk \x00")
	copy(b[60:], "Ultra           \x00")
	var d Disk
	parseDeviceDescriptor(b, &d)
	if !d.USB || !d.Removable || d.Model() != "SanDisk Ultra" {
		t.Fatalf("%+v", d)
	}
	binary.LittleEndian.PutUint32(b[28:], 11) // SATA
	binary.LittleEndian.PutUint32(b[12:], 0)  // sin fabricante
	d = Disk{}
	parseDeviceDescriptor(b, &d)
	if d.USB || d.Model() != "Ultra" {
		t.Fatalf("%+v", d)
	}
}

func TestParseExtents(t *testing.T) {
	b := make([]byte, 32)
	binary.LittleEndian.PutUint32(b[0:], 1)
	binary.LittleEndian.PutUint32(b[8:], 3)
	binary.LittleEndian.PutUint64(b[16:], 1<<20)
	binary.LittleEndian.PutUint64(b[24:], uint64(5*gb))
	e, ok := parseExtents(b)
	if !ok || e.disk != 3 || e.offset != 1<<20 || e.length != 5*gb {
		t.Fatalf("%+v", e)
	}
	if _, ok := parseExtents(make([]byte, 32)); ok {
		t.Fatal("cero extensiones")
	}
}

func TestMarkSystem(t *testing.T) {
	ds := []Disk{{Number: 0}, {Number: 1, USB: true}, {Number: 2}}
	markSystem(ds)
	if !ds[0].System || ds[1].System || !ds[2].System {
		t.Fatalf("sin disco de Windows conocido: %+v", ds)
	}
	ds = []Disk{{Number: 0, System: true}, {Number: 1, USB: true}, {Number: 2}}
	markSystem(ds)
	if ds[2].System {
		t.Fatal("con disco de Windows conocido no se marcan otros")
	}
}
