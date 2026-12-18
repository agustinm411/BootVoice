package grubenv

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	e := New()
	e.Set("bv_next", "/iso/ubuntu 24.04.iso")
	e.Set("raro", "a\\b\nc")
	b, err := e.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != Size {
		t.Fatalf("tamaño %d", len(b))
	}
	got, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.Get("bv_next") != "/iso/ubuntu 24.04.iso" || got.Get("raro") != "a\\b\nc" {
		t.Fatalf("valores: %q %q", got.Get("bv_next"), got.Get("raro"))
	}
}

func TestBadHeader(t *testing.T) {
	if _, err := Parse([]byte("hola")); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestTooBig(t *testing.T) {
	e := New()
	e.Set("x", strings.Repeat("a", 2000))
	if _, err := e.Encode(); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestUpdateCreatesAndClears(t *testing.T) {
	p := filepath.Join(t.TempDir(), "grubenv")
	if err := Update(p, func(e *Env) { e.Set("bv_next", "/a.iso") }); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(p)
	if st.Size() != Size {
		t.Fatalf("tamaño %d", st.Size())
	}
	// Lo que hace GRUB: deja la variable vacía.
	if err := Update(p, func(e *Env) { e.Set("bv_next", "") }); err != nil {
		t.Fatal(err)
	}
	e, _ := Load(p)
	if e.Get("bv_next") != "" {
		t.Fatal("no se limpió")
	}
}

func TestUpdateReplacesCorrupt(t *testing.T) {
	p := filepath.Join(t.TempDir(), "grubenv")
	os.WriteFile(p, []byte("basura"), 0o644)
	if err := Update(p, func(e *Env) { e.Set("bv_next", "/b.iso") }); err != nil {
		t.Fatal(err)
	}
	e, err := Load(p)
	if err != nil || e.Get("bv_next") != "/b.iso" {
		t.Fatalf("%v %q", err, e.Get("bv_next"))
	}
}

// Compatibilidad con la herramienta oficial, si está instalada.
func TestCompatGrubEditenv(t *testing.T) {
	tool, err := exec.LookPath("grub-editenv")
	if err != nil {
		t.Skip("grub-editenv no disponible")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "grubenv")
	if out, err := exec.Command(tool, p, "set", "bv_next=/iso/x y.iso", "otra=1").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	e, err := Load(p)
	if err != nil || e.Get("bv_next") != "/iso/x y.iso" || e.Get("otra") != "1" {
		t.Fatalf("lectura: %v %v", err, e)
	}
	if err := Update(p, func(e *Env) { e.Set("bv_next", "/iso/z.iso") }); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(tool, p, "list").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "bv_next=/iso/z.iso") || !strings.Contains(string(out), "otra=1") {
		t.Fatalf("grub-editenv list: %v %s", err, out)
	}
}
