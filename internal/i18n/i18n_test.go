package i18n

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltinComplete(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(c.Codes(), ","); got != "en,es,fr,pt" {
		t.Fatalf("idiomas: %s", got)
	}
	es := c.Get("es")
	// Cada idioma tiene exactamente los mensajes del español, voz y locale.
	for _, code := range c.Codes() {
		l := c.Get(code)
		if l.Code != code || l.Voice == "" || l.Locale == "" || l.Name == "" {
			t.Errorf("%s: faltan code, name, voice o locale", code)
		}
		for k := range es.Messages {
			if l.Messages[k] == "" {
				t.Errorf("%s: falta %q", code, k)
			}
		}
		for k := range l.Messages {
			if _, ok := es.Messages[k]; !ok {
				t.Errorf("es: falta %q (está en %s)", k, code)
			}
		}
		// Los marcadores {x} del español deben estar en la traducción.
		for k, v := range es.Messages {
			for _, m := range placeholders(v) {
				if !strings.Contains(l.Messages[k], m) {
					t.Errorf("%s: %q sin %s", code, k, m)
				}
			}
		}
	}
}

func placeholders(s string) []string {
	var out []string
	for {
		i := strings.Index(s, "{")
		if i < 0 {
			return out
		}
		j := strings.Index(s[i:], "}")
		if j < 0 {
			return out
		}
		out = append(out, s[i:i+j+1])
		s = s[i+j+1:]
	}
}

func TestT(t *testing.T) {
	c, _ := Load("")
	got := c.Get("es").T("position", "n", "3", "total", "12", "name", "Ubuntu")
	if got != "3 de 12, Ubuntu" {
		t.Fatal(got)
	}
	if c.Get("es").T("inexistente") != "inexistente" {
		t.Fatal("clave faltante")
	}
}

func TestFallbacks(t *testing.T) {
	c, _ := Load("")
	if c.Get("es-419").Code != "es" || c.Get("xx").Code != "es" {
		t.Fatal("fallback")
	}
	if c.Next("en").Code != "es" || c.Next("es").Code != "fr" || c.Next("pt").Code != "en" {
		t.Fatal("ciclo")
	}
}

func TestExtraDir(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "pt.json"), []byte(`{"code":"pt","name":"Português","voice":"pt-br","messages":{"top":"Início da lista."}}`), 0o644)
	os.WriteFile(filepath.Join(d, "es.json"), []byte(`{"code":"es","messages":{"top":"Arriba del todo."}}`), 0o644)
	os.WriteFile(filepath.Join(d, "roto.json"), []byte(`{`), 0o644)
	c, err := Load(d)
	if err != nil {
		t.Fatal(err)
	}
	if c.Get("pt").T("top") != "Início da lista." {
		t.Fatal("pt")
	}
	if c.Get("es").T("top") != "Arriba del todo." || c.Get("es").T("bottom") != "Fin de la lista." {
		t.Fatal("fusión es")
	}
}
