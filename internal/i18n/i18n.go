// Package i18n carga los textos de la interfaz desde archivos JSON.
//
// Los idiomas incluidos están en lang/*.json. La comunidad puede añadir o
// corregir idiomas dejando archivos con el mismo formato en /bootvoice/lang
// de la memoria USB: se fusionan sobre los incluidos.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed lang/*.json
var builtin embed.FS

// Lang es un idioma.
type Lang struct {
	Code     string            `json:"code"`
	Name     string            `json:"name"`
	Voice    string            `json:"voice"`
	Locale   string            `json:"locale"` // para las ISOs destino, ej. "es_MX.UTF-8"
	Messages map[string]string `json:"messages"`
	Words    map[string]string `json:"words"`
	Arch     map[string]string `json:"arch"`
	Files    map[string]string `json:"files"`
}

// T devuelve un mensaje con sus marcadores {clave} sustituidos.
// Si falta el mensaje, devuelve la clave (nunca queda en silencio).
func (l *Lang) T(key string, args ...string) string {
	s, ok := l.Messages[key]
	if !ok {
		s = key
	}
	for i := 0; i+1 < len(args); i += 2 {
		s = strings.ReplaceAll(s, "{"+args[i]+"}", args[i+1])
	}
	return s
}

// Catalog contiene todos los idiomas disponibles.
type Catalog struct {
	langs map[string]*Lang
}

// Load carga los idiomas incluidos y, si extraDir no está vacío, los de ese directorio.
func Load(extraDir string) (*Catalog, error) {
	c := &Catalog{langs: map[string]*Lang{}}
	entries, err := builtin.ReadDir("lang")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		b, err := builtin.ReadFile("lang/" + e.Name())
		if err != nil {
			return nil, err
		}
		if err := c.add(b); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
	}
	if extraDir != "" {
		files, _ := filepath.Glob(filepath.Join(extraDir, "*.json"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			// Un archivo de la comunidad con errores no debe impedir el arranque.
			_ = c.add(b)
		}
	}
	return c, nil
}

func (c *Catalog) add(b []byte) error {
	var l Lang
	if err := json.Unmarshal(b, &l); err != nil {
		return err
	}
	if l.Code == "" {
		return fmt.Errorf("falta \"code\"")
	}
	base, ok := c.langs[l.Code]
	if !ok {
		base = &Lang{Code: l.Code, Messages: map[string]string{}, Words: map[string]string{},
			Arch: map[string]string{}, Files: map[string]string{}}
		c.langs[l.Code] = base
	}
	if l.Name != "" {
		base.Name = l.Name
	}
	if l.Voice != "" {
		base.Voice = l.Voice
	}
	if l.Locale != "" {
		base.Locale = l.Locale
	}
	for k, v := range l.Messages {
		base.Messages[k] = v
	}
	for k, v := range l.Words {
		base.Words[strings.ToLower(k)] = v
	}
	for k, v := range l.Arch {
		base.Arch[strings.ToLower(k)] = v
	}
	for k, v := range l.Files {
		base.Files[strings.ToLower(k)] = v
	}
	return nil
}

// Get devuelve un idioma; si no existe, prueba con la parte base ("es-419" -> "es")
// y, por último, español.
func (c *Catalog) Get(code string) *Lang {
	if l, ok := c.langs[code]; ok {
		return l
	}
	if i := strings.IndexAny(code, "-_"); i > 0 {
		if l, ok := c.langs[code[:i]]; ok {
			return l
		}
	}
	if l, ok := c.langs["es"]; ok {
		return l
	}
	for _, l := range c.langs {
		return l
	}
	return nil
}

// Codes devuelve los códigos disponibles, ordenados.
func (c *Catalog) Codes() []string {
	var out []string
	for k := range c.langs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Next devuelve el idioma siguiente al dado (ciclo).
func (c *Catalog) Next(code string) *Lang {
	codes := c.Codes()
	for i, k := range codes {
		if k == code {
			return c.langs[codes[(i+1)%len(codes)]]
		}
	}
	return c.langs[codes[0]]
}
