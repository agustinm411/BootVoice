package audio

import (
	"errors"
	"strings"
	"testing"
)

func TestUsesUCM(t *testing.T) {
	for line, want := range map[string]bool{
		"HDA-Intel - HDA Intel PCH":     false,
		"USB-Audio - USB Audio":         false,
		"sof-hda-dsp - sof-hda-dsp":     true,
		"sof-soundwire - sof-soundwire": true,
		"":                              false,
	} {
		if got := usesUCM(line); got != want {
			t.Errorf("%q: %v", line, got)
		}
	}
}

// fakeUCM imita alsaucm con un perfil HiFi (Speaker, Headphones, Mic, HDMI1).
func fakeUCM(t *testing.T, calls *[]string, verbs string) func(...string) (string, error) {
	return func(args ...string) (string, error) {
		a := strings.Join(args, " ")
		*calls = append(*calls, a)
		switch {
		case strings.HasSuffix(a, "list _verbs"):
			if verbs == "" {
				return "alsaucm: error failed to open sound card hw:0: No such file or directory\n", errors.New("exit 1")
			}
			return verbs, nil
		case strings.HasSuffix(a, "list _devices"):
			return "  0: Mic\n    Digital Microphone\n  1: Speaker\n    Speaker\n  2: Headphones\n    Headphones\n  3: HDMI1\n    HDMI1\n", nil
		case strings.HasSuffix(a, "get PlaybackPCM/Speaker"):
			return "  PlaybackPCM/Speaker=hw:sofhdadsp,0\n", nil
		case strings.HasSuffix(a, "get PlaybackMixerElem/Speaker"):
			return "  PlaybackMixerElem/Speaker=Speaker\n", nil
		case strings.Contains(a, "get "):
			return "", errors.New("no")
		}
		return "", nil
	}
}

func TestSetupUCM(t *testing.T) {
	var calls []string
	old := ucmRun
	defer func() { ucmRun = old }()
	ucmRun = fakeUCM(t, &calls, "  0: Voice Call\n    Voice\n  1: HiFi\n    Play HiFi quality Music\n")
	u := setupUCM(0)
	if u == nil || u.Verb != "HiFi" || u.Device != "Speaker" || u.PCM != "hw:sofhdadsp,0" || u.Mixer != "Speaker" {
		t.Fatalf("%+v", u)
	}
	if plugPCM(u.PCM) != "plughw:sofhdadsp,0" {
		t.Fatal(plugPCM(u.PCM))
	}
	all := strings.Join(calls, "\n")
	for _, want := range []string{"-c hw:0 set _boot ", "-c hw:0 set _verb HiFi set _enadev Speaker"} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
	if strings.Contains(all, "_enadev Mic") || strings.Contains(all, "_enadev HDMI") {
		t.Errorf("activó una entrada o HDMI:\n%s", all)
	}
}

func TestSetupUCMNoProfile(t *testing.T) {
	var calls []string
	old := ucmRun
	defer func() { ucmRun = old }()
	ucmRun = fakeUCM(t, &calls, "")
	if u := setupUCM(0); u != nil {
		t.Fatalf("%+v", u)
	}
}

func TestParse(t *testing.T) {
	if got := parseList("  0: HiFi\n    comentario: con dos puntos\n  1: Voz\n"); strings.Join(got, ",") != "HiFi,Voz" {
		t.Fatal(got)
	}
	if parseGet("  PlaybackPCM/Headphones=hw:1,0\n", "PlaybackPCM/Headphones") != "hw:1,0" {
		t.Fatal("parseGet")
	}
	if plugPCM("default") != "default" {
		t.Fatal("plugPCM")
	}
}
