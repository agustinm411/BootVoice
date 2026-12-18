package audio

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Perfiles UCM de ALSA (alsa-ucm-conf). Las tarjetas ASoC (Intel SOF,
// SoundWire, AVS, AMD ACP...) los necesitan: sin ellos los mezcladores quedan
// apagados y no suena nada. Las tarjetas clásicas (HDA-Intel, USB) siguen el
// camino de siempre, que ya está probado.

// legacyDrivers son los controladores que no usan UCM aquí.
var legacyDrivers = map[string]bool{
	"HDA-Intel": true, "USB-Audio": true, "ICH": true, "ICH4": true,
	"ENS1370": true, "ENS1371": true, "ES1968": true, "VIA82XX": true,
	"VIA8233": true, "VIA8233A": true, "VIA8235": true, "VIA8237": true,
}

// usesUCM indica si conviene aplicar UCM a una tarjeta, según la línea de
// /proc/asound/cards ("sof-hda-dsp - sof-hda-dsp").
func usesUCM(cardLine string) bool {
	drv := strings.TrimSpace(strings.SplitN(cardLine, " - ", 2)[0])
	return drv != "" && !legacyDrivers[drv]
}

// ucmRun ejecuta alsaucm (reemplazable en las pruebas).
var ucmRun = func(args ...string) (string, error) {
	out, err := exec.Command("alsaucm", args...).CombinedOutput()
	return string(out), err
}

type ucmSetup struct {
	Verb   string
	Device string // dispositivo UCM activado (Speaker, Headphones...)
	PCM    string // por ejemplo "hw:sofhdadsp,0"
	Mixer  string // control de volumen (PlaybackMixerElem), si lo hay
	Log    []string
}

var reItem = regexp.MustCompile(`^\s*\d+:\s*(.+?)\s*$`)

// parseList lee la salida de "alsaucm list": "  0: HiFi" seguido de líneas
// de comentario más indentadas.
func parseList(out string) []string {
	var items []string
	for _, l := range strings.Split(out, "\n") {
		if m := reItem.FindStringSubmatch(l); m != nil {
			items = append(items, m[1])
		}
	}
	return items
}

// parseGet lee "  PlaybackPCM/Speaker=hw:0,0".
func parseGet(out, key string) string {
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, key+"=") {
			return strings.TrimSpace(strings.TrimPrefix(l, key+"="))
		}
	}
	return ""
}

// Preferencia de dispositivos de salida.
var ucmDevPref = []string{"Speaker", "Headphones", "Headset", "Line1", "Line", "LineOut"}

func isOutputCandidate(dev string) bool {
	u := strings.ToUpper(dev)
	for _, bad := range []string{"MIC", "HDMI", "CAPTURE", "DISPLAYPORT", "SPDIF"} {
		if strings.Contains(u, bad) {
			return false
		}
	}
	return true
}

// setupUCM activa el perfil UCM de la tarjeta: secuencia de arranque, verbo
// (HiFi si existe) y un dispositivo de salida (Speaker si existe). Devuelve
// nil si la tarjeta no tiene perfil.
func setupUCM(card int) *ucmSetup {
	c := "hw:" + strconv.Itoa(card)
	u := &ucmSetup{}
	out, err := ucmRun("-c", c, "list", "_verbs")
	verbs := parseList(out)
	if err != nil || len(verbs) == 0 {
		u.Log = append(u.Log, "ucm: sin perfil para "+c+": "+firstLine(out))
		return nil
	}
	u.Verb = verbs[0]
	for _, v := range verbs {
		if v == "HiFi" {
			u.Verb = v
		}
	}
	out, _ = ucmRun("-c", c, "set", "_verb", u.Verb, "list", "_devices")
	devs := parseList(out)
	u.Log = append(u.Log, "ucm: "+c+" verbos="+strings.Join(verbs, ",")+" dispositivos="+strings.Join(devs, ","))
	var cands []string
	for _, want := range ucmDevPref {
		for _, d := range devs {
			if strings.EqualFold(d, want) {
				cands = append(cands, d)
			}
		}
	}
	for _, d := range devs {
		if isOutputCandidate(d) {
			cands = append(cands, d)
		}
	}
	// La secuencia de arranque (_boot) puede no existir: no es un error.
	if out, err := ucmRun("-c", c, "set", "_boot", ""); err != nil {
		u.Log = append(u.Log, "ucm: _boot: "+firstLine(out))
	}
	for _, d := range cands {
		out, _ := ucmRun("-c", c, "set", "_verb", u.Verb, "get", "PlaybackPCM/"+d)
		pcm := parseGet(out, "PlaybackPCM/"+d)
		if pcm == "" {
			continue // no es una salida
		}
		out, err := ucmRun("-c", c, "set", "_verb", u.Verb, "set", "_enadev", d)
		if err != nil {
			u.Log = append(u.Log, "ucm: no se pudo activar "+d+": "+firstLine(out))
			continue
		}
		u.Device, u.PCM = d, pcm
		out, _ = ucmRun("-c", c, "set", "_verb", u.Verb, "get", "PlaybackMixerElem/"+d)
		u.Mixer = parseGet(out, "PlaybackMixerElem/"+d)
		u.Log = append(u.Log, "ucm: activado "+u.Verb+"/"+d+" pcm="+pcm+" mezclador="+u.Mixer)
		return u
	}
	// Con verbo pero sin dispositivo de salida: al menos el verbo queda activo.
	ucmRun("-c", c, "set", "_verb", u.Verb)
	u.Log = append(u.Log, "ucm: verbo "+u.Verb+" sin dispositivo de salida reconocido")
	return u
}

// plugPCM convierte "hw:X,Y" en "plughw:X,Y" (aplay convierte el formato).
func plugPCM(pcm string) string {
	if strings.HasPrefix(pcm, "hw:") {
		return "plug" + pcm
	}
	return pcm
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}
