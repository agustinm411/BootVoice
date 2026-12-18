// Package audio prepara ALSA: busca una tarjeta con salida, quita el silencio
// (mute) y ajusta el volumen.
package audio

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Device describe la salida elegida.
type Device struct {
	Card    int
	PCM     int
	Name    string
	volCtl  string // control que se usa para el volumen
	outCtls []string
}

// ALSA devuelve el nombre de dispositivo para aplay.
func (d *Device) ALSA() string { return fmt.Sprintf("plughw:%d,%d", d.Card, d.PCM) }

var reCard = regexp.MustCompile(`^\s*(\d+)\s+\[[^\]]*\]:\s*(.*)$`)

// Root permite cambiar /proc en las pruebas.
var Root = "/proc/asound"

type pcm struct {
	card, dev int
	name      string
	hdmi      bool
}

// findPCMs lista los dispositivos de reproducción.
func findPCMs() ([]pcm, map[int]string, error) {
	cards := map[int]string{}
	f, err := os.Open(filepath.Join(Root, "cards"))
	if err != nil {
		return nil, nil, err
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := reCard.FindStringSubmatch(sc.Text()); m != nil {
			n, _ := strconv.Atoi(m[1])
			cards[n] = m[2]
		}
	}
	f.Close()
	var out []pcm
	for c, cname := range cards {
		dirs, _ := filepath.Glob(filepath.Join(Root, fmt.Sprintf("card%d", c), "pcm*p"))
		for _, d := range dirs {
			base := filepath.Base(d)
			dev, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(base, "pcm"), "p"))
			if err != nil {
				continue
			}
			name := cname
			if b, err := os.ReadFile(filepath.Join(d, "info")); err == nil {
				for _, l := range strings.Split(string(b), "\n") {
					if strings.HasPrefix(l, "name:") {
						name = strings.TrimSpace(strings.TrimPrefix(l, "name:"))
					}
				}
			}
			hdmi := strings.Contains(strings.ToUpper(name), "HDMI") || strings.Contains(strings.ToUpper(name), "DISPLAYPORT")
			out = append(out, pcm{c, dev, name, hdmi})
		}
	}
	// Preferir salidas que no sean HDMI, luego la tarjeta y el dispositivo más bajos.
	sort.Slice(out, func(i, j int) bool {
		if out[i].hdmi != out[j].hdmi {
			return !out[i].hdmi
		}
		if out[i].card != out[j].card {
			return out[i].card < out[j].card
		}
		return out[i].dev < out[j].dev
	})
	return out, cards, nil
}

// Controles de salida habituales, en orden de preferencia para el volumen.
var volPref = []string{"Master", "PCM", "Speaker", "Headphone", "Front"}
var outNames = []string{"Master", "PCM", "Speaker", "Headphone", "Front", "Line Out", "Line", "Lineout", "Surround", "Center", "LFE", "Side", "Digital", "Playback"}

// Init detecta la tarjeta, quita el mute y fija el volumen inicial (0–100).
func Init(volume int) (*Device, error) {
	pcms, _, err := findPCMs()
	if err != nil {
		return nil, err
	}
	if len(pcms) == 0 {
		return nil, fmt.Errorf("no hay dispositivos de reproducción")
	}
	p := pcms[0]
	d := &Device{Card: p.card, PCM: p.dev, Name: p.name}
	ctls := mixerControls(p.card)
	for _, want := range outNames {
		for _, c := range ctls {
			if strings.EqualFold(c, want) || strings.HasPrefix(strings.ToLower(c), strings.ToLower(want)+" ") {
				d.outCtls = append(d.outCtls, c)
			}
		}
	}
	for _, want := range volPref {
		for _, c := range d.outCtls {
			if strings.EqualFold(c, want) {
				d.volCtl = c
				break
			}
		}
		if d.volCtl != "" {
			break
		}
	}
	// Todo lo demás al máximo y sin silencio; el volumen se regula con un solo control.
	for _, c := range d.outCtls {
		if c != d.volCtl {
			amixer(p.card, c, "100%", "unmute")
		}
	}
	// "Auto-Mute" puede silenciar los parlantes si cree que hay auriculares.
	for _, c := range ctls {
		if strings.HasPrefix(c, "Auto-Mute") {
			amixer(p.card, c, "Disabled")
		}
	}
	d.SetVolume(volume)
	return d, nil
}

// SetVolume ajusta el volumen (0–100).
func (d *Device) SetVolume(percent int) {
	if d == nil || d.volCtl == "" {
		return
	}
	amixer(d.Card, d.volCtl, fmt.Sprintf("%d%%", percent), "unmute")
}

var reCtl = regexp.MustCompile(`^Simple mixer control '(.*)',(\d+)$`)

func mixerControls(card int) []string {
	out, err := exec.Command("amixer", "-c", strconv.Itoa(card), "scontrols").Output()
	if err != nil {
		return nil
	}
	var ctls []string
	for _, l := range strings.Split(string(out), "\n") {
		if m := reCtl.FindStringSubmatch(strings.TrimSpace(l)); m != nil && m[2] == "0" {
			ctls = append(ctls, m[1])
		}
	}
	return ctls
}

// amixer aplica valores uno por uno: algunos controles no tienen
// interruptor (unmute) o no tienen volumen, y fallar en uno no debe impedir el otro.
func amixer(card int, ctl string, values ...string) {
	for _, v := range values {
		_ = exec.Command("amixer", "-q", "-c", strconv.Itoa(card), "sset", ctl, v).Run()
	}
}
