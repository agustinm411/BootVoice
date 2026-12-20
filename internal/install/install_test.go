package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agustinm411/speech-enabled-boot/internal/a11y"
	"github.com/agustinm411/speech-enabled-boot/internal/grubenv"
	"github.com/agustinm411/speech-enabled-boot/internal/ventoyjson"
)

func srcFiles(t *testing.T) (iso, cfg string) {
	d := t.TempDir()
	iso = filepath.Join(d, "speech-enabled-boot.iso")
	cfg = filepath.Join(d, "ventoy_grub.cfg")
	os.WriteFile(iso, []byte("ISO"), 0o644)
	os.WriteFile(cfg, []byte("# "+Marker+"\n"), 0o644)
	return
}

const userJSON = `{"control":[{"VTOY_DEFAULT_IMAGE":"/iso/x.iso"}],"theme":{"file":"/t.txt"}}`

func TestInstallUninstallRoundTrip(t *testing.T) {
	root := t.TempDir()
	iso, cfg := srcFiles(t)
	p := Paths{root}
	os.MkdirAll(p.VentoyDir(), 0o755)
	os.WriteFile(p.VentoyJSON(), []byte(userJSON), 0o644)
	os.WriteFile(p.GrubCfg(), []byte("menuentry usuario {}\n"), 0o644)

	if err := Install(root, iso, cfg); err != nil {
		t.Fatal(err)
	}
	// Segunda instalación (actualización): no debe perder el estado previo.
	if err := Install(root, iso, cfg); err != nil {
		t.Fatal(err)
	}
	v, _ := ventoyjson.Load(p.VentoyJSON())
	if ventoyjson.ControlValue(v, "VTOY_DEFAULT_IMAGE") != ventoyjson.Hook {
		t.Fatal("sin gancho")
	}
	if b, _ := os.ReadFile(p.UserCfg()); string(b) != "menuentry usuario {}\n" {
		t.Fatal("no se conservó el cfg del usuario")
	}
	e, err := grubenv.Load(p.GrubEnv())
	if err != nil || e.Get("bv_next") != "" {
		t.Fatal("grubenv")
	}
	if _, err := os.Stat(p.Config()); err != nil {
		t.Fatal("falta speech-enabled-boot.json")
	}
	if err := SetNext(root, "/iso/x.iso"); err != nil {
		t.Fatal(err)
	}
	// Entrada de voz one-shot que dejó una versión anterior: la desinstalación
	// también la quita.
	os.MkdirAll(a11y.LocalDir(root), 0o755)
	os.WriteFile(filepath.Join(a11y.LocalDir(root), "x-1-grub.cfg"), []byte("x"), 0o644)
	if err := ventoyjson.UpdateFile(p.VentoyJSON(), func(v *ventoyjson.Value) error {
		v.Obj.Set("conf_replace", &ventoyjson.Value{IsArr: true, Arr: []*ventoyjson.Value{{Obj: &ventoyjson.Object{Members: []ventoyjson.Member{
			{Key: "iso", Value: ventoyjson.String("/iso/x.iso")},
			{Key: "org", Value: ventoyjson.String("/boot/grub/grub.cfg")},
			{Key: "new", Value: ventoyjson.String(a11y.Dir + "/x-1-grub.cfg")},
		}}}}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := Uninstall(root); err != nil {
		t.Fatal(err)
	}
	v, _ = ventoyjson.Load(p.VentoyJSON())
	orig, _ := ventoyjson.Parse([]byte(userJSON))
	if string(v.Marshal()) != string(orig.Marshal()) {
		t.Fatalf("ventoy.json no restaurado:\n%s", v.Marshal())
	}
	if b, _ := os.ReadFile(p.GrubCfg()); string(b) != "menuentry usuario {}\n" {
		t.Fatal("cfg del usuario no restaurado")
	}
	if _, err := os.Stat(p.Dir()); err == nil {
		t.Fatal("quedó /speech-enabled-boot")
	}
}

func TestInstallFreshVentoy(t *testing.T) {
	root := t.TempDir()
	iso, cfg := srcFiles(t)
	if err := Install(root, iso, cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Paths{root}.VentoyJSON())
	if !strings.Contains(string(b), "F6>speech-enabled-boot") {
		t.Fatal(string(b))
	}
	Uninstall(root)
	b, _ = os.ReadFile(Paths{root}.VentoyJSON())
	if strings.TrimSpace(string(b)) != "{}" {
		t.Fatal(string(b))
	}
	if _, err := os.Stat(Paths{root}.GrubCfg()); err == nil {
		t.Fatal("quedó ventoy_grub.cfg")
	}
}

func TestInstallRefusesBadJSON(t *testing.T) {
	root := t.TempDir()
	iso, cfg := srcFiles(t)
	p := Paths{root}
	os.MkdirAll(p.VentoyDir(), 0o755)
	os.WriteFile(p.VentoyJSON(), []byte("{roto"), 0o644)
	if err := Install(root, iso, cfg); err == nil {
		t.Fatal("se esperaba error")
	}
	if _, err := os.Stat(p.Dir()); err == nil {
		t.Fatal("no debía copiar nada")
	}
}

func TestInstallRefusesWrongCfg(t *testing.T) {
	root := t.TempDir()
	iso, _ := srcFiles(t)
	bad := filepath.Join(t.TempDir(), "x.cfg")
	os.WriteFile(bad, []byte("otra cosa"), 0o644)
	if err := Install(root, iso, bad); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestUninstallRefusesForeignDir(t *testing.T) {
	root := t.TempDir()
	p := Paths{root}
	os.MkdirAll(p.Dir(), 0o755)
	os.WriteFile(filepath.Join(p.Dir(), "mis-notas.txt"), []byte("x"), 0o644)
	if err := Uninstall(root); err == nil {
		t.Fatal("se esperaba error")
	}
	if _, err := os.Stat(filepath.Join(p.Dir(), "mis-notas.txt")); err != nil {
		t.Fatal("borró una carpeta ajena")
	}
}

// Una memoria con la versión anterior (Bootvoice): la instalación migra la
// configuración, los idiomas y los valores previos de ventoy.json, y borra lo
// antiguo. La desinstalación posterior restaura ventoy.json como era antes
// de la versión anterior.
func TestMigrateLegacy(t *testing.T) {
	root := t.TempDir()
	iso, cfg := srcFiles(t)
	p, old := Paths{root}, legacy{root}
	os.MkdirAll(p.VentoyDir(), 0o755)
	os.MkdirAll(old.Lang(), 0o755)
	os.WriteFile(old.ISO(), []byte("OLD"), 0o644)
	os.WriteFile(old.State(), []byte(`{"previous_default_image":{"control":"/iso/x.iso"}}`), 0o644)
	os.WriteFile(filepath.Join(old.Lang(), "it.json"), []byte(`{"code":"it"}`), 0o644)
	os.WriteFile(old.Config(), []byte(`{"language":"en","rate":200}`), 0o644)
	os.WriteFile(p.GrubCfg(), []byte("# "+LegacyMarker+"\n"), 0o644)
	os.WriteFile(p.VentoyJSON(), []byte(`{"control":[{"VTOY_DEFAULT_IMAGE":"F6>bootvoice"}],"menu_alias":[{"image":"/bootvoice/bootvoice.iso","alias":"Bootvoice"}],"theme":{"file":"/t.txt"}}`), 0o644)
	if !HasLegacy(root) {
		t.Fatal("no se detectó la versión anterior")
	}
	if err := Install(root, iso, cfg); err != nil {
		t.Fatal(err)
	}
	if HasLegacy(root) {
		t.Fatal("quedó la versión anterior")
	}
	if _, err := os.Stat(old.Config()); err == nil {
		t.Fatal("quedó bootvoice.json")
	}
	if b, _ := os.ReadFile(p.Config()); !strings.Contains(string(b), `"rate":200`) {
		t.Fatalf("configuración no migrada: %s", b)
	}
	if _, err := os.Stat(filepath.Join(p.Lang(), "it.json")); err != nil {
		t.Fatal("idioma agregado no migrado")
	}
	if _, err := os.Stat(p.UserCfg()); err == nil {
		t.Fatal("el ventoy_grub.cfg anterior se tomó como del usuario")
	}
	b, _ := os.ReadFile(p.VentoyJSON())
	if strings.Contains(string(b), "bootvoice") || !strings.Contains(string(b), ventoyjson.Hook) || !strings.Contains(string(b), ventoyjson.ImagePath) {
		t.Fatalf("ventoy.json mal migrado: %s", b)
	}
	if err := Uninstall(root); err != nil {
		t.Fatal(err)
	}
	v, _ := ventoyjson.Load(p.VentoyJSON())
	if got := ventoyjson.ControlValue(v, "VTOY_DEFAULT_IMAGE"); got != "/iso/x.iso" {
		t.Fatalf("valor previo no restaurado: %q", got)
	}
}
