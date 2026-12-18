package images

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func touch(t *testing.T, root, rel string) {
	p := filepath.Join(root, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func paths(imgs []Image) []string {
	var out []string
	for _, i := range imgs {
		out = append(out, i.Path)
	}
	return out
}

func TestScan(t *testing.T) {
	r := t.TempDir()
	for _, f := range []string{
		"Zorin.iso", "iso/alpha.ISO", "iso/beta.img", "iso/notas.txt", "tools/shell.efi",
		"ventoy/ventoy.json", "bootvoice/bootvoice.iso", ".oculto/x.iso", "iso/.y.iso",
		"ignorar/.ventoyignore", "ignorar/z.iso", "vm/win.vhdx", "System Volume Information/a.iso",
	} {
		touch(t, r, f)
	}
	got, err := Scan(r, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/iso/alpha.ISO", "/iso/beta.img", "/vm/win.vhdx", "/Zorin.iso"}
	if !reflect.DeepEqual(paths(got), want) {
		t.Fatalf("%v", paths(got))
	}
	got, _ = Scan(r, Options{UEFI: true})
	if len(got) != 5 {
		t.Fatalf("UEFI: %v", paths(got))
	}
	got, _ = Scan(r, Options{SearchRoot: "/iso"})
	if !reflect.DeepEqual(paths(got), []string{"/iso/alpha.ISO", "/iso/beta.img"}) {
		t.Fatalf("raíz: %v", paths(got))
	}
}
