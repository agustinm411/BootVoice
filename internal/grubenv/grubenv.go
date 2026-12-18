// Package grubenv lee y escribe bloques de entorno de GRUB (formato de grub-editenv).
//
// El bloque mide exactamente 1024 bytes: una cabecera, líneas "clave=valor"
// y relleno con '#'. GRUB (save_env) escribe sobre los mismos sectores del
// archivo, así que aquí también se escribe en el lugar, sin cambiar el tamaño.
package grubenv

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

const (
	Size   = 1024
	header = "# GRUB Environment Block\n"
)

// Env es un conjunto ordenado de variables.
type Env struct {
	keys []string
	vals map[string]string
}

func New() *Env { return &Env{vals: map[string]string{}} }

func (e *Env) Get(k string) string { return e.vals[k] }

func (e *Env) Set(k, v string) {
	if _, ok := e.vals[k]; !ok {
		e.keys = append(e.keys, k)
	}
	e.vals[k] = v
}

func (e *Env) Unset(k string) {
	if _, ok := e.vals[k]; !ok {
		return
	}
	delete(e.vals, k)
	for i, x := range e.keys {
		if x == k {
			e.keys = append(e.keys[:i], e.keys[i+1:]...)
			break
		}
	}
}

// Keys devuelve las claves en orden de aparición.
func (e *Env) Keys() []string { return append([]string(nil), e.keys...) }

// Parse interpreta un bloque. Acepta bloques de cualquier tamaño, pero exige la cabecera.
func Parse(b []byte) (*Env, error) {
	if !bytes.HasPrefix(b, []byte(header)) {
		return nil, errors.New("grubenv: cabecera inválida")
	}
	e := New()
	for _, line := range strings.Split(string(b[len(header):]), "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		i := strings.IndexByte(line, '=')
		if i <= 0 {
			continue
		}
		e.Set(line[:i], unescape(line[i+1:]))
	}
	return e, nil
}

// Encode genera un bloque de exactamente 1024 bytes.
func (e *Env) Encode() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(header)
	for _, k := range e.keys {
		if strings.ContainsAny(k, "=\n") || k == "" {
			return nil, fmt.Errorf("grubenv: clave inválida %q", k)
		}
		buf.WriteString(k + "=" + escape(e.vals[k]) + "\n")
	}
	if buf.Len() > Size {
		return nil, errors.New("grubenv: el contenido no cabe en 1024 bytes")
	}
	buf.Write(bytes.Repeat([]byte{'#'}, Size-buf.Len()))
	return buf.Bytes(), nil
}

// grub-editenv escapa '\\' y '\n' con barra invertida.
func escape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, "\n", `\n`)
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			if s[i] == 'n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Load lee un archivo grubenv.
func Load(path string) (*Env, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Save escribe el bloque en el lugar (mismo archivo, mismo tamaño) y hace fsync.
// Si el archivo no existe, lo crea.
func Save(path string, e *Env) error {
	b, err := e.Encode()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteAt(b, 0); err != nil {
		f.Close()
		return err
	}
	if err := f.Truncate(Size); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Update carga (o crea) el bloque, aplica fn, guarda y verifica releyendo.
func Update(path string, fn func(*Env)) error {
	e, err := Load(path)
	if err != nil {
		// Inexistente o corrupto: se empieza con un bloque nuevo.
		e = New()
	}
	fn(e)
	if err := Save(path, e); err != nil {
		return err
	}
	back, err := Load(path)
	if err != nil {
		return err
	}
	want := e.Keys()
	got := back.Keys()
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(want, "\x00") != strings.Join(got, "\x00") {
		return errors.New("grubenv: la verificación tras escribir falló")
	}
	for _, k := range want {
		if back.Get(k) != e.Get(k) {
			return errors.New("grubenv: la verificación tras escribir falló")
		}
	}
	return nil
}
