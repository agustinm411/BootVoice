package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinComplete(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	es, en := c.Get("es"), c.Get("en")
	if es.Code != "es" || en.Code != "en" {
		t.Fatal("faltan idiomas")
	}
	// Todo mensaje en español debe existir en inglés y viceversa.
	for k := range es.Messages {
		if _, ok := en.Messages[k]; !ok {
			t.Errorf("en: falta %q", k)
		}
	}
	for k := range en.Messages {
		if _, ok := es.Messages[k]; !ok {
			t.Errorf("es: falta %q", k)
		}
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
	if c.Next("es").Code != "en" || c.Next("en").Code != "es" {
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
