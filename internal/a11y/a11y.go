// Package a11y hace que la imagen elegida arranque en su modo con voz.
//
// Ventoy arranca el cargador de la propia ISO, así que se cambia el menú de
// la ISO con sus plugins:
//   - conf_replace: Ventoy entrega una copia modificada de un archivo de la ISO.
//   - injection: Ventoy descomprime un .tar.gz sobre el initramfs de la ISO.
//
// Las reglas por distribución están en JSON (rules/*.json, ampliables desde
// /bootvoice/a11y/rules en la memoria). Las entradas se escriben solo para la
// imagen elegida y se quitan la próxima vez que arranca Bootvoice (one-shot).
package a11y

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/agustinm411/bootvoice/internal/iso9660"
)

//go:embed rules
var builtin embed.FS

// Dir es el directorio de Bootvoice para estos archivos, relativo a la raíz
// de la memoria. Las entradas propias de ventoy.json apuntan aquí.
const Dir = "/bootvoice/a11y"

// MaxFile es el tamaño máximo de un archivo de reemplazo (límite de Ventoy).
const MaxFile = 1 << 20

// Modos de arranque, como los sufijos de los plugins de Ventoy.
const (
	Legacy = "legacy"
	UEFI   = "uefi"
)

type Rule struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Match   Match     `json:"match"`
	Hint    string    `json:"hint"` // clave de mensaje: cómo activar la voz a mano
	Replace []Replace `json:"replace"`
	Inject  []Inject  `json:"inject"`

	src fs.FS // de donde salen los archivos "source"
}

type Match struct {
	Exists   []string   `json:"exists"`
	Absent   []string   `json:"absent"`
	Contains []Contains `json:"contains"`
}

type Contains struct {
	File string `json:"file"`
	Text string `json:"text"`
}

type Replace struct {
	Modes []string `json:"modes"` // vacío: todos
	File  string   `json:"file"`
	Img   int      `json:"img"` // > 0: también dentro de la imagen EFI embebida
	Edits []Edit   `json:"edits"`
}

// Edit es un cambio. Uno de: Find/Replace (expresión regular de Go; Count 0 =
// todas; debe encontrar algo), Require (debe encontrar algo, no cambia nada),
// Prepend o Append. Replace, Prepend y Append admiten {locale} y {lang}.
type Edit struct {
	Find    string `json:"find"`
	Replace string `json:"replace"`
	Count   int    `json:"count"`
	Require string `json:"require"`
	Prepend string `json:"prepend"`
	Append  string `json:"append"`

	re *regexp.Regexp
}

type Inject struct {
	Modes []string  `json:"modes"`
	Files []InjFile `json:"files"`
}

type InjFile struct {
	Path   string `json:"path"`   // dentro del initramfs, sin "/" inicial
	Source string `json:"source"` // relativo al directorio de reglas
	Mode   string `json:"mode"`   // octal, por ejemplo "0755"
}

// Vars son los valores para {locale} y {lang}.
type Vars struct {
	Locale string
	Lang   string
}

func appliesTo(modes []string, mode string) bool {
	if len(modes) == 0 {
		return true
	}
	for _, m := range modes {
		if m == mode {
			return true
		}
	}
	return false
}

func (r *Rule) compile() error {
	if r.ID == "" {
		return errors.New("falta \"id\"")
	}
	for i := range r.Replace {
		if r.Replace[i].File == "" {
			return errors.New("reemplazo sin \"file\"")
		}
		for j := range r.Replace[i].Edits {
			e := &r.Replace[i].Edits[j]
			expr := e.Find
			if expr == "" {
				expr = e.Require
			}
			if expr == "" {
				continue
			}
			re, err := regexp.Compile(expr)
			if err != nil {
				return err
			}
			e.re = re
		}
	}
	for _, in := range r.Inject {
		for _, f := range in.Files {
			if f.Path == "" || strings.HasPrefix(f.Path, "/") || strings.Contains(f.Path, "..") {
				return fmt.Errorf("ruta de inyección inválida %q", f.Path)
			}
			if _, err := fs.Stat(r.src, f.Source); err != nil {
				return fmt.Errorf("falta %s", f.Source)
			}
		}
	}
	return nil
}

