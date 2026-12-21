// Package keys traduce los bytes del teclado de la consola de Linux a teclas.
package keys

import (
	"bytes"
	"unicode/utf8"
)

type Code int

const (
	None Code = iota
	Rune      // tecla de carácter: ver Key.Rune
	Up
	Down
	PgUp
	PgDn
	Home
	End
	Enter
	Esc
	F1
	F2
	Left
	Right
	Backspace
	Unknown
)

type Key struct {
	Code Code
	Rune rune
}

var seqs = []struct {
	s    string
	code Code
}{
	{"\x1b[A", Up}, {"\x1bOA", Up},
	{"\x1b[B", Down}, {"\x1bOB", Down},
	{"\x1b[D", Left}, {"\x1bOD", Left},
	{"\x1b[C", Right}, {"\x1bOC", Right},
	{"\x1b[5~", PgUp}, {"\x1b[6~", PgDn},
	{"\x1b[1~", Home}, {"\x1b[H", Home}, {"\x1bOH", Home}, {"\x1b[7~", Home},
	{"\x1b[4~", End}, {"\x1b[F", End}, {"\x1bOF", End}, {"\x1b[8~", End},
	{"\x1b[[A", F1}, {"\x1bOP", F1}, {"\x1b[11~", F1},
	{"\x1b[[B", F2}, {"\x1bOQ", F2}, {"\x1b[12~", F2},
}

// Decode interpreta el principio de b. Devuelve la tecla y los bytes usados.
// Si b puede ser el comienzo de una secuencia incompleta, devuelve n == 0
// (el llamador debe esperar más bytes o, si no llegan, llamar a Flush).
func Decode(b []byte) (Key, int) {
	if len(b) == 0 {
		return Key{}, 0
	}
	if b[0] == 0x1b {
		for _, s := range seqs {
			if bytes.HasPrefix(b, []byte(s.s)) {
				return Key{Code: s.code}, len(s.s)
			}
		}
		if len(b) == 1 || isPrefixOfAny(b) {
			return Key{}, 0
		}
		// Secuencia desconocida: consumirla entera (ESC [ ... letra o ~).
		if len(b) >= 2 && (b[1] == '[' || b[1] == 'O') {
			for i := 2; i < len(b); i++ {
				c := b[i]
				if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '~' {
					if i == 2 && b[1] == '[' && c == '[' {
						continue
					}
					return Key{Code: Unknown}, i + 1
				}
			}
			return Key{}, 0
		}
		// ESC seguido de otra cosa: ESC suelto.
		return Key{Code: Esc}, 1
	}
	switch b[0] {
	case '\r', '\n':
		return Key{Code: Enter}, 1
	}
	if b[0] == 0x7f || b[0] == 0x08 {
		return Key{Code: Backspace}, 1
	}
	if b[0] < 0x20 {
		return Key{Code: Unknown}, 1
	}
	if !utf8.FullRune(b) {
		return Key{}, 0
	}
	r, n := utf8.DecodeRune(b)
	return Key{Code: Rune, Rune: r}, n
}

func isPrefixOfAny(b []byte) bool {
	for _, s := range seqs {
		if len(b) < len(s.s) && bytes.HasPrefix([]byte(s.s), b) {
			return true
		}
	}
	return false
}

// Flush interpreta lo pendiente cuando ya no llegarán más bytes:
// un ESC suelto es la tecla Escape.
func Flush(b []byte) (Key, int) {
	if len(b) == 0 {
		return Key{}, 0
	}
	if b[0] == 0x1b {
		return Key{Code: Esc}, 1
	}
	return Key{Code: Unknown}, len(b)
}

// Parser acumula bytes y devuelve teclas completas.
type Parser struct{ buf []byte }

// Feed añade bytes y devuelve las teclas completas.
func (p *Parser) Feed(b []byte) []Key {
	p.buf = append(p.buf, b...)
	var out []Key
	for len(p.buf) > 0 {
		k, n := Decode(p.buf)
		if n == 0 {
			break
		}
		p.buf = p.buf[n:]
		out = append(out, k)
	}
	return out
}

// Pending indica si hay una secuencia a medias.
func (p *Parser) Pending() bool { return len(p.buf) > 0 }

// Timeout se llama cuando pasó el tiempo de espera sin más bytes.
func (p *Parser) Timeout() []Key {
	var out []Key
	for len(p.buf) > 0 {
		k, n := Decode(p.buf)
		if n == 0 {
			k, n = Flush(p.buf)
		}
		p.buf = p.buf[n:]
		out = append(out, k)
	}
	return out
}
