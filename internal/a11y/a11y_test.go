package a11y

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/agustinm411/bootvoice/internal/iso9660"
	"github.com/agustinm411/bootvoice/internal/ventoyjson"
)

// testISO es ../iso9660/testdata/rr.iso.gz: /boot/grub/grub.cfg
// ("set timeout=30\nmenuentry \"A\" {\n}\n"), /loader/loader.conf
// ("timeout 15\ndefault 01.conf\n") y /loader/entries/02-archiso-speech-linux.conf.
func testISO(t *testing.T) *iso9660.FS {
	t.Helper()
	f, err := os.Open("../iso9660/testdata/rr.iso.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(zr)
	fs, err := iso9660.Open(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func testRule(t *testing.T, js string, files fstest.MapFS) *Rule {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "r.json"), []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, f := range files {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, f.Data, 0o644)
	}
	rules, errs := LoadRules(dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return rules[0]
}

func TestBuiltinRules(t *testing.T) {
	rules, errs := LoadRules("")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	ids := map[string]bool{}
	for _, r := range rules {
		ids[r.ID] = true
	}
	for _, id := range []string{"arch", "debian-installer", "debian-live", "mint", "ubuntu-desktop", "fedora-workstation", "opensuse-agama", "windows"} {
		if !ids[id] {
			t.Errorf("falta la regla %s", id)
		}
	}
}

func TestUserRuleOverrides(t *testing.T) {
	r := testRule(t, `{"id":"arch","match":{"exists":["/nada"]}}`, nil)
	if r.ID != "arch" || len(r.Match.Exists) != 1 || r.Match.Exists[0] != "/nada" {
		t.Fatalf("la regla de la memoria no tiene prioridad: %+v", r)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "mala.json"), []byte(`{"id":"x","replace":[{"file":"/a","edits":[{"find":"("}]}]}`), 0o644)
	rules, errs := LoadRules(dir)
	if len(errs) != 1 || len(rules) == 0 {
		t.Fatalf("regla inválida: errs=%v reglas=%d", errs, len(rules))
	}
}

const ruleJSON = `{
  "id": "prueba",
  "match": {"exists": ["/loader/loader.conf"], "absent": ["/live"],
            "contains": [{"file": "/boot/grub/grub.cfg", "text": "menuentry \"A\""}]},
  "replace": [
    {"modes": ["uefi"], "file": "/loader/loader.conf", "img": 1,
     "edits": [{"find": "(?m)^timeout .*$", "replace": "timeout 1"},
               {"find": "(?m)^default (.*)$", "replace": "default x-$1"}]},
    {"file": "/boot/grub/grub.cfg",
     "edits": [{"require": "menuentry"},
               {"find": "\\{", "replace": "{ # {locale}", "count": 1},
               {"prepend": "# {lang}\n", "append": "# fin\n"}]}
  ],
  "inject": [{"modes": ["legacy"], "files": [{"path": "scripts/x/30a", "source": "f/s.sh", "mode": "0755"}]}]
}`

func TestPlan(t *testing.T) {
	r := testRule(t, ruleJSON, fstest.MapFS{"f/s.sh": {Data: []byte("echo {locale}\n")}})
	iso := testISO(t)
	if Find([]*Rule{r}, iso) != r {
		t.Fatal("la regla no reconoce la ISO")
	}
	v := Vars{Locale: "es_MX.UTF-8", Lang: "es"}

	p, err := MakePlan(r, iso, "/iso/a.iso", UEFI, v)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Speech() || len(p.Replace) != 2 || p.Inject != "" || len(p.Files) != 2 {
		t.Fatalf("plan UEFI: %+v", p)
	}
	if got := string(p.Files[0].Data); got != "timeout 1\ndefault x-01.conf\n" {
		t.Errorf("loader.conf: %q", got)
	}
	if got := string(p.Files[1].Data); got != "# es\nset timeout=30\nmenuentry \"A\" { # es_MX.UTF-8\n}\n# fin\n" {
		t.Errorf("grub.cfg: %q", got)
	}
	if p.Replace[0] != (ReplaceEntry{Org: "/loader/loader.conf", New: Dir + "/prueba-uefi-1-loader.conf", Img: 1}) {
		t.Errorf("entrada: %+v", p.Replace[0])
	}

	p, err = MakePlan(r, iso, "/iso/a.iso", Legacy, v)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Replace) != 1 || p.Inject != Dir+"/prueba-legacy-inject.tar.gz" {
		t.Fatalf("plan BIOS: %+v", p)
	}
	tr := tar.NewReader(gz(t, p.Files[1].Data))
	var got []string
	for {
		h, err := tr.Next()
		if err != nil {
			break
		}
		got = append(got, h.Name)
		if h.Name == "scripts/x/30a" {
			b, _ := io.ReadAll(tr)
			if string(b) != "echo es_MX.UTF-8\n" || h.Mode != 0o755 {
				t.Errorf("archivo inyectado: %q %o", b, h.Mode)
			}
		}
	}
	if strings.Join(got, ",") != "scripts/,scripts/x/,scripts/x/30a" {
		t.Errorf("tar: %v", got)
	}
	// Reproducible.
	p2, _ := MakePlan(r, iso, "/iso/a.iso", Legacy, v)
	if !bytes.Equal(p.Files[1].Data, p2.Files[1].Data) {
		t.Error("el tar no es reproducible")
	}
}