// LoadRules carga las reglas propias de la memoria (extraDir, si existe) y
// luego las incluidas. Una regla de la memoria reemplaza a la incluida con el
// mismo id. Las reglas con errores se ignoran y se devuelven en errs.
func LoadRules(extraDir string) (rules []*Rule, errs []error) {
	seen := map[string]bool{}
	load := func(src fs.FS, origin string) {
		names, _ := fs.Glob(src, "*.json")
		sort.Strings(names)
		for _, n := range names {
			b, err := fs.ReadFile(src, n)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s/%s: %w", origin, n, err))
				continue
			}
			r := &Rule{src: src}
			if err := json.Unmarshal(b, r); err != nil {
				errs = append(errs, fmt.Errorf("%s/%s: %w", origin, n, err))
				continue
			}
			if err := r.compile(); err != nil {
				errs = append(errs, fmt.Errorf("%s/%s: %w", origin, n, err))
				continue
			}
			if seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			rules = append(rules, r)
		}
	}
	if extraDir != "" {
		if st, err := os.Stat(extraDir); err == nil && st.IsDir() {
			load(os.DirFS(extraDir), extraDir)
		}
	}
	sub, _ := fs.Sub(builtin, "rules")
	load(sub, "incluidas")
	return rules, errs
}

// Image es lo que las reglas leen de una ISO (*iso9660.FS lo cumple).
type Image interface {
	Exists(path string) bool
	ReadFile(path string, max int64) ([]byte, error)
}

func (r *Rule) matches(iso Image) bool {
	for _, p := range r.Match.Exists {
		if !iso.Exists(p) {
			return false
		}
	}
	for _, p := range r.Match.Absent {
		if iso.Exists(p) {
			return false
		}
	}
	for _, c := range r.Match.Contains {
		b, err := iso.ReadFile(c.File, MaxFile)
		if err != nil || !bytes.Contains(b, []byte(c.Text)) {
			return false
		}
	}
	return true
}

// Find devuelve la primera regla que reconoce la ISO, o nil.
func Find(rules []*Rule, iso Image) *Rule {
	for _, r := range rules {
		if r.matches(iso) {
			return r
		}
	}
	return nil
}

// GenFile es un archivo generado en Dir.
type GenFile struct {
	Name string // nombre dentro de Dir
	Data []byte
}

type ReplaceEntry struct {
	Org string // ruta en la ISO
	New string // ruta en la memoria (Dir/Name)
	Img int
}

// Plan es lo que hay que escribir para arrancar una imagen con voz.
type Plan struct {
	Rule    *Rule
	Image   string // ruta de la imagen en la memoria, como la ve Ventoy
	Mode    string
	Files   []GenFile
	Replace []ReplaceEntry
	Inject  string // ruta del .tar.gz en la memoria, o ""
}

// Speech indica si el plan cambia algo (la imagen arrancará con voz).
func (p *Plan) Speech() bool { return p != nil && (len(p.Replace) > 0 || p.Inject != "") }

func applyEdits(data string, edits []Edit, rep *strings.Replacer) (string, error) {
	for _, e := range edits {
		switch {
		case e.Find != "":
			loc := e.re.FindAllStringSubmatchIndex(data, -1)
			if len(loc) == 0 {
				return "", fmt.Errorf("no se encontró %q", e.Find)
			}
			if e.Count > 0 && len(loc) > e.Count {
				loc = loc[:e.Count]
			}
			tmpl := rep.Replace(e.Replace)
			var b strings.Builder
			last := 0
			for _, m := range loc {
				b.WriteString(data[last:m[0]])
				b.Write(e.re.ExpandString(nil, tmpl, data, m))
				last = m[1]
			}
			b.WriteString(data[last:])
			data = b.String()
		case e.Require != "":
			if !e.re.MatchString(data) {
				return "", fmt.Errorf("no se encontró %q", e.Require)
			}
		}
		if e.Prepend != "" {
			data = rep.Replace(e.Prepend) + data
		}
		if e.Append != "" {
			data += rep.Replace(e.Append)
		}
	}
	return data, nil
}

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '.' || r == '_' {
			return r
		}
		return '_'
	}, s)
}

