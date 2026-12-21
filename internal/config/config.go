// Package config lee y guarda speech-enabled-boot.json (raíz de la memoria USB).
//
// Ejemplo:
//
//	{
//	    "language": "es",
//	    "voice": "",
//	    "rate": 160,
//	    "volume": 80,
//	    "idle_repeat_seconds": 30,
//	    "remember_last": true,
//	    "hdmi_audio": true,
//	    "other_drives": true,
//	    "last_image": "/iso/ubuntu.iso",
//	    "last_disk": "ventoy",
//	    "aliases": { "/iso/win11.iso": "Windows 11 de la oficina" }
//	}
//
// Al guardar se conservan las claves desconocidas y su orden.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"

	"github.com/agustinm411/speech-enabled-boot/internal/ventoyjson"
)

const (
	MinRate, MaxRate, StepRate = 80, 400, 20
	MinVol, MaxVol, StepVol    = 10, 100, 10
)

type Config struct {
	Language   string `json:"language"`
	Voice      string `json:"voice"`
	Rate       int    `json:"rate"`
	Volume     int    `json:"volume"`
	IdleRepeat int    `json:"idle_repeat_seconds"`
	// LocalDisk: añadir al final de la lista "Arrancar desde el disco del equipo".
	LocalDisk bool              `json:"local_disk_entry"`
	Aliases   map[string]string `json:"aliases"`
	// RememberLast: la lista empieza en la última imagen elegida (LastImage).
	RememberLast bool   `json:"remember_last"`
	LastImage    string `json:"last_image"`
	// HDMIAudio: hablar también por HDMI/DisplayPort si hay un monitor conectado.
	HDMIAudio bool `json:"hdmi_audio"`
	// OtherDrives: buscar imágenes también en las otras unidades del equipo.
	OtherDrives bool `json:"other_drives"`
	// LastDisk: último disco elegido al empezar ("ventoy", "all" o la clave
	// del disco); se ofrece primero la próxima vez.
	LastDisk string `json:"last_disk"`
	// ShowUnbootable: mostrar también las imágenes que no parecen arrancables
	// (las que tienen un aviso de la revisión). Desactivado: se ocultan.
	ShowUnbootable bool `json:"show_unbootable"`
}

func Default() Config {
	return Config{Language: "es", Rate: 160, Volume: 80, IdleRepeat: 30, LocalDisk: true, Aliases: map[string]string{}, RememberLast: true, HDMIAudio: true, OtherDrives: true}
}

// Clamp corrige valores fuera de rango.
func (c *Config) Clamp() {
	c.Rate = clamp(c.Rate, MinRate, MaxRate)
	c.Volume = clamp(c.Volume, MinVol, MaxVol)
	if c.IdleRepeat < 0 {
		c.IdleRepeat = 0
	}
	if c.Language == "" {
		c.Language = "es"
	}
	if c.Aliases == nil {
		c.Aliases = map[string]string{}
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Load lee la configuración. Si el archivo falta o es inválido, devuelve los
// valores por defecto (y el error, para registrarlo), nunca falla el arranque.
func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(ventoyjsonTrimBOM(b), &c); err != nil {
		d := Default()
		return d, err
	}
	c.Clamp()
	return c, nil
}

func ventoyjsonTrimBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xef && b[1] == 0xbb && b[2] == 0xbf {
		return b[3:]
	}
	return b
}

// Save guarda language, voice, rate, volume, idle_repeat_seconds,
// local_disk_entry, remember_last, last_image, last_disk, hdmi_audio y other_drives, conservando el resto del
// archivo (target_accessibility, de versiones anteriores, se quita). Si el archivo existente es inválido, lo reemplaza
// (dejando copia .bak).
func Save(path string, c Config) error {
	root := &ventoyjson.Value{Obj: &ventoyjson.Object{}}
	orig, err := os.ReadFile(path)
	if err == nil {
		if v, perr := ventoyjson.Parse(orig); perr == nil && v.Obj != nil {
			root = v
		} else {
			_ = os.WriteFile(path+".bak", orig, 0o644)
		}
	}
	root.Obj.Set("language", ventoyjson.String(c.Language))
	root.Obj.Set("voice", ventoyjson.String(c.Voice))
	root.Obj.Set("rate", num(c.Rate))
	root.Obj.Set("volume", num(c.Volume))
	root.Obj.Set("idle_repeat_seconds", num(c.IdleRepeat))
	root.Obj.Delete("target_accessibility")
	root.Obj.Set("local_disk_entry", &ventoyjson.Value{Raw: json.RawMessage(strconv.FormatBool(c.LocalDisk))})
	root.Obj.Set("remember_last", &ventoyjson.Value{Raw: json.RawMessage(strconv.FormatBool(c.RememberLast))})
	root.Obj.Set("hdmi_audio", &ventoyjson.Value{Raw: json.RawMessage(strconv.FormatBool(c.HDMIAudio))})
	root.Obj.Set("other_drives", &ventoyjson.Value{Raw: json.RawMessage(strconv.FormatBool(c.OtherDrives))})
	root.Obj.Set("show_unbootable", &ventoyjson.Value{Raw: json.RawMessage(strconv.FormatBool(c.ShowUnbootable))})
	if c.LastImage != "" || root.Obj.Get("last_image") != nil {
		root.Obj.Set("last_image", ventoyjson.String(c.LastImage))
	}
	if c.LastDisk != "" || root.Obj.Get("last_disk") != nil {
		root.Obj.Set("last_disk", ventoyjson.String(c.LastDisk))
	}
	if root.Obj.Get("aliases") == nil {
		root.Obj.Set("aliases", &ventoyjson.Value{Obj: &ventoyjson.Object{}})
	}
	return ventoyjson.WriteAtomic(path, root.Marshal())
}

func num(n int) *ventoyjson.Value {
	return &ventoyjson.Value{Raw: json.RawMessage(strconv.Itoa(n))}
}
