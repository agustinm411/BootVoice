package a11y

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/agustinm411/bootvoice/internal/ventoyjson"
)

// ErrUserConfig indica que ventoy.json ya tiene conf_replace o injection
// propios para esa imagen: se respetan y Bootvoice no añade nada.
var ErrUserConfig = errors.New("a11y: la imagen ya tiene configuración propia en ventoy.json")

// Sufijos de modo que acepta Ventoy para cada plugin.
var modeSuffixes = []string{"", "_legacy", "_uefi", "_ia32", "_aa64", "_mips"}

func ventoyJSON(root string) string { return filepath.Join(root, "ventoy", "ventoy.json") }

// section elige la clave que Ventoy usará en ese modo: "base_modo" si existe,
// si no "base".
func section(obj *ventoyjson.Object, base, mode string) string {
	if obj.Get(base+"_"+mode) != nil {
		return base + "_" + mode
	}
	return base
}

func str(v *ventoyjson.Value, k string) string {
	if v == nil || v.Obj == nil {
		return ""
	}
	s, _ := v.Obj.Get(k).Str()
	return s
}

func ours(p string) bool { return strings.HasPrefix(p, Dir+"/") }

// isParent replica ventoy_plugin_is_parent: parent es un directorio de image.
func isParent(parent, image string) bool {
	parent = strings.TrimSuffix(parent, "/")
	return len(parent) < len(image) && strings.HasPrefix(image, parent+"/")
}

// userConfig indica si el usuario ya configuró conf_replace o injection que
// Ventoy aplicaría a esa imagen en ese modo.
func userConfig(root *ventoyjson.Value, image, mode string) bool {
	if root == nil || root.Obj == nil {
		return false
	}
	if arr := root.Obj.Get(section(root.Obj, "conf_replace", mode)); arr != nil {
		for _, e := range arr.Arr {
			if str(e, "iso") == image && !ours(str(e, "new")) {
				return true
			}
		}
	}
	if arr := root.Obj.Get(section(root.Obj, "injection", mode)); arr != nil {
		for _, e := range arr.Arr {
			if ours(str(e, "archive")) {
				continue
			}
			if str(e, "image") == image || isParent(str(e, "parent"), image) {
				return true
			}
		}
	}
	return false
}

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

func obj(members ...ventoyjson.Member) *ventoyjson.Value {
	return &ventoyjson.Value{Obj: &ventoyjson.Object{Members: members}}
}

func appendTo(root *ventoyjson.Value, key string, v *ventoyjson.Value) {
	arr := root.Obj.Get(key)
	if arr == nil || arr.Obj != nil || (!arr.IsArr && arr.Arr == nil) {
		arr = &ventoyjson.Value{IsArr: true}
		root.Obj.Set(key, arr)
	}
	arr.IsArr = true
	arr.Arr = append(arr.Arr, v)
}

// Apply escribe los archivos del plan y sus entradas en ventoy.json (antes
// quita las entradas anteriores de Bootvoice). Si el usuario ya configuró
// esa imagen, no toca nada y devuelve ErrUserConfig.
func Apply(root string, p *Plan) error {
	if !p.Speech() {
		return nil
	}
	cur, err := ventoyjson.Load(ventoyJSON(root))
	if err != nil {
		return fmt.Errorf("ventoy.json inválido, no se modifica: %w", err)
	}
	if userConfig(cur, p.Image, p.Mode) {
		return ErrUserConfig
	}
	dir := LocalDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range p.Files {
		if err := ventoyjson.WriteAtomic(filepath.Join(dir, f.Name), f.Data); err != nil {
			return err
		}
	}
	return ventoyjson.UpdateFile(ventoyJSON(root), func(v *ventoyjson.Value) error {
		if v.Obj == nil {
			return errors.New("ventoy.json no es un objeto")
		}
		Strip(v)
		if len(p.Replace) > 0 {
			key := section(v.Obj, "conf_replace", p.Mode)
			for _, r := range p.Replace {
				m := []ventoyjson.Member{
					{Key: "iso", Value: ventoyjson.String(p.Image)},
					{Key: "org", Value: ventoyjson.String(r.Org)},
					{Key: "new", Value: ventoyjson.String(r.New)},
				}
				if r.Img > 0 {
					m = append(m, ventoyjson.Member{Key: "img", Value: &ventoyjson.Value{Raw: json.RawMessage(strconv.Itoa(r.Img))}})
				}
				appendTo(v, key, obj(m...))
			}
		}
		if p.Inject != "" {
			appendTo(v, section(v.Obj, "injection", p.Mode), obj(
				ventoyjson.Member{Key: "image", Value: ventoyjson.String(p.Image)},
				ventoyjson.Member{Key: "archive", Value: ventoyjson.String(p.Inject)},
			))
		}
		return nil
	})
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
	// El equipo puede apagarse en el selector: que el borrado llegue al disco.
	if removed {
		unix.Sync()
	}
	return changed, nil
}