// MakePlan prepara los archivos para la imagen image (ruta en la memoria) en
// el modo dado. Si la regla no tiene nada para ese modo, el plan no cambia
// nada (Speech() es false). Si un cambio no se puede aplicar, devuelve error:
// mejor arrancar la ISO como está que con un menú roto.
func MakePlan(r *Rule, iso Image, image, mode string, v Vars) (*Plan, error) {
	p := &Plan{Rule: r, Image: image, Mode: mode}
	rep := strings.NewReplacer("{locale}", v.Locale, "{lang}", v.Lang)
	n := 0
	for _, rp := range r.Replace {
		if !appliesTo(rp.Modes, mode) {
			continue
		}
		if n >= 2 {
			return nil, errors.New("más de 2 reemplazos por modo (límite de Ventoy)")
		}
		orig, err := iso.ReadFile(rp.File, MaxFile)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rp.File, err)
		}
		out, err := applyEdits(string(orig), rp.Edits, rep)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rp.File, err)
		}
		if len(out) > MaxFile {
			return nil, fmt.Errorf("%s: el reemplazo supera 1 MB", rp.File)
		}
		n++
		name := fmt.Sprintf("%s-%s-%d-%s", safeName(r.ID), mode, n, safeName(path.Base(rp.File)))
		p.Files = append(p.Files, GenFile{Name: name, Data: []byte(out)})
		p.Replace = append(p.Replace, ReplaceEntry{Org: rp.File, New: Dir + "/" + name, Img: rp.Img})
	}
	var files []InjFile
	for _, in := range r.Inject {
		if appliesTo(in.Modes, mode) {
			files = append(files, in.Files...)
		}
	}
	if len(files) > 0 {
		data, err := buildTar(r.src, files, rep)
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("%s-%s-inject.tar.gz", safeName(r.ID), mode)
		p.Files = append(p.Files, GenFile{Name: name, Data: data})
		p.Inject = Dir + "/" + name
	}
	return p, nil
}

// buildTar crea un .tar.gz reproducible (fechas 0, dueño root) con los
// directorios padres incluidos.
func buildTar(src fs.FS, files []InjFile, rep *strings.Replacer) ([]byte, error) {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	tw := tar.NewWriter(zw)
	dirs := map[string]bool{}
	for _, f := range files {
		data, err := fs.ReadFile(src, f.Source)
		if err != nil {
			return nil, err
		}
		data = []byte(rep.Replace(string(data)))
		mode := int64(0o644)
		if f.Mode != "" {
			m, err := strconv.ParseInt(f.Mode, 8, 32)
			if err != nil {
				return nil, fmt.Errorf("modo inválido %q", f.Mode)
			}
			mode = m
		}
		parts := strings.Split(path.Dir(f.Path), "/")
		for i := range parts {
			d := strings.Join(parts[:i+1], "/")
			if d == "." || dirs[d] {
				continue
			}
			dirs[d] = true
			if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: d + "/", Mode: 0o755, Format: tar.FormatUSTAR}); err != nil {
				return nil, err
			}
		}
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: f.Path, Mode: mode, Size: int64(len(data)), Format: tar.FormatUSTAR}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Status es lo que Bootvoice anuncia de una imagen.
type Status struct {
	Rule   string // id de la regla, o ""
	Speech bool   // arrancará con voz
	Hint   string // clave del mensaje con el atajo para activar la voz
}

// Inspect reconoce la imagen (ruta en el sistema de archivos local) y prepara
// el plan para el modo dado. Sin regla, devuelve plan nil y Status vacío.
func Inspect(rules []*Rule, file, image, mode string, v Vars) (*Plan, Status, error) {
	iso, err := iso9660.OpenFile(file)
	if err != nil {
		return nil, Status{}, err
	}
	defer iso.Close()
	r := Find(rules, iso)
	if r == nil {
		return nil, Status{}, nil
	}
	st := Status{Rule: r.ID, Hint: r.Hint}
	p, err := MakePlan(r, iso, image, mode, v)
	if err != nil {
		return nil, st, err
	}
	st.Speech = p.Speech()
	return p, st, nil
}

// LocalDir es Dir dentro de la raíz montada.
func LocalDir(root string) string { return filepath.Join(root, filepath.FromSlash(Dir)) }