func gz(t *testing.T, b []byte) io.Reader {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return zr
}

func TestPlanFailsSafely(t *testing.T) {
	iso := testISO(t)
	r := testRule(t, `{"id":"x","replace":[{"file":"/loader/loader.conf","edits":[{"find":"no existe","replace":"y"}]}]}`, nil)
	if _, err := MakePlan(r, iso, "/a.iso", UEFI, Vars{}); err == nil {
		t.Error("un cambio que no encuentra su texto debe fallar")
	}
	r = testRule(t, `{"id":"x","replace":[{"file":"/loader/loader.conf","edits":[{"require":"no existe"}]}]}`, nil)
	if _, err := MakePlan(r, iso, "/a.iso", UEFI, Vars{}); err == nil {
		t.Error("require sin coincidencia debe fallar")
	}
	r = testRule(t, `{"id":"x","replace":[{"file":"/falta.cfg","edits":[]}]}`, nil)
	if _, err := MakePlan(r, iso, "/a.iso", UEFI, Vars{}); err == nil {
		t.Error("archivo inexistente debe fallar")
	}
	r = testRule(t, `{"id":"x","replace":[{"file":"/loader/loader.conf"},{"file":"/loader/loader.conf"},{"file":"/loader/loader.conf"}]}`, nil)
	if _, err := MakePlan(r, iso, "/a.iso", UEFI, Vars{}); err == nil {
		t.Error("más de 2 reemplazos debe fallar")
	}
	r = testRule(t, `{"id":"x","hint":"hint_x"}`, nil)
	p, err := MakePlan(r, iso, "/a.iso", UEFI, Vars{})
	if err != nil || p.Speech() {
		t.Errorf("regla solo con aviso: %+v %v", p, err)
	}
}

func usb(t *testing.T, ventoy string) string {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "ventoy"), 0o755)
	os.MkdirAll(filepath.Join(root, "bootvoice", "a11y", "rules"), 0o755)
	os.WriteFile(filepath.Join(root, "bootvoice", "a11y", "rules", "mia.json"), []byte("{}"), 0o644)
	if ventoy != "" {
		os.WriteFile(filepath.Join(root, "ventoy", "ventoy.json"), []byte(ventoy), 0o644)
	}
	return root
}

