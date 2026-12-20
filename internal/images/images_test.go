package images

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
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
		"ventoy/ventoy.json", "speech-enabled-boot/speech-enabled-boot.iso", ".oculto/x.iso", "iso/.y.iso",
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

func TestScanOther(t *testing.T) {
	r := t.TempDir()
	for _, p := range []string{
		"a.iso", "Windows/x.iso", "Users/ana/AppData/Local/y.iso", "Users/ana/Downloads/ubuntu.iso",
		"Users/ana/Downloads/viejas/2020/z.iso", "EFI/Boot/bootx64.efi", "boot/initrd.img",
	} {
		f := filepath.Join(r, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, nil, 0o644)
	}
	got, err := Scan(r, Options{UEFI: true, Other: true, MaxDepth: 4})
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, i := range got {
		paths = append(paths, i.Path)
	}
	if strings.Join(paths, " ") != "/a.iso /Users/ana/Downloads/ubuntu.iso" {
		t.Fatal(paths)
	}
	os.WriteFile(filepath.Join(r, ".ventoyignore"), nil, 0o644)
	if got, _ := Scan(r, Options{Other: true}); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestDrivePath(t *testing.T) {
	s := DrivePath("01d2a3b4c5d6e7f8", "/Users/ana/Downloads/x y.iso")
	u, p, ok := ParseDrivePath(s)
	if !ok || u != "01d2a3b4c5d6e7f8" || p != "/Users/ana/Downloads/x y.iso" {
		t.Fatal(u, p, ok)
	}
	if _, _, ok := ParseDrivePath("/iso/x.iso"); ok {
		t.Fatal("ruta de la memoria")
	}
	if VentoyType(p) != "iso" || VentoyType("/a.VHDX") != "vhd" {
		t.Fatal("tipo")
	}
}
