// Package a11y quita los restos de la antigua "voz en el sistema elegido":
// versiones anteriores de Bootvoice añadían a ventoy.json entradas one-shot
// (conf_replace, injection) y archivos en /bootvoice/a11y. Ya no se crean;
// esto solo limpia memorias que las tengan.
package a11y

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/agustinm411/speech-enabled-boot/internal/ventoyjson"
)

// Sufijos de modo que acepta Ventoy para cada plugin.
var modeSuffixes = []string{"", "_legacy", "_uefi", "_ia32", "_aa64", "_mips"}

// Dir es el directorio de esos archivos, relativo a la raíz de la memoria.
const Dir = "/bootvoice/a11y"

// LocalDir es Dir dentro de la memoria montada en root.
func LocalDir(root string) string { return filepath.Join(root, filepath.FromSlash(Dir)) }

func ventoyJSON(root string) string { return filepath.Join(root, "ventoy", "ventoy.json") }

func str(v *ventoyjson.Value, k string) string {
	if v == nil || v.Obj == nil {
		return ""
	}
	s, _ := v.Obj.Get(k).Str()
	return s
}

func ours(p string) bool { return strings.HasPrefix(p, Dir+"/") }

// Strip quita de root las entradas de Bootvoice. Borra un arreglo que queda
// vacío solo si contenía únicamente entradas de Bootvoice.
func Strip(root *ventoyjson.Value) bool {
	if root == nil || root.Obj == nil {
		return false
	}
	changed := false
	for _, base := range []string{"conf_replace", "injection"} {
		field := "new"
		if base == "injection" {
			field = "archive"
		}
		for _, suf := range modeSuffixes {
			key := base + suf
			arr := root.Obj.Get(key)
			if arr == nil || !arr.IsArr && arr.Arr == nil {
				continue
			}
			var keep []*ventoyjson.Value
			for _, e := range arr.Arr {
				if ours(str(e, field)) {
					changed = true
					continue
				}
				keep = append(keep, e)
			}
			if len(keep) == len(arr.Arr) {
				continue
			}
			if len(keep) == 0 {
				root.Obj.Delete(key)
			} else {
				arr.Arr = keep
			}
		}
	}
	return changed
}

// Cleanup quita las entradas de Bootvoice de ventoy.json (solo escribe si hay
// alguna) y borra los archivos generados en Dir (no las reglas). Devuelve si
// cambió ventoy.json.
func Cleanup(root string) (bool, error) {
	changed := false
	cur, err := ventoyjson.Load(ventoyJSON(root))
	if err != nil {
		return false, err
	}
	if Strip(cur) { // cur es una copia leída solo para comprobar
		if err := ventoyjson.UpdateFile(ventoyJSON(root), func(v *ventoyjson.Value) error {
			Strip(v)
			return nil
		}); err != nil {
			return false, err
		}
		changed = true
	}
	dir := LocalDir(root)
	entries, _ := os.ReadDir(dir)
	removed := false
	for _, e := range entries {
		if e.Type().IsRegular() {
			if os.Remove(filepath.Join(dir, e.Name())) == nil {
				removed = true
			}
		}
	}
	if os.Remove(dir) == nil { // vacío (sin reglas propias)
		removed = true
	}
	// El equipo puede apagarse en el selector: que el borrado llegue al disco.
	if removed {
		syncDisks()
	}
	return changed, nil
}