func readJSON(t *testing.T, root string) *ventoyjson.Value {
	v, err := ventoyjson.Load(filepath.Join(root, "ventoy", "ventoy.json"))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func plan(mode string) *Plan {
	return &Plan{Image: "/iso/a.iso", Mode: mode,
		Files:   []GenFile{{Name: "r-1-grub.cfg", Data: []byte("x")}, {Name: "r-inject.tar.gz", Data: []byte("y")}},
		Replace: []ReplaceEntry{{Org: "/boot/grub/grub.cfg", New: Dir + "/r-1-grub.cfg", Img: 1}},
		Inject:  Dir + "/r-inject.tar.gz"}
}

const userJSON = `{
    "control": [{"VTOY_DEFAULT_IMAGE": "F6>bootvoice"}],
    "conf_replace": [{"iso": "/iso/otra.iso", "org": "/a", "new": "/b"}],
    "theme": {"display_mode": "GUI"}
}`

func TestApplyAndCleanup(t *testing.T) {
	root := usb(t, userJSON)
	if err := Apply(root, plan(UEFI)); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(filepath.Join(root, "ventoy", "ventoy.json"))
	want := `{
    "control": [
        {
            "VTOY_DEFAULT_IMAGE": "F6>bootvoice"
        }
    ],
    "conf_replace": [
        {
            "iso": "/iso/otra.iso",
            "org": "/a",
            "new": "/b"
        },
        {
            "iso": "/iso/a.iso",
            "org": "/boot/grub/grub.cfg",
            "new": "/bootvoice/a11y/r-1-grub.cfg",
            "img": 1
        }
    ],
    "theme": {
        "display_mode": "GUI"
    },
    "injection": [
        {
            "image": "/iso/a.iso",
            "archive": "/bootvoice/a11y/r-inject.tar.gz"
        }
    ]
}
`
	if strings.TrimSpace(string(out)) != strings.TrimSpace(want) {
		t.Errorf("ventoy.json:\n%s", out)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "bootvoice", "a11y", "r-1-grub.cfg")); string(b) != "x" {
		t.Error("no se escribió el reemplazo")
	}
	// Aplicar otra vez no duplica.
	if err := Apply(root, plan(UEFI)); err != nil {
		t.Fatal(err)
	}
	if n := len(readJSON(t, root).Obj.Get("conf_replace").Arr); n != 2 {
		t.Errorf("entradas duplicadas: %d", n)
	}

	changed, err := Cleanup(root)
	if err != nil || !changed {
		t.Fatalf("Cleanup: %v %v", changed, err)
	}
	v := readJSON(t, root)
	if n := len(v.Obj.Get("conf_replace").Arr); n != 1 {
		t.Errorf("conf_replace del usuario: %d", n)
	}
	if v.Obj.Get("injection") != nil {
		t.Error("quedó injection vacío")
	}
	if _, err := os.Stat(filepath.Join(root, "bootvoice", "a11y", "r-1-grub.cfg")); err == nil {
		t.Error("no se borró el archivo generado")
	}
	if _, err := os.Stat(filepath.Join(root, "bootvoice", "a11y", "rules", "mia.json")); err != nil {
		t.Error("se borraron las reglas")
	}
	// Sin entradas propias, Cleanup no escribe.
	os.Remove(filepath.Join(root, "ventoy", "ventoy.json.bootvoice.bak"))
	if changed, _ := Cleanup(root); changed {
		t.Error("Cleanup escribió sin necesidad")
	}
	if _, err := os.Stat(filepath.Join(root, "ventoy", "ventoy.json.bootvoice.bak")); err == nil {
		t.Error("Cleanup reescribió ventoy.json")
	}
}

func TestApplyModeSection(t *testing.T) {
	root := usb(t, `{"conf_replace_uefi": [], "injection_legacy": []}`)
	if err := Apply(root, plan(UEFI)); err != nil {
		t.Fatal(err)
	}
	v := readJSON(t, root)
	if len(v.Obj.Get("conf_replace_uefi").Arr) != 1 || v.Obj.Get("conf_replace") != nil {
		t.Error("debía usar conf_replace_uefi")
	}
	if len(v.Obj.Get("injection").Arr) != 1 {
		t.Error("debía usar injection (no hay injection_uefi)")
	}
	Cleanup(root)
	v = readJSON(t, root)
	if v.Obj.Get("conf_replace_uefi") != nil || v.Obj.Get("injection_legacy") == nil {
		t.Errorf("limpieza por sección: %s", v.Marshal())
	}
}

