package ventoyjson

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const userJSON = `{
  "theme": { "file": "/ventoy/theme/x/theme.txt" },
  "control": [
    { "VTOY_DEFAULT_MENU_MODE": "0" },
    { "VTOY_DEFAULT_IMAGE": "/iso/win11.iso" },
    { "VTOY_MENU_TIMEOUT": 10 }
  ],
  "menu_alias": [ { "image": "/iso/a.iso", "alias": "Mi ISO ñ" } ],
  "persistence": [ { "image": "/iso/u.iso", "backend": "/p.dat", "autosel": 1 } ]
}`

func TestRoundTripPreservesOrder(t *testing.T) {
	v, err := Parse([]byte(userJSON))
	if err != nil {
		t.Fatal(err)
	}
	out := string(v.Marshal())
	for _, want := range []string{`"theme"`, `"VTOY_MENU_TIMEOUT": 10`, `"autosel": 1`, `"Mi ISO ñ"`} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %s en\n%s", want, out)
		}
	}
	if strings.Index(out, `"theme"`) > strings.Index(out, `"control"`) ||
		strings.Index(out, `"control"`) > strings.Index(out, `"persistence"`) {
		t.Errorf("orden alterado:\n%s", out)
	}
}

func TestInstallUninstallRestores(t *testing.T) {
	v, _ := Parse([]byte(userJSON))
	prev, err := Install(v)
	if err != nil {
		t.Fatal(err)
	}
	if prev["control"] != "/iso/win11.iso" {
		t.Fatalf("previo: %v", prev)
	}
	if s := ControlValue(v, "VTOY_DEFAULT_IMAGE"); s != Hook {
		t.Fatalf("gancho: %q", s)
	}
	// Instalar dos veces no duplica nada ni pierde el valor previo.
	prev2, _ := Install(v)
	if len(prev2) != 0 {
		t.Fatalf("segunda instalación devolvió previos: %v", prev2)
	}
	if n := strings.Count(string(v.Marshal()), ImagePath); n != 1 {
		t.Fatalf("alias duplicado: %d", n)
	}
	if err := Uninstall(v, prev); err != nil {
		t.Fatal(err)
	}
	orig, _ := Parse([]byte(userJSON))
	if string(v.Marshal()) != string(orig.Marshal()) {
		t.Fatalf("no se restauró:\n%s\nvs\n%s", v.Marshal(), orig.Marshal())
	}
}

func TestInstallEmptyAndUninstall(t *testing.T) {
	v := &Value{Obj: &Object{}}
	prev, err := Install(v)
	if err != nil {
		t.Fatal(err)
	}
	Uninstall(v, prev)
	if got := strings.TrimSpace(string(v.Marshal())); got != "{}" {
		t.Fatalf("quedó: %s", got)
	}
}

func TestInstallSectionVariants(t *testing.T) {
	v, _ := Parse([]byte(`{"control_uefi":[{"VTOY_DEFAULT_IMAGE":"/x.iso"}]}`))
	prev, _ := Install(v)
	out := string(v.Marshal())
	if strings.Count(out, Hook) != 2 || prev["control_uefi"] != "/x.iso" {
		t.Fatalf("%v\n%s", prev, out)
	}
}

func TestAliases(t *testing.T) {
	v, _ := Parse([]byte(userJSON))
	Install(v)
	a := Aliases(v)
	if a["/iso/a.iso"] != "Mi ISO ñ" || len(a) != 1 {
		t.Fatalf("%v", a)
	}
}

func TestRejectsBadRoot(t *testing.T) {
	v, _ := Parse([]byte(`[1,2]`))
	if _, err := Install(v); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestUpdateFileInvalidJSONUntouched(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ventoy.json")
	bad := []byte(`{"control": [ }`)
	os.WriteFile(p, bad, 0o644)
	err := UpdateFile(p, func(v *Value) error { _, e := Install(v); return e })
	if err == nil {
		t.Fatal("se esperaba error")
	}
	got, _ := os.ReadFile(p)
	if string(got) != string(bad) {
		t.Fatal("se modificó un JSON inválido")
	}
	if _, err := os.Stat(p + ".speech-enabled-boot.bak"); err == nil {
		t.Fatal("no debía crear respaldo")
	}
}

func TestUpdateFileBackupAndAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ventoy.json")
	os.WriteFile(p, []byte(userJSON), 0o644)
	if err := UpdateFile(p, func(v *Value) error { _, e := Install(v); return e }); err != nil {
		t.Fatal(err)
	}
	bak, _ := os.ReadFile(p + ".speech-enabled-boot.bak")
	if string(bak) != userJSON {
		t.Fatal("respaldo incorrecto")
	}
	if _, err := os.Stat(p + ".speech-enabled-boot.tmp"); err == nil {
		t.Fatal("quedó el temporal")
	}
	v, err := Load(p)
	if err != nil || ControlValue(v, "VTOY_DEFAULT_IMAGE") != Hook {
		t.Fatalf("%v", err)
	}
}

func TestUpdateFileCreates(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ventoy.json")
	if err := UpdateFile(p, func(v *Value) error { _, e := Install(v); return e }); err != nil {
		t.Fatal(err)
	}
	v, err := Load(p)
	if err != nil || ControlValue(v, "VTOY_DEFAULT_IMAGE") != Hook {
		t.Fatalf("%v", err)
	}
}

func TestBOM(t *testing.T) {
	if _, err := Parse([]byte("\xef\xbb\xbf{}")); err != nil {
		t.Fatal(err)
	}
}

func TestNoUnicodeEscapes(t *testing.T) {
	v, _ := Parse([]byte(`{"a":"x<y>&ñ"}`))
	if out := string(v.Marshal()); !strings.Contains(out, `"x<y>&ñ"`) {
		t.Fatalf("%s", out)
	}
}
