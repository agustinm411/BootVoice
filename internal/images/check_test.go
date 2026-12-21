package images

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// fakeISO arma una ISO 9660 mínima de blocks sectores, con o sin registro de
// arranque El Torito, y la guarda cortada en keep bytes (0: entera).
func fakeISO(t *testing.T, dir, name string, blocks int, eltorito bool, keep int) string {
	t.Helper()
	b := make([]byte, blocks*isoSector)
	desc := func(i int, typ byte) []byte {
		d := b[isoDescStart+i*isoSector : isoDescStart+(i+1)*isoSector]
		d[0] = typ
		copy(d[1:], "CD001")
		d[6] = 1
		return d
	}
	pvd := desc(0, 1)
	binary.LittleEndian.PutUint32(pvd[80:], uint32(blocks))
	binary.LittleEndian.PutUint16(pvd[128:], isoSector)
	next := 1
	if eltorito {
		copy(desc(1, 0)[7:], elToritoID)
		next = 2
	}
	desc(next, 255)
	if keep > 0 {
		b = b[:keep]
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func write(t *testing.T, dir, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheck(t *testing.T) {
	d := t.TempDir()
	mbr := make([]byte, 1024)
	mbr[510], mbr[511] = 0x55, 0xAA
	vhdFixed := make([]byte, 4096)
	copy(vhdFixed[len(vhdFixed)-512:], "conectix")
	udf := make([]byte, 40*isoSector)
	copy(udf[isoDescStart+1:], "BEA01")
	copy(udf[isoDescStart+isoSector+1:], "NSR02")
	cases := []struct {
		path, want string
	}{
		{fakeISO(t, d, "ok.iso", 40, true, 0), ""},
		{fakeISO(t, d, "MAYUS.ISO", 40, true, 0), ""},
		{fakeISO(t, d, "cortada.iso", 40, true, 30*isoSector), Truncated},
		{fakeISO(t, d, "datos.iso", 40, false, 0), NotBootable},
		{write(t, d, "udf.iso", udf), ""},
		{write(t, d, "ceros.iso", make([]byte, 40*isoSector)), Unknown},
		{write(t, d, "chica.iso", []byte("hola")), Unknown},
		{write(t, d, "vacia.iso", nil), Unknown},
		{write(t, d, "disco.img", mbr), ""},
		{write(t, d, "mala.img", make([]byte, 1024)), Unknown},
		{write(t, d, "fijo.vhd", vhdFixed), ""},
		{write(t, d, "cortado.vhd", vhdFixed[:2048]), Unknown},
		{write(t, d, "dinamico.vhd", append([]byte("conectix"), make([]byte, 600)...)), ""},
		{write(t, d, "w.vhdx", append([]byte("vhdxfile"), make([]byte, 100)...)), ""},
		{write(t, d, "w.wim", append([]byte("MSWIM\x00\x00\x00"), make([]byte, 100)...)), ""},
		{write(t, d, "x.wim", make([]byte, 100)), Unknown},
		{write(t, d, "shell.efi", append([]byte("MZ"), make([]byte, 100)...)), ""},
		{write(t, d, "x.vtoy", []byte("?")), ""},
		{filepath.Join(d, "no-existe.iso"), Unknown},
	}
	for _, c := range cases {
		if got := Check(c.path); got != c.want {
			t.Errorf("%s: %q, quiero %q", filepath.Base(c.path), got, c.want)
		}
	}
}

// Scan anota el problema de cada imagen.
func TestScanProblem(t *testing.T) {
	d := t.TempDir()
	fakeISO(t, d, "buena.iso", 40, true, 0)
	fakeISO(t, d, "cortada.iso", 40, true, 20*isoSector)
	imgs, err := Scan(d, Options{})
	if err != nil || len(imgs) != 2 {
		t.Fatal(imgs, err)
	}
	if imgs[0].Path != "/buena.iso" || imgs[0].Problem != "" || imgs[1].Problem != Truncated {
		t.Fatalf("%+v", imgs)
	}
}