func TestApplyRespectsUser(t *testing.T) {
	for _, js := range []string{
		`{"conf_replace": [{"iso": "/iso/a.iso", "org": "/x", "new": "/y"}]}`,
		`{"injection": [{"image": "/iso/a.iso", "archive": "/z.tar.gz"}]}`,
		`{"injection": [{"parent": "/iso", "archive": "/z.tar.gz"}]}`,
		`{"injection_uefi": [{"parent": "/iso/", "archive": "/z.tar.gz"}]}`,
	} {
		root := usb(t, js)
		if err := Apply(root, plan(UEFI)); !errors.Is(err, ErrUserConfig) {
			t.Errorf("%s: %v", js, err)
		}
		b, _ := os.ReadFile(filepath.Join(root, "ventoy", "ventoy.json"))
		if string(b) != js {
			t.Errorf("se modificó ventoy.json: %s", b)
		}
	}
	// Una inyección del usuario para otro modo no molesta.
	root := usb(t, `{"injection_legacy": [{"parent": "/iso", "archive": "/z.tar.gz"}]}`)
	if err := Apply(root, plan(UEFI)); err != nil {
		t.Errorf("modo distinto: %v", err)
	}
}

func TestApplyInvalidJSON(t *testing.T) {
	root := usb(t, `{"control": [`)
	if err := Apply(root, plan(UEFI)); err == nil {
		t.Error("ventoy.json inválido debe fallar")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "ventoy", "ventoy.json")); string(b) != `{"control": [` {
		t.Error("se tocó un ventoy.json inválido")
	}
}

// Con BOOTVOICE_TEST_ISOS=DIR se prueban las reglas incluidas con ISOs reales.
func TestRealISOs(t *testing.T) {
	dir := os.Getenv("BOOTVOICE_TEST_ISOS")
	if dir == "" {
		t.Skip("BOOTVOICE_TEST_ISOS no definido")
	}
	rules, _ := LoadRules("")
	v := Vars{Locale: "es_MX.UTF-8", Lang: "es"}
	cases := []struct {
		iso, rule, mode string
		want            []string // textos que debe tener cada archivo de reemplazo
		inject          bool
	}{
		{"arch.iso", "arch", Legacy, []string{"DEFAULT archspeech\n"}, false},
		{"arch.iso", "arch", UEFI, []string{"default 02-archiso-speech-linux.conf\n"}, false},
		{"debian.iso", "debian-installer", Legacy, []string{"timeout 20\n"}, false},
		{"debian.iso", "debian-installer", UEFI, []string{"set default=\"Install with speech synthesis\"\n"}, false},
		{"ubuntu.iso", "ubuntu-desktop", UEFI, []string{"locale=es_MX.UTF-8 ---"}, true},
		{"ubuntu.iso", "ubuntu-desktop", Legacy, []string{"set timeout=2\n"}, true},
		{"mint.iso", "mint", UEFI, []string{"locale=es_MX.UTF-8 iso-scan"}, true},
		{"mint.iso", "mint", Legacy, []string{"timeout 20\n"}, true},
		{"debian-gnome.iso", "debian-live", UEFI, []string{"set timeout=2\n"}, true},
		{"debian-gnome.iso", "debian-live", Legacy, []string{"locales=es_MX.UTF-8", "timeout 20\n"}, true},
	}
	for _, c := range cases {
		file := filepath.Join(dir, c.iso)
		if _, err := os.Stat(file); err != nil {
			t.Logf("sin %s", c.iso)
			continue
		}
		p, st, err := Inspect(rules, file, "/iso/"+c.iso, c.mode, v)
		if err != nil || st.Rule != c.rule || !st.Speech {
			t.Errorf("%s %s: %+v %v", c.iso, c.mode, st, err)
			continue
		}
		for i, w := range c.want {
			if !strings.Contains(string(p.Files[i].Data), w) {
				t.Errorf("%s %s: falta %q", c.iso, c.mode, w)
			}
		}
		if (p.Inject != "") != c.inject {
			t.Errorf("%s %s: inyección %q", c.iso, c.mode, p.Inject)
		}
	}
}
