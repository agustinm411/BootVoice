package audio

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p, s string) {
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindPCMsPrefersNonHDMI(t *testing.T) {
	r := t.TempDir()
	Root = r
	defer func() { Root = "/proc/asound" }()
	write(t, r+"/cards", " 0 [HDMI           ]: HDA-Intel - HDA ATI HDMI\n                      HDA ATI HDMI at 0xf\n 1 [Generic        ]: HDA-Intel - HD-Audio Generic\n")
	write(t, r+"/card0/pcm3p/info", "card: 0\ndevice: 3\nname: HDMI 0\n")
	write(t, r+"/card1/pcm0p/info", "card: 1\ndevice: 0\nname: ALC887-VD Analog\n")
	write(t, r+"/card1/pcm0c/info", "name: capture\n")
	pcms, cards, err := findPCMs()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 || len(pcms) != 2 {
		t.Fatalf("%v %v", cards, pcms)
	}
	if pcms[0].card != 1 || pcms[0].dev != 0 || pcms[0].hdmi {
		t.Fatalf("%+v", pcms[0])
	}
	d := Device{Card: 1, PCM: 0}
	if d.ALSA() != "plughw:1,0" {
		t.Fatal(d.ALSA())
	}
}

func TestHDMIMonitor(t *testing.T) {
	r := t.TempDir()
	Root = r
	defer func() { Root = "/proc/asound" }()
	write(t, r+"/cards", " 0 [PCH            ]: HDA-Intel - HDA Intel PCH\n")
	write(t, r+"/card0/pcm3p/info", "name: HDMI 0\n")
	write(t, r+"/card0/pcm7p/info", "name: HDMI 1\n")
	write(t, r+"/card0/eld#2.0", "monitor_present\t\t0\neld_valid\t\t0\n")
	if got := HDMIOutputs(); len(got) != 0 {
		t.Fatal("sin monitor no debe haber salidas:", got)
	}
	write(t, r+"/card0/eld#2.1", "monitor_present\t\t1\neld_valid\t\t1\nmonitor_name\t\tDELL U2419H\n")
	got := HDMIOutputs()
	if len(got) != 2 || got[0] != "plughw:0,3" || got[1] != "plughw:0,7" {
		t.Fatal(got)
	}
	// Solo HDMI: se elige la tarjeta con monitor.
	write(t, r+"/cards", " 0 [PCH            ]: HDA-Intel - HDA Intel PCH\n 1 [NVidia         ]: HDA-Intel - HDA NVidia\n")
	write(t, r+"/card1/pcm3p/info", "name: HDMI 0\n")
	os.Remove(r + "/card0/eld#2.1")
	write(t, r+"/card1/eld#0.0", "monitor_present\t\t1\neld_valid\t\t1\n")
	pcms, _, _ := findPCMs()
	if pcms[0].card != 1 {
		t.Fatalf("%+v", pcms)
	}
}
