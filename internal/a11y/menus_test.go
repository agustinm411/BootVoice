package a11y

import (
	"archive/tar"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agustinm411/bootvoice/internal/i18n"
)

// dirImage es una ISO de prueba: un directorio con los menús reales de la ISO
// y archivos vacíos en lugar de los grandes (testdata/isos, ver su README).
type dirImage string

func (d dirImage) Exists(p string) bool {
	_, err := os.Stat(filepath.Join(string(d), filepath.FromSlash(p)))
	return err == nil
}

func (d dirImage) ReadFile(p string, max int64) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(string(d), filepath.FromSlash(p)))
	if err == nil && int64(len(b)) > max {
		return nil, errors.New("demasiado grande")
	}
	return b, err
}

// Cada ISO de testdata/isos debe reconocerse con su regla y dar los menús
// esperados en cada modo.
func TestRulesOnRealMenus(t *testing.T) {
	rules, errs := LoadRules("")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	v := Vars{Locale: "es_MX.UTF-8", Lang: "es"}
	type want struct {
		files  map[string][]string // archivo de la ISO -> textos esperados
		inject []string            // archivos del tar
	}
	casper := []string{"scripts/casper-bottom/30accessibility"}
	live := []string{"scripts/live-bottom/bootvoice-a11y", "scripts/live-bottom/ORDER"}
	cases := []struct {
		iso, rule, hint string
		modes           map[string]want // vacío: sin voz
	}{
		{"arch", "arch", "", map[string]want{
			Legacy: {files: map[string][]string{"/boot/syslinux/archiso_sys.cfg": {"DEFAULT archspeech\n"}}},
			UEFI:   {files: map[string][]string{"/loader/loader.conf": {"default 02-archiso-speech-linux.conf\n"}}},
		}},
		{"debian-netinst", "debian-installer", "", map[string]want{
			Legacy: {files: map[string][]string{"/isolinux/spkgtk.cfg": {"timeout 20\n"}}},
			UEFI:   {files: map[string][]string{"/boot/grub/grub.cfg": {"set default=\"Install with speech synthesis\"\n"}}},
		}},
		{"ubuntu", "ubuntu-desktop", "", map[string]want{
			Legacy: {files: map[string][]string{"/boot/grub/grub.cfg": {"set timeout=2\n", "locale=es_MX.UTF-8 ---"}}, inject: casper},
			UEFI:   {files: map[string][]string{"/boot/grub/grub.cfg": {"set timeout=2\n", "locale=es_MX.UTF-8 ---"}}, inject: casper},
		}},
		{"mint", "mint", "", map[string]want{
			Legacy: {files: map[string][]string{"/isolinux/live.cfg": {"timeout 20\n", "hostname=mint locale=es_MX.UTF-8 quiet splash"}}, inject: casper},
			UEFI:   {files: map[string][]string{"/boot/grub/grub.cfg": {"set timeout=2\n", "hostname=mint locale=es_MX.UTF-8 iso-scan"}}, inject: casper},
		}},
		{"debian-gnome", "debian-live", "", map[string]want{
			Legacy: {files: map[string][]string{
				"/isolinux/live.cfg":     {"append boot=live components locales=es_MX.UTF-8 quiet splash"},
				"/isolinux/isolinux.cfg": {"timeout 20\n"},
			}, inject: live},
			UEFI: {files: map[string][]string{"/boot/grub/grub.cfg": {"set timeout=2\n", "locales=es_MX.UTF-8 quiet splash findiso"}}, inject: live},
		}},
		{"fedora", "fedora-workstation", "hint_gnome_orca", nil},
		{"opensuse", "opensuse-agama", "hint_no_reader", nil},
	}
	for _, c := range cases {
		img := dirImage(filepath.Join("testdata", "isos", c.iso))
		r := Find(rules, img)
		if r == nil || r.ID != c.rule || r.Hint != c.hint {
			t.Errorf("%s: regla %v, esperaba %s", c.iso, r, c.rule)
			continue
		}
		for _, mode := range []string{Legacy, UEFI} {
			p, err := MakePlan(r, img, "/iso/"+c.iso+".iso", mode, v)
			if err != nil {
				t.Errorf("%s %s: %v", c.iso, mode, err)
				continue
			}
			w, ok := c.modes[mode]
			if p.Speech() != ok {
				t.Errorf("%s %s: voz=%v", c.iso, mode, p.Speech())
				continue
			}
			if len(p.Replace) != len(w.files) {
				t.Errorf("%s %s: %d reemplazos, esperaba %d", c.iso, mode, len(p.Replace), len(w.files))
				continue
			}
			for i, re := range p.Replace {
				texts, ok := w.files[re.Org]
				if !ok {
					t.Errorf("%s %s: reemplazo inesperado %s", c.iso, mode, re.Org)
					continue
				}
				data := string(p.Files[i].Data)
				for _, s := range texts {
					if !strings.Contains(data, s) {
						t.Errorf("%s %s %s: falta %q", c.iso, mode, re.Org, s)
					}
				}
			}
			var got []string
			if p.Inject != "" {
				tr := tar.NewReader(gz(t, p.Files[len(p.Files)-1].Data))
				for {
					h, err := tr.Next()
					if err != nil {
						break
					}
					if h.Typeflag == tar.TypeReg {
						got = append(got, h.Name)
					}
				}
			}
			if strings.Join(got, ",") != strings.Join(w.inject, ",") {
				t.Errorf("%s %s: inyección %v, esperaba %v", c.iso, mode, got, w.inject)
			}
		}
	}
}

// Cada aviso de las reglas incluidas existe en todos los idiomas incluidos.
func TestBuiltinHints(t *testing.T) {
	rules, _ := LoadRules("")
	cat, err := i18n.Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		if r.Hint == "" {
			continue
		}
		for _, code := range cat.Codes() {
			if _, ok := cat.Get(code).Messages[r.Hint]; !ok {
				t.Errorf("regla %s: falta %q en %s", r.ID, r.Hint, code)
			}
		}
	}
}

// Los scripts inyectados son sh válido.
func TestBuiltinScripts(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sin sh")
	}
	rules, _ := LoadRules("")
	seen := map[string]bool{}
	for _, r := range rules {
		for _, in := range r.Inject {
			for _, f := range in.Files {
				if f.Mode != "0755" || seen[f.Source] {
					continue
				}
				seen[f.Source] = true
				b, err := builtin.ReadFile(path.Join("rules", f.Source))
				if err != nil {
					t.Errorf("%s: %v", f.Source, err)
					continue
				}
				cmd := exec.Command(sh, "-n")
				cmd.Stdin = strings.NewReader(string(b))
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("%s: %v %s", f.Source, err, out)
				}
			}
		}
	}
	if len(seen) == 0 {
		t.Error("no se revisó ningún script")
	}
}
