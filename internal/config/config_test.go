package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsWhenMissing(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "no.json"))
	if err != nil || c.Language != "es" || c.Rate != 160 {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestInvalidGivesDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bootvoice.json")
	os.WriteFile(p, []byte("{mal"), 0o644)
	c, err := Load(p)
	if err == nil || c.Language != "es" {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestClampAndAliases(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bootvoice.json")
	os.WriteFile(p, []byte(`{"language":"en","rate":9999,"volume":-3,"aliases":{"/a.iso":"A"}}`), 0o644)
	c, _ := Load(p)
	if c.Language != "en" || c.Rate != MaxRate || c.Volume != MinVol || c.Aliases["/a.iso"] != "A" {
		t.Fatalf("%+v", c)
	}
}

func TestSavePreservesUnknown(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bootvoice.json")
	os.WriteFile(p, []byte(`{"comentario":"mío","aliases":{"/a.iso":"A"},"rate":100}`), 0o644)
	c, _ := Load(p)
	c.Rate = 200
	c.Language = "en"
	if err := Save(p, c); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, want := range []string{`"comentario": "mío"`, `"/a.iso": "A"`, `"rate": 200`, `"language": "en"`} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %s en %s", want, s)
		}
	}
	c2, err := Load(p)
	if err != nil || c2.Rate != 200 {
		t.Fatalf("%v %+v", err, c2)
	}
}

func TestTargetAccessibility(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bootvoice.json")
	if c, _ := Load(p); !c.TargetAccessibility {
		t.Error("debe estar activado por defecto")
	}
	os.WriteFile(p, []byte(`{"rate":100}`), 0o644)
	if c, _ := Load(p); !c.TargetAccessibility {
		t.Error("si falta la clave, debe quedar activado")
	}
	os.WriteFile(p, []byte(`{"target_accessibility":false}`), 0o644)
	c, _ := Load(p)
	if c.TargetAccessibility {
		t.Fatal("no se leyó false")
	}
	Save(p, c)
	if c, _ := Load(p); c.TargetAccessibility {
		t.Error("no se guardó false")
	}
}

func TestRememberLast(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bootvoice.json")
	os.WriteFile(p, []byte(`{"rate":100}`), 0o644)
	c, _ := Load(p)
	if !c.RememberLast || c.LastImage != "" {
		t.Fatalf("por defecto: %+v", c)
	}
	Save(p, c)
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "last_image") {
		t.Error("no debe escribir last_image vacío")
	}
	c.LastImage = "/iso/ubuntu.iso"
	Save(p, c)
	c, _ = Load(p)
	if c.LastImage != "/iso/ubuntu.iso" || !c.RememberLast {
		t.Fatalf("%+v", c)
	}
	c.RememberLast = false
	Save(p, c)
	if c, _ := Load(p); c.RememberLast {
		t.Error("no se guardó false")
	}
}
