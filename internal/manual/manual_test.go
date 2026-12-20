package manual

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got := Parse("# Título\n\nUno **dos**\ntres.\n\n## Sección\n\n- Ítem [enlace](http://x).\n- `código`\n\n```bash\nsudo ./install.sh /dev/sdX\n```\n")
	want := []Section{
		{Title: "Título", Paragraphs: []string{"Uno dos tres."}},
		{Title: "Sección", Paragraphs: []string{"Ítem enlace.", "código", "sudo ./install.sh /dev/sdX"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%#v", got)
	}
}

// Los cuatro manuales tienen las mismas secciones, la versión actual, y
// ningún elemento que se lea mal en voz alta.
func TestManuals(t *testing.T) {
	v, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(v))
	langs := Languages()
	if strings.Join(langs, ",") != "en,es,fr,pt" {
		t.Fatalf("idiomas: %v", langs)
	}
	ref := For("es")
	for _, l := range langs {
		src := Source(l)
		secs := For(l)
		if len(secs) != len(ref) {
			t.Errorf("%s: %d secciones, español %d", l, len(secs), len(ref))
		}
		for i, s := range secs {
			if s.Title == "" || len(s.Paragraphs) == 0 {
				t.Errorf("%s: sección %d vacía (%q)", l, i+1, s.Title)
			}
		}
		if !strings.Contains(src, version) {
			t.Errorf("%s: no menciona la versión %s", l, version)
		}
		for _, bad := range []string{"|---", "<", "bootvoice.iso", "TODO"} {
			if strings.Contains(src, bad) {
				t.Errorf("%s: contiene %q", l, bad)
			}
		}
	}
	if Source("xx") != Source("en") {
		t.Error("un idioma sin manual debe usar el inglés")
	}
}
