// Package ventoyjson edita ventoy.json preservando el resto de la configuración
// (incluido el orden de las claves) y escribiendo de forma atómica.
package ventoyjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Value es un valor JSON que conserva el orden de las claves de los objetos.
// Exactamente uno de los campos describe el valor:
//   - Obj != nil: objeto
//   - Arr != nil (o IsArr): arreglo
//   - Raw: escalar codificado tal cual (string, número, true, false, null)
type Value struct {
	Obj   *Object
	Arr   []*Value
	IsArr bool
	Raw   json.RawMessage
}

type Member struct {
	Key   string
	Value *Value
}

type Object struct {
	Members []Member
}

func (o *Object) Get(k string) *Value {
	for _, m := range o.Members {
		if m.Key == k {
			return m.Value
		}
	}
	return nil
}

func (o *Object) Set(k string, v *Value) {
	for i, m := range o.Members {
		if m.Key == k {
			o.Members[i].Value = v
			return
		}
	}
	o.Members = append(o.Members, Member{k, v})
}

func (o *Object) Delete(k string) {
	for i, m := range o.Members {
		if m.Key == k {
			o.Members = append(o.Members[:i], o.Members[i+1:]...)
			return
		}
	}
}

// String crea un valor de texto.
func String(s string) *Value {
	return &Value{Raw: quote(s)}
}

// quote codifica un texto JSON sin escapes \uXXXX innecesarios
// (el analizador de Ventoy no los interpreta).
func quote(s string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return bytes.TrimRight(b.Bytes(), "\n")
}

// Str devuelve el texto si el valor es un string JSON.
func (v *Value) Str() (string, bool) {
	if v == nil || v.Obj != nil || v.IsArr || len(v.Raw) == 0 || v.Raw[0] != '"' {
		return "", false
	}
	var s string
	if json.Unmarshal(v.Raw, &s) != nil {
		return "", false
	}
	return s, true
}

// Parse lee un documento JSON. Ignora un BOM UTF-8 inicial.
func Parse(b []byte) (*Value, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("ventoyjson: datos extra tras el JSON")
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (*Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := &Object{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, errors.New("ventoyjson: clave no textual")
				}
				val, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				obj.Members = append(obj.Members, Member{k, val})
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return &Value{Obj: obj}, nil
		case '[':
			v := &Value{IsArr: true}
			for dec.More() {
				el, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				v.Arr = append(v.Arr, el)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, fmt.Errorf("ventoyjson: delimitador inesperado %v", t)
	case string:
		return String(t), nil
	case json.Number:
		return &Value{Raw: json.RawMessage(t.String())}, nil
	case bool:
		return &Value{Raw: json.RawMessage(strconv.FormatBool(t))}, nil
	case nil:
		return &Value{Raw: json.RawMessage("null")}, nil
	}
	return nil, fmt.Errorf("ventoyjson: token inesperado %v", tok)
}

// Marshal codifica con sangría de 4 espacios (estilo de los ejemplos de Ventoy).
func (v *Value) Marshal() []byte {
	var b bytes.Buffer
	v.write(&b, 0)
	b.WriteByte('\n')
	return b.Bytes()
}

func (v *Value) write(b *bytes.Buffer, depth int) {
	ind := strings.Repeat("    ", depth+1)
	end := strings.Repeat("    ", depth)
	switch {
	case v.Obj != nil:
		if len(v.Obj.Members) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteString("{\n")
		for i, m := range v.Obj.Members {
			b.WriteString(ind)
			b.Write(quote(m.Key))
			b.WriteString(": ")
			m.Value.write(b, depth+1)
			if i < len(v.Obj.Members)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString(end + "}")
	case v.IsArr:
		if len(v.Arr) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[\n")
		for i, el := range v.Arr {
			b.WriteString(ind)
			el.write(b, depth+1)
			if i < len(v.Arr)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString(end + "]")
	default:
		b.Write(v.Raw)
	}
}
