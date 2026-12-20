package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/sys/unix"

	"github.com/agustinm411/speech-enabled-boot/internal/audio"
	"github.com/agustinm411/speech-enabled-boot/internal/system"
)

// diagLog escribe /speech-enabled-boot/diag.log en la memoria: qué hardware de sonido
// hay y qué hizo Speech-Enabled Boot con él. Sirve para pedir ayuda cuando no se oye
// nada (una persona vidente o un desarrollador lo lee en otra computadora).
// Se reescribe al montar la memoria y cada vez que cambia el estado del audio.
type diagLog struct {
	mu    sync.Mutex
	root  string
	audio []string
}

func (d *diagLog) SetRoot(root string) {
	d.mu.Lock()
	d.root = root
	d.mu.Unlock()
	d.write()
}

func (d *diagLog) SetAudio(dev *audio.Device, toneErr error) {
	lines := append([]string{"salida: " + dev.ALSA() + " (" + dev.Name + ")"}, dev.Log...)
	if toneErr != nil {
		lines = append(lines, "tono de prueba: falló: "+toneErr.Error())
	} else {
		lines = append(lines, "tono de prueba: bien")
	}
	d.mu.Lock()
	d.audio = lines
	d.mu.Unlock()
	d.write()
}

func (d *diagLog) write() {
	d.mu.Lock()
	root, au := d.root, d.audio
	d.mu.Unlock()
	if root == "" {
		return
	}
	var b bytes.Buffer
	sec := func(title string) { fmt.Fprintf(&b, "\n== %s ==\n", title) }
	b.WriteString("Speech-Enabled Boot " + version + " — diagnóstico de sonido\n")
	fmt.Fprintf(&b, "segundos desde el arranque: %s\n", uptime())
	fmt.Fprintf(&b, "UEFI: %v\n", system.UEFI())
	sec("núcleo")
	b.WriteString(readTrim("/proc/version"))
	b.WriteString("\ncmdline: " + readTrim("/proc/cmdline") + "\n")
	b.WriteString("equipo: " + readTrim("/sys/class/dmi/id/sys_vendor") + " " +
		readTrim("/sys/class/dmi/id/product_name") + " " + readTrim("/sys/class/dmi/id/product_version") + "\n")
	sec("audio elegido")
	if len(au) == 0 {
		b.WriteString("ninguno (sin tarjeta de sonido todavía; se usan pitidos)\n")
	}
	for _, l := range au {
		b.WriteString(l + "\n")
	}
	sec("dispositivos PCI de sonido y de video")
	b.WriteString(pciAudio())
	sec("HDMI / DisplayPort")
	b.WriteString(hdmiInfo())
	sec("/proc/asound/cards")
	b.WriteString(readTrim("/proc/asound/cards") + "\n")
	sec("/proc/asound/pcm")
	b.WriteString(readTrim("/proc/asound/pcm") + "\n")
	sec("mensajes del núcleo (sonido y firmware)")
	b.WriteString(kernelAudioLines())
	path := filepath.Join(root, "speech-enabled-boot", "diag.log")
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b.Bytes(), 0o644); err == nil {
		_ = os.Rename(tmp, path)
	}
}

func readTrim(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return "(" + p + " no disponible)"
	}
	return strings.TrimSpace(string(b))
}

func uptime() string {
	f := strings.Fields(readTrim("/proc/uptime"))
	if len(f) == 0 {
		return "?"
	}
	return f[0]
}

// pciAudio lista los dispositivos PCI de clase multimedia (04xx) con su
// identificador y el controlador asignado.
func pciAudio() string {
	var b strings.Builder
	devs, _ := filepath.Glob("/sys/bus/pci/devices/*")
	for _, d := range devs {
		class := readTrim(d + "/class")
		if !strings.HasPrefix(class, "0x04") && !strings.HasPrefix(class, "0x03") {
			continue
		}
		drv := "(sin controlador)"
		if l, err := os.Readlink(d + "/driver"); err == nil {
			drv = filepath.Base(l)
		}
		fmt.Fprintf(&b, "%s clase=%s id=%s:%s subsistema=%s:%s controlador=%s\n",
			filepath.Base(d), class, strip0x(readTrim(d+"/vendor")), strip0x(readTrim(d+"/device")),
			strip0x(readTrim(d+"/subsystem_vendor")), strip0x(readTrim(d+"/subsystem_device")), drv)
	}
	if b.Len() == 0 {
		return "ninguno\n"
	}
	return b.String()
}

func strip0x(s string) string { return strings.TrimPrefix(s, "0x") }

// Líneas del núcleo que interesan: controladores de sonido y firmware.
var reKernelAudio = regexp.MustCompile(`(?i)\b(snd[_-]|sof[-_ :]|firmware|i915|amdgpu|nouveau|drm|sdw|soundwire|cs35l|cs42l|tas2|rt[17]\d\d|hda|asoc|audio|dsp|i2s)`)

func kernelAudioLines() string {
	buf := make([]byte, 1<<20)
	n, err := unix.Klogctl(3, buf) // SYSLOG_ACTION_READ_ALL
	if err != nil {
		return "(registro del núcleo no disponible: " + err.Error() + ")\n"
	}
	var b strings.Builder
	for _, l := range strings.Split(string(buf[:n]), "\n") {
		if reKernelAudio.MatchString(l) {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

// hdmiInfo resume los monitores que ven las tarjetas (archivos eld#*) y las
// salidas HDMI por las que también se habla.
func hdmiInfo() string {
	var b strings.Builder
	elds, _ := filepath.Glob("/proc/asound/card*/eld#*")
	for _, f := range elds {
		present, name := "0", ""
		for _, l := range strings.Split(readTrim(f), "\n") {
			k := strings.Fields(l)
			if len(k) >= 2 && k[0] == "monitor_present" {
				present = k[1]
			}
			if len(k) >= 2 && k[0] == "monitor_name" {
				name = strings.Join(k[1:], " ")
			}
		}
		fmt.Fprintf(&b, "%s: monitor=%s %s\n", strings.TrimPrefix(f, "/proc/asound/"), present, name)
	}
	if len(elds) == 0 {
		b.WriteString("sin conectores HDMI de sonido\n")
	}
	fmt.Fprintf(&b, "salidas adicionales: %v\n", audio.HDMIOutputs())
	return b.String()
}
