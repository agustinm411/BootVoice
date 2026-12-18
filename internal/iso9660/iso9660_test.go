package iso9660

import (
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, name string) *FS {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := b.ReadFrom(zr); err != nil {
		t.Fatal(err)
	}
	fs, err := Open(bytes.NewReader(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func TestRockRidge(t *testing.T) {
	fs := load(t, "rr.iso.gz")
	if !fs.rr {
		t.Fatal("no detectó Rock Ridge")
	}
	b, err := fs.ReadFile("/boot/grub/grub.cfg", 1<<20)
	if err != nil || !strings.HasPrefix(string(b), "set timeout=30\n") {
		t.Fatalf("grub.cfg: %q %v", b, err)
	}
	if !fs.Exists("/loader/entries/02-archiso-speech-linux.conf") {
		t.Error("falta el nombre largo con guiones")
	}
	long := strings.Repeat("n", 120) + ".txt"
	if !fs.Exists("/" + long) {
		t.Error("falta el nombre de 124 caracteres")
	}
	if !fs.Exists("/deep/dir/BIG.TXT") {
		t.Error("la búsqueda sin mayúsculas falló")
	}
	b, err = fs.ReadFile("/Deep/Dir/big.txt", 1<<20)
	if err != nil || len(b) != 5001 {
		t.Fatalf("big.txt: %d %v", len(b), err)
	}
	if _, err := fs.ReadFile("/Deep/Dir/big.txt", 100); !errors.Is(err, ErrTooBig) {
		t.Errorf("límite de tamaño: %v", err)
	}
	if _, err := fs.Stat("/nada"); !errors.Is(err, ErrNotFound) {
		t.Errorf("inexistente: %v", err)
	}
	list, err := fs.ReadDir("/loader")
	if err != nil || len(list) != 2 {
		t.Fatalf("ReadDir: %v %v", list, err)
	}
}

func TestPlain(t *testing.T) {
	fs := load(t, "plain.iso.gz")
	if fs.rr {
		t.Fatal("detectó Rock Ridge donde no hay")
	}
	b, err := fs.ReadFile("/boot/grub/grub.cfg", 1<<20)
	if err != nil || !strings.HasPrefix(string(b), "set timeout=30") {
		t.Fatalf("grub.cfg: %q %v", b, err)
	}
	if !fs.Exists("/loader/loader.conf") {
		t.Error("falta loader.conf")
	}
}

func TestNotISO(t *testing.T) {
	if _, err := Open(bytes.NewReader(make([]byte, 40*2048))); !errors.Is(err, ErrNotISO) {
		t.Errorf("esperaba ErrNotISO: %v", err)
	}
	if _, err := Open(bytes.NewReader(nil)); !errors.Is(err, ErrNotISO) {
		t.Errorf("vacío: %v", err)
	}
}

// Con BOOTVOICE_TEST_ISOS=DIR se prueban ISOs reales (arch.iso, debian.iso, ubuntu.iso).
func TestRealISOs(t *testing.T) {
	dir := os.Getenv("BOOTVOICE_TEST_ISOS")
	if dir == "" {
		t.Skip("BOOTVOICE_TEST_ISOS no definido")
	}
	want := map[string]string{
		"arch.iso":   "/loader/loader.conf",
		"debian.iso": "/isolinux/spkgtk.cfg",
		"ubuntu.iso": "/boot/grub/grub.cfg",
	}
	for name, path := range want {
		fs, err := OpenFile(filepath.Join(dir, name))
		if err != nil {
			t.Logf("%s: %v", name, err)
			continue
		}
		b, err := fs.ReadFile(path, 1<<20)
		fs.Close()
		if err != nil || len(b) == 0 {
			t.Errorf("%s %s: %v", name, path, err)
		}
	}
}
