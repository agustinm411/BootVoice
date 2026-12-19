package system

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSetBootNextCurrent(t *testing.T) {
	efivarsDir = t.TempDir()
	put := func(name string, b ...byte) {
		if err := os.WriteFile(filepath.Join(efivarsDir, name+"-"+efiGlobal), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := setBootNextCurrent(); err == nil {
		t.Fatal("sin BootCurrent debe fallar")
	}
	put("BootCurrent", 6, 0, 0, 0, 0x0a, 0)
	if _, err := setBootNextCurrent(); err == nil {
		t.Fatal("sin Boot000A debe fallar")
	}
	put("Boot000A", 7, 0, 0, 0, 1, 0)
	put("BootNext", 7, 0, 0, 0, 3, 0)
	n, err := setBootNextCurrent()
	if err != nil || n != 0x0a {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got, _ := os.ReadFile(filepath.Join(efivarsDir, "BootNext-"+efiGlobal))
	if want := []byte{7, 0, 0, 0, 0x0a, 0}; !bytes.Equal(got, want) {
		t.Fatalf("BootNext = %v, quiero %v", got, want)
	}
}
