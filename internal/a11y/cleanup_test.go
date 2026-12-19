package a11y

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanup(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "ventoy"), 0o755)
	os.MkdirAll(LocalDir(root), 0o755)
	os.WriteFile(filepath.Join(LocalDir(root), "x-1-grub.cfg"), []byte("x"), 0o644)
	js := `{
  "control": [{"VTOY_DEFAULT_IMAGE": "F6>bootvoice"}],
  "conf_replace_uefi": [{"iso": "/iso/x.iso", "org": "/boot/grub/grub.cfg", "new": "/bootvoice/a11y/x-1-grub.cfg"}],
  "injection": [
    {"image": "/iso/x.iso", "archive": "/bootvoice/a11y/x-1.tar.gz"},
    {"image": "/iso/y.iso", "archive": "/mio/y.tar.gz"}
  ]
}`
	os.WriteFile(filepath.Join(root, "ventoy", "ventoy.json"), []byte(js), 0o644)
	changed, err := Cleanup(root)
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "ventoy", "ventoy.json"))
	s := string(b)
	if strings.Contains(s, "/bootvoice/a11y") || strings.Contains(s, "conf_replace") || !strings.Contains(s, "/mio/y.tar.gz") || !strings.Contains(s, "F6>bootvoice") {
		t.Fatal(s)
	}
	if _, err := os.Stat(LocalDir(root)); err == nil {
		t.Error("quedó /bootvoice/a11y")
	}
	if changed, _ := Cleanup(root); changed {
		t.Error("la segunda limpieza no debe cambiar nada")
	}
}
