package winsetup

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/agustinm411/speech-enabled-boot/internal/install"
)

const (
	mib = int64(1 << 20)
	gb  = int64(1000000000)
)

type fakePlatform struct {
	disks   []Disk
	after   []Disk // discos después de RunElevated
	runs    []string
	runErr  error
	runFunc func(dir string)
	sleeps  int
}

func (f *fakePlatform) Disks() ([]Disk, error) {
	return append([]Disk(nil), f.disks...), nil
}

func (f *fakePlatform) RunElevated(exe, params, dir string, tick func()) (uint32, error) {
	f.runs = append(f.runs, filepath.Base(exe)+" "+params)
	if f.runErr != nil {
		return 0, f.runErr
	}
	if f.runFunc != nil {
		f.runFunc(dir)
	}
	tick()
	if f.after != nil {
		f.disks = f.after
	}
	return 0, nil
}

func (f *fakePlatform) Sleep(time.Duration) { f.sleeps++ }

// ventoyDisk arma un disco con Ventoy cuya partición de datos es root.
func ventoyDisk(n int, product, root string, size int64) Disk {
	dataLen := size - ventoyDataOffset - ventoyEFISize - mib
	return Disk{
		Number: n, Vendor: "SanDisk", Product: product, Size: size, USB: true,
		Parts: []Part{
			{Offset: ventoyDataOffset, Length: dataLen},
			{Offset: ventoyDataOffset + dataLen, Length: ventoyEFISize, Name: "VTOYEFI"},
		},
		Volumes: []Volume{
			{Path: `\\?\Volume{d}\`, Letters: []string{root}, Label: "Ventoy", FS: "exFAT",
				Offset: ventoyDataOffset, Length: dataLen},
			{Path: `\\?\Volume{e}\`, Label: "VTOYEFI", FS: "FAT",
				Offset: ventoyDataOffset + dataLen, Length: ventoyEFISize},
		},
		VentoyVersion: "1.1.19",
	}
}

func systemDisk() Disk {
	return Disk{Number: 0, Vendor: "Samsung", Product: "SSD 980", Size: 500 * gb, System: true,
		Parts:   []Part{{Offset: mib, Length: 100 * mib}, {Offset: 101 * mib, Length: 400 * gb}},
		Volumes: []Volume{{Path: `\\?\Volume{c}\`, Letters: []string{`C:\`}, Offset: 101 * mib, Length: 400 * gb}}}
}

// setup crea la carpeta del programa con speech-enabled-boot.iso y ventoy_grub.cfg.
func setup(t *testing.T, p Platform, input string) (*App, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "speech-enabled-boot.iso"), []byte("iso"), 0o644)
	os.WriteFile(filepath.Join(dir, "ventoy_grub.cfg"), []byte("# "+install.Marker+"\n"), 0o644)
	out := &bytes.Buffer{}
	return &App{P: p, In: bufio.NewReader(strings.NewReader(input)), Out: out, Lang: "es",
		Dir: dir, Version: "test"}, out
}

func TestVentoyDetection(t *testing.T) {
	root := t.TempDir()
	d := ventoyDisk(1, "Ultra", root, 32*gb)
	if data, efi, ok := d.Ventoy(); !ok || data.Root() != root || efi == nil {
		t.Fatalf("GPT: %v %v %v", data, efi, ok)
	}
	// MBR: VTOYEFI es de tipo 0xEF, sin nombre; Windows puede no mostrarla.
	m := d
	m.Parts = []Part{d.Parts[0], {Offset: d.Parts[1].Offset, Length: ventoyEFISize, MBRType: 0xEF}}
	m.Volumes = m.Volumes[:1]
	if data, efi, ok := m.Ventoy(); !ok || efi != nil || data == nil {
		t.Fatalf("MBR: %v %v %v", data, efi, ok)
	}
	// Sin tabla de particiones: por la etiqueta del volumen.
	l := d
	l.Parts = nil
	if _, _, ok := l.Ventoy(); !ok {
		t.Fatal("etiqueta VTOYEFI no reconocida")
	}
	// Segunda partición de otro tamaño o nombre: no es Ventoy.
	o := d
	o.Parts = []Part{d.Parts[0], {Offset: d.Parts[1].Offset, Length: 64 * mib, Name: "VTOYEFI"}}
	if _, _, ok := o.Ventoy(); ok {
		t.Fatal("64 MiB no debería ser Ventoy")
	}
	o.Parts = []Part{d.Parts[0], {Offset: d.Parts[1].Offset, Length: ventoyEFISize, Name: "EFI"}}
	if _, _, ok := o.Ventoy(); ok {
		t.Fatal("nombre EFI no debería ser Ventoy")
	}
	if _, _, ok := systemDisk().Ventoy(); ok {
		t.Fatal("disco de sistema detectado como Ventoy")
	}
}

func TestInstallOne(t *testing.T) {
	root := t.TempDir()
	p := &fakePlatform{disks: []Disk{systemDisk(), ventoyDisk(1, "Ultra", root, 32*gb)}}
	a, out := setup(t, p, "s\n")
	if err := a.Install("", false, false); err != nil {
		t.Fatal(err, out)
	}
	if !HasInstall(root) {
		t.Fatal("no se instaló")
	}
	for _, w := range []string{"Encontré una memoria con Ventoy", "Disco 1: SanDisk Ultra, 32 GB, USB, Ventoy 1.1.19 en " + root + ", sin Speech-Enabled Boot", "Listo. Speech-Enabled Boot quedó instalado"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("falta %q en:\n%s", w, out)
		}
	}
	if strings.Contains(out.String(), "Disco 0") {
		t.Error("se ofreció el disco de Windows")
	}
}

func TestInstallCancel(t *testing.T) {
	root := t.TempDir()
	p := &fakePlatform{disks: []Disk{ventoyDisk(1, "Ultra", root, 32*gb)}}
	a, out := setup(t, p, "n\n")
	if err := a.Install("", false, false); err != nil {
		t.Fatal(err)
	}
	if HasInstall(root) || !strings.Contains(out.String(), "Cancelado") {
		t.Fatalf("debió cancelar:\n%s", out)
	}
}

func TestInstallChooseAmongMany(t *testing.T) {
	r1, r2 := t.TempDir(), t.TempDir()
	p := &fakePlatform{disks: []Disk{ventoyDisk(2, "Ultra", r1, 32*gb), ventoyDisk(1, "Cruzer", r2, 16*gb)}}
	a, out := setup(t, p, "2\ns\n")
	if err := a.Install("", false, false); err != nil {
		t.Fatal(err, out)
	}
	// La lista va por número de disco: 1 (Cruzer), 2 (Ultra).
	if !HasInstall(r1) || HasInstall(r2) {
		t.Fatalf("se instaló en la memoria equivocada:\n%s", out)
	}
	if !strings.Contains(out.String(), "Encontré 2 memorias") {
		t.Error(out)
	}
}

func TestInstallNoVentoy(t *testing.T) {
	p := &fakePlatform{disks: []Disk{systemDisk(), {Number: 3, Product: "Kingston", Size: 16 * gb, USB: true}}}
	a, out := setup(t, p, "")
	if err := a.Install("", false, false); !errors.Is(err, ErrReported) {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No encontré ninguna memoria con Ventoy") {
		t.Error(out)
	}
}

func TestInstallTarget(t *testing.T) {
	root := t.TempDir()
	p := &fakePlatform{disks: []Disk{ventoyDisk(1, "Ultra", root, 32*gb)}}
	a, out := setup(t, p, "")
	if err := a.Install(t.TempDir(), true, false); !errors.Is(err, ErrReported) {
		t.Fatalf("un destino que no es Ventoy debe rechazarse: %v\n%s", err, out)
	}
	if err := a.Install(root, true, false); err != nil || !HasInstall(root) {
		t.Fatal(err, out)
	}
	// -force: cualquier carpeta (pruebas con Wine).
	other := t.TempDir()
	if err := a.Install(other, true, true); err != nil || !HasInstall(other) {
		t.Fatal(err, out)
	}
}

func TestInstallMissingFiles(t *testing.T) {
	p := &fakePlatform{}
	a, out := setup(t, p, "")
	os.Remove(filepath.Join(a.Dir, "speech-enabled-boot.iso"))
	if err := a.Install("", false, false); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "Falta el archivo") {
		t.Fatal(err, out)
	}
}

func TestUninstall(t *testing.T) {
	r1, r2 := t.TempDir(), t.TempDir()
	p := &fakePlatform{disks: []Disk{ventoyDisk(1, "Ultra", r1, 32*gb), ventoyDisk(2, "Cruzer", r2, 16*gb)}}
	a, out := setup(t, p, "")
	if err := a.Install(r2, true, false); err != nil {
		t.Fatal(err)
	}
	// Solo la memoria con Speech-Enabled Boot se ofrece: no hay que elegir.
	a.In = bufio.NewReader(strings.NewReader("s\n"))
	if err := a.Uninstall("", false, false); err != nil {
		t.Fatal(err, out)
	}
	if HasInstall(r2) || !strings.Contains(out.String(), "Speech-Enabled Boot se quitó") {
		t.Fatal(out)
	}
	a.In = bufio.NewReader(strings.NewReader(""))
	if err := a.Uninstall("", false, false); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "ninguna memoria con Speech-Enabled Boot") {
		t.Fatal(err, out)
	}
}

func TestStatus(t *testing.T) {
	root := t.TempDir()
	p := &fakePlatform{disks: []Disk{systemDisk(), ventoyDisk(1, "Ultra", root, 32*gb),
		{Number: 3, Vendor: "Kingston", Product: "DataTraveler", Size: 15500 * mib, USB: true}}}
	a, out := setup(t, p, "")
	a.Lang = "en"
	if err := a.Status(); err != nil {
		t.Fatal(err)
	}
	want := "Drives found:\nDisk 1: SanDisk Ultra, 32 GB, USB, Ventoy 1.1.19 on " + root + ", without Speech-Enabled Boot\nDisk 3: Kingston DataTraveler, 16.3 GB, USB, without Ventoy\n"
	if !strings.HasSuffix(out.String(), want) {
		t.Fatalf("got:\n%s\nwant suffix:\n%s", out, want)
	}
}

// Una memoria con la versión anterior se anuncia como tal y la opción 1 la
// actualiza.
func TestStatusAndUpdateLegacy(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "bootvoice"), 0o755)
	os.WriteFile(filepath.Join(root, "bootvoice", "bootvoice.iso"), []byte("OLD"), 0o644)
	p := &fakePlatform{disks: []Disk{systemDisk(), ventoyDisk(1, "Ultra", root, 32*gb)}}
	a, out := setup(t, p, "s\n")
	if err := a.Status(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "con la versión anterior, Bootvoice; la opción 1 la actualiza") {
		t.Fatal(out.String())
	}
	if err := a.Install("", false, false); err != nil {
		t.Fatal(err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "bootvoice")); err == nil || !HasInstall(root) {
		t.Fatal("no se actualizó la versión anterior")
	}
}

// ventoyApp prepara una carpeta con Ventoy2Disk.exe como en el ZIP oficial
// descomprimido con el Explorador.
func ventoyApp(t *testing.T, p *fakePlatform, input string) (*App, *bytes.Buffer, string) {
	a, out := setup(t, p, input)
	vdir := filepath.Join(a.Dir, "ventoy-1.1.19-windows", "ventoy-1.1.19")
	os.MkdirAll(vdir, 0o755)
	os.WriteFile(filepath.Join(vdir, "Ventoy2Disk.exe"), []byte("MZ"), 0o644)
	a.VolumeWait = 10 * time.Second
	return a, out, vdir
}

func TestVentoyFresh(t *testing.T) {
	root := t.TempDir()
	blank := Disk{Number: 2, Vendor: "Kingston", Product: "DataTraveler", Size: 32 * gb, USB: true}
	p := &fakePlatform{disks: []Disk{systemDisk(), blank}}
	after := ventoyDisk(2, "", root, 32*gb)
	after.Vendor, after.Product = "Kingston", "DataTraveler"
	p.after = []Disk{systemDisk(), after}
	p.runFunc = func(dir string) {
		os.WriteFile(filepath.Join(dir, cliPercent), []byte("60"), 0o644)
		os.WriteFile(filepath.Join(dir, cliDone), []byte("0\n"), 0o644)
	}
	a, out, _ := ventoyApp(t, p, "2\nBORRAR\n")
	if err := a.Ventoy(VentoyOpts{GPT: true}); err != nil {
		t.Fatal(err, out)
	}
	if len(p.runs) != 1 || p.runs[0] != "Ventoy2Disk.exe VTOYCLI /I /PhyDrive:2 /GPT" {
		t.Fatalf("runs: %v", p.runs)
	}
	for _, w := range []string{"Se usará Ventoy 1.1.19", "Disco 2: Kingston DataTraveler, 32 GB, USB, sin Ventoy",
		"Atención: se borrarán todos los datos del disco 2: Kingston DataTraveler, 32 GB.",
		"Avance: 50 por ciento.", "Ventoy quedó instalado en el disco 2.", "Speech-Enabled Boot quedó instalado"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("falta %q en:\n%s", w, out)
		}
	}
	if strings.Contains(out.String(), "Disco 0") {
		t.Error("se ofreció el disco de Windows")
	}
	if !HasInstall(root) {
		t.Fatal("Speech-Enabled Boot no se instaló después de Ventoy")
	}
}

func TestVentoyWrongWord(t *testing.T) {
	p := &fakePlatform{disks: []Disk{{Number: 2, Product: "X", Size: 8 * gb, USB: true}}}
	for _, in := range []string{"2\nborrar\n", "2\nsi\n", "2\n"} {
		a, out, _ := ventoyApp(t, p, in)
		if err := a.Ventoy(VentoyOpts{}); err != nil || len(p.runs) != 0 || !strings.Contains(out.String(), "Cancelado") {
			t.Fatalf("%q: %v %v\n%s", in, err, p.runs, out)
		}
	}
}

func TestVentoyRefusesSystemAndNonUSB(t *testing.T) {
	sata := Disk{Number: 1, Product: "HDD", Size: 1000 * gb}
	p := &fakePlatform{disks: []Disk{systemDisk(), sata, {Number: 2, Product: "X", Size: 8 * gb, USB: true}}}
	a, out, _ := ventoyApp(t, p, "0\n")
	a.Ventoy(VentoyOpts{})
	if strings.Contains(out.String(), "Disco 1") || strings.Contains(out.String(), "Disco 0") {
		t.Fatalf("lista con discos no USB:\n%s", out)
	}
	if !strings.Contains(out.String(), "Cancelado") || len(p.runs) != 0 {
		t.Fatalf("0 debe cancelar:\n%s", out)
	}
	// Con -all aparece el disco no USB, nunca el de Windows.
	a, out, _ = ventoyApp(t, p, "0\n")
	a.Ventoy(VentoyOpts{All: true})
	if !strings.Contains(out.String(), "Disco 1: HDD") || strings.Contains(out.String(), "Disco 0") {
		t.Fatalf("-all:\n%s", out)
	}
	// Escribir el número del disco de Windows se rechaza.
	p2 := &fakePlatform{disks: []Disk{systemDisk(), {Number: 2, Product: "X", Size: 8 * gb, USB: true}}}
	sysd := systemDisk()
	sysd.Number = 5
	p2.disks = append(p2.disks, sysd)
	a, out, _ = ventoyApp(t, p2, "5\nBORRAR\n")
	if err := a.Ventoy(VentoyOpts{All: true}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "El disco 5 tiene Windows") {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(p2.runs) != 0 {
		t.Fatal(p2.runs)
	}
}

func TestVentoyUpdate(t *testing.T) {
	root := t.TempDir()
	d := ventoyDisk(1, "Ultra", root, 32*gb)
	p := &fakePlatform{disks: []Disk{d}}
	p.runFunc = func(dir string) { os.WriteFile(filepath.Join(dir, cliDone), []byte("0"), 0o644) }
	a, out, _ := ventoyApp(t, p, "1\n1\ns\n")
	if err := a.Ventoy(VentoyOpts{GPT: true, NoSB: true}); err != nil {
		t.Fatal(err, out)
	}
	if len(p.runs) != 1 || p.runs[0] != "Ventoy2Disk.exe VTOYCLI /U /PhyDrive:1" {
		t.Fatalf("runs: %v", p.runs)
	}
	if !strings.Contains(out.String(), "Este disco ya tiene Ventoy 1.1.19") || !strings.Contains(out.String(), "Ventoy quedó actualizado") || !HasInstall(root) {
		t.Fatal(out)
	}
}

func TestVentoyDeniedAndFailed(t *testing.T) {
	d := Disk{Number: 2, Product: "X", Size: 8 * gb, USB: true}
	p := &fakePlatform{disks: []Disk{d}, runErr: ErrDenied}
	a, out, _ := ventoyApp(t, p, "2\nBORRAR\n")
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "No se dio el permiso") {
		t.Fatal(err, out)
	}
	p = &fakePlatform{disks: []Disk{d}}
	p.runFunc = func(dir string) { os.WriteFile(filepath.Join(dir, cliDone), []byte("1"), 0o644) }
	a, out, vdir := ventoyApp(t, p, "2\nBORRAR\n")
	// Un cli_done.txt viejo con 0 no debe contar como éxito.
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), filepath.Join(vdir, "log.txt")) {
		t.Fatal(err, out)
	}
	p = &fakePlatform{disks: []Disk{d}}
	a, out, vdir = ventoyApp(t, p, "2\nBORRAR\n")
	os.WriteFile(filepath.Join(vdir, cliDone), []byte("0"), 0o644)
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "no pudo terminar") {
		t.Fatalf("cli_done.txt viejo: %v\n%s", err, out)
	}
}

func TestVentoyDiskChanged(t *testing.T) {
	p := &fakePlatform{disks: []Disk{{Number: 2, Product: "X", Size: 8 * gb, USB: true}}}
	a, out, _ := ventoyApp(t, p, "2\nBORRAR\n")
	a.P = &swapPlatform{fakePlatform: p, next: []Disk{{Number: 2, Product: "Y", Size: 64 * gb, USB: true}}}
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "ya no está o cambió") || len(p.runs) != 0 {
		t.Fatal(err, p.runs, out)
	}
}

// swapPlatform cambia los discos después de la primera lista.
type swapPlatform struct {
	*fakePlatform
	next  []Disk
	calls int
}

func (s *swapPlatform) Disks() ([]Disk, error) {
	s.calls++
	if s.calls > 1 {
		return s.next, nil
	}
	return s.fakePlatform.Disks()
}

func TestVentoyMissingExe(t *testing.T) {
	p := &fakePlatform{}
	a, out := setup(t, p, "")
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "Falta Ventoy2Disk.exe") {
		t.Fatal(err, out)
	}
}

func TestVolumeTimeout(t *testing.T) {
	d := Disk{Number: 2, Product: "X", Size: 8 * gb, USB: true}
	p := &fakePlatform{disks: []Disk{d}}
	p.runFunc = func(dir string) { os.WriteFile(filepath.Join(dir, cliDone), []byte("0"), 0o644) }
	a, out, _ := ventoyApp(t, p, "2\nBORRAR\n")
	if err := a.Ventoy(VentoyOpts{}); !errors.Is(err, ErrReported) || !strings.Contains(out.String(), "Windows no muestra") {
		t.Fatal(err, out)
	}
	if p.sleeps != 5 {
		t.Errorf("esperas: %d", p.sleeps)
	}
}

func TestMenu(t *testing.T) {
	p := &fakePlatform{}
	a, out := setup(t, p, "9\n4\n")
	if err := a.Menu(VentoyOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Respuesta no válida") || !strings.Contains(out.String(), "No hay memorias USB") {
		t.Fatal(out)
	}
}

func TestFindVentoy2Disk(t *testing.T) {
	dir := t.TempDir()
	if exe, _ := FindVentoy2Disk(dir); exe != "" {
		t.Fatal(exe)
	}
	for _, sub := range []string{"ventoy-1.1.9", filepath.Join("ventoy-1.1.19-windows", "ventoy-1.1.19"), "ventoy-1.1.10"} {
		os.MkdirAll(filepath.Join(dir, sub), 0o755)
		os.WriteFile(filepath.Join(dir, sub, "Ventoy2Disk.exe"), nil, 0o644)
	}
	exe, ver := FindVentoy2Disk(dir)
	if ver != "1.1.19" || !strings.HasSuffix(exe, filepath.Join("ventoy-1.1.19", "Ventoy2Disk.exe")) {
		t.Fatal(exe, ver)
	}
}

func TestHelpers(t *testing.T) {
	for in, want := range map[string]string{"E": `E:\`, "e:": `e:\`, `E:\`: `E:\`, `\\?\Volume{x}\`: `\\?\Volume{x}\`} {
		if got := NormRoot(in); got != want {
			t.Errorf("NormRoot(%q) = %q", in, got)
		}
	}
	for _, c := range []struct {
		n    int64
		lang string
		want string
	}{{32 * gb, "es", "32 GB"}, {15500 * mib, "es", "16,3 GB"}, {15500 * mib, "en", "16.3 GB"}, {500 * mib, "es", "524,3 MB"}} {
		if got := sizeText(c.n, c.lang); got != c.want {
			t.Errorf("sizeText(%d,%s) = %q", c.n, c.lang, got)
		}
	}
	if got := VentoyParams(false, 3, VentoyOpts{GPT: true, NoSB: true}, false); got != "VTOYCLI /I /PhyDrive:3 /GPT /NoSB /NoUSBCheck" {
		t.Error(got)
	}
	if !verLess("1.1.9", "1.1.10") || verLess("1.1.10", "1.1.9") || !verLess("", "1.0") {
		t.Error("verLess")
	}
}

func TestReadVentoyVersion(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "grub"), 0o755)
	os.WriteFile(filepath.Join(dir, "grub", "grub.cfg"), []byte("set a=1\nset VENTOY_VERSION=\"1.1.19\"\n"), 0o644)
	if v := ReadVentoyVersion(dir); v != "1.1.19" {
		t.Fatal(v)
	}
	if v := ReadVentoyVersion(t.TempDir()); v != "" {
		t.Fatal(v)
	}
}

func TestMessagesComplete(t *testing.T) {
	var keys []string
	for k := range msgs["es"] {
		keys = append(keys, k)
		if _, ok := msgs["en"][k]; !ok {
			t.Errorf("falta en inglés: %s", k)
		}
		if strings.Count(msgs["es"][k], "%") != strings.Count(msgs["en"][k], "%") {
			t.Errorf("distintos parámetros: %s", k)
		}
	}
	for k := range msgs["en"] {
		if _, ok := msgs["es"][k]; !ok {
			t.Errorf("falta en español: %s", k)
		}
	}
	sort.Strings(keys)
}
