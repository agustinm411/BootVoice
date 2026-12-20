// Package manual contiene el manual de usuario. Los archivos Markdown de este
// directorio son la única fuente: se incrustan en el programa (la ayuda
// hablada los lee por secciones y párrafos) y se copian al paquete publicado.
package manual

import (
	"embed"
	"regexp"
	"strings"
)

//go:embed manual.*.md
var files embed.FS

// Section es una sección del manual: un título y sus párrafos.
type Section struct {
	Title      string
	Paragraphs []string
}

// Source devuelve el Markdown del manual en el idioma code ("es", "en"...),
// o en inglés si no existe.
func Source(code string) string {
	for _, c := range []string{code, "en"} {
		if b, err := files.ReadFile("manual." + c + ".md"); err == nil {
			return string(b)
		}
	}
	return ""
}

// Languages lista los idiomas que tienen manual.
func Languages() []string {
	ents, _ := files.ReadDir(".")
	var out []string
	for _, e := range ents {
		n := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "manual."), ".md")
		out = append(out, n)
	}
	return out
}

// For devuelve el manual del idioma code, dividido para leerlo en voz alta.
func For(code string) []Section { return Parse(Source(code)) }

var (
	reLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	reMarks  = regexp.MustCompile("[*`]+")
	reList   = regexp.MustCompile(`^(\s*)([-*]|\d+\.)\s+`)
	reSpaces = regexp.MustCompile(`\s+`)
)

// Parse divide Markdown en secciones. Cada título (#, ##, ###) abre una
// sección; los párrafos son los bloques separados por líneas en blanco, y
// cada elemento de una lista es un párrafo. Se quitan las marcas de formato.
// Las tablas no se admiten (el manual no las usa: se leen mal en voz alta).
func Parse(md string) []Section {
	var out []Section
	var para []string
	cur := -1
	flush := func() {
		if len(para) == 0 {
			return
		}
		t := Plain(strings.Join(para, " "))
		para = nil
		if t == "" {
			return
		}
		if cur < 0 {
			out = append(out, Section{})
			cur = 0
		}
		out[cur].Paragraphs = append(out[cur].Paragraphs, t)
	}
	inCode := false
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			flush()
			inCode = !inCode
			continue
		}
		if inCode {
			if trim != "" {
				para = append(para, trim)
				flush()
			}
			continue
		}
		switch {
		case trim == "":
			flush()
		case strings.HasPrefix(trim, "#"):
			flush()
			out = append(out, Section{Title: Plain(strings.TrimLeft(trim, "# "))})
			cur = len(out) - 1
		case reList.MatchString(line):
			flush()
			para = append(para, reList.ReplaceAllString(line, ""))
		default:
			para = append(para, trim)
		}
	}
	flush()
	return out
}

// Plain quita las marcas de Markdown de un texto en línea: enlaces (queda el
// texto), negritas, cursivas y código.
func Plain(s string) string {
	s = reLink.ReplaceAllString(s, "$1")
	s = reMarks.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, `\`, "")
	return strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
}
