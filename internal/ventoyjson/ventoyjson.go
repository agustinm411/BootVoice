package ventoyjson

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// Hook es el valor de VTOY_DEFAULT_IMAGE que hace que Ventoy ejecute
	// ventoy_grub.cfg al arrancar. "speech-enabled-boot" llega al script como $default
	// y le permite distinguir el arranque automático de una pulsación de F6.
	Hook      = "F6>speech-enabled-boot"
	ImagePath = "/speech-enabled-boot/speech-enabled-boot.iso"
	Alias     = "Speech-Enabled Boot"
	keyDefImg = "VTOY_DEFAULT_IMAGE"

	// Valores de la versión anterior, cuando el programa se llamaba
	// Bootvoice: se reconocen como propios para migrar y desinstalar.
	LegacyHook      = "F6>bootvoice"
	LegacyImagePath = "/bootvoice/bootvoice.iso"
)

// IsHook indica si v es el gancho de este programa (actual o anterior).
func IsHook(v string) bool {
	return strings.HasPrefix(v, Hook) || strings.HasPrefix(v, LegacyHook)
}

// controlSections son las variantes del plugin "control" que admite Ventoy.
var controlSections = []string{
	"control", "control_legacy", "control_uefi", "control_ia32", "control_aa64", "control_mips",
}

// Previous guarda los valores de VTOY_DEFAULT_IMAGE anteriores a la instalación,
// por sección, para poder restaurarlos al desinstalar.
type Previous map[string]string

func rootObject(v *Value) (*Object, error) {
	if v == nil || v.Obj == nil {
		return nil, errors.New("ventoy.json: la raíz no es un objeto")
	}
	return v.Obj, nil
}

func findDefault(arr *Value) (int, string) {
	for i, el := range arr.Arr {
		if el.Obj == nil {
			continue
		}
		if v := el.Obj.Get(keyDefImg); v != nil {
			s, _ := v.Str()
			return i, s
		}
	}
	return -1, ""
}

func entry(k, v string) *Value {
	return &Value{Obj: &Object{Members: []Member{{k, String(v)}}}}
}

// Install añade el gancho de Speech-Enabled Boot. Devuelve los valores previos.
func Install(root *Value) (Previous, error) {
	obj, err := rootObject(root)
	if err != nil {
		return nil, err
	}
	prev := Previous{}
	for _, sec := range controlSections {
		arr := obj.Get(sec)
		if arr == nil {
			if sec != "control" {
				continue
			}
			arr = &Value{IsArr: true}
			obj.Set(sec, arr)
		}
		if !arr.IsArr {
			return nil, fmt.Errorf("ventoy.json: %q no es un arreglo", sec)
		}
		i, old := findDefault(arr)
		if i < 0 {
			arr.Arr = append(arr.Arr, entry(keyDefImg, Hook))
			continue
		}
		if !IsHook(old) {
			prev[sec] = old
		}
		arr.Arr[i] = entry(keyDefImg, Hook)
	}
	// Alias legible en el menú normal de Ventoy.
	ma := obj.Get("menu_alias")
	if ma == nil {
		ma = &Value{IsArr: true}
		obj.Set("menu_alias", ma)
	}
	if !ma.IsArr {
		return nil, errors.New(`ventoy.json: "menu_alias" no es un arreglo`)
	}
	if i := aliasIndexOf(ma, LegacyImagePath); i >= 0 {
		ma.Arr = append(ma.Arr[:i], ma.Arr[i+1:]...)
	}
	if aliasIndex(ma) < 0 {
		ma.Arr = append(ma.Arr, &Value{Obj: &Object{Members: []Member{
			{"image", String(ImagePath)}, {"alias", String(Alias)},
		}}})
	}
	return prev, nil
}

func aliasIndex(ma *Value) int { return aliasIndexOf(ma, ImagePath) }

func aliasIndexOf(ma *Value, path string) int {
	for i, el := range ma.Arr {
		if el.Obj == nil {
			continue
		}
		if s, _ := el.Obj.Get("image").Str(); s == path {
			return i
		}
	}
	return -1
}

// Uninstall quita el gancho y restaura los valores previos.
func Uninstall(root *Value, prev Previous) error {
	obj, err := rootObject(root)
	if err != nil {
		return err
	}
	for _, sec := range controlSections {
		arr := obj.Get(sec)
		if arr == nil || !arr.IsArr {
			continue
		}
		i, cur := findDefault(arr)
		if i < 0 || !IsHook(cur) {
			continue
		}
		if old, ok := prev[sec]; ok {
			arr.Arr[i] = entry(keyDefImg, old)
		} else {
			arr.Arr = append(arr.Arr[:i], arr.Arr[i+1:]...)
		}
		if len(arr.Arr) == 0 {
			obj.Delete(sec)
		}
	}
	if ma := obj.Get("menu_alias"); ma != nil && ma.IsArr {
		for _, p := range []string{ImagePath, LegacyImagePath} {
			if i := aliasIndexOf(ma, p); i >= 0 {
				ma.Arr = append(ma.Arr[:i], ma.Arr[i+1:]...)
			}
		}
		if len(ma.Arr) == 0 {
			obj.Delete("menu_alias")
		}
	}
	return nil
}

// Aliases devuelve los alias de menu_alias por ruta de imagen.
func Aliases(root *Value) map[string]string {
	out := map[string]string{}
	if root == nil || root.Obj == nil {
		return out
	}
	for _, m := range root.Obj.Members {
		if !strings.HasPrefix(m.Key, "menu_alias") || !m.Value.IsArr {
			continue
		}
		for _, el := range m.Value.Arr {
			if el.Obj == nil {
				continue
			}
			img, ok1 := el.Obj.Get("image").Str()
			al, ok2 := el.Obj.Get("alias").Str()
			if ok1 && ok2 && img != ImagePath {
				out[img] = al
			}
		}
	}
	return out
}

// ControlValue devuelve el valor de una clave del plugin "control" (p. ej. VTOY_DEFAULT_SEARCH_ROOT).
func ControlValue(root *Value, key string) string {
	if root == nil || root.Obj == nil {
		return ""
	}
	arr := root.Obj.Get("control")
	if arr == nil || !arr.IsArr {
		return ""
	}
	for _, el := range arr.Arr {
		if el.Obj != nil {
			if s, ok := el.Obj.Get(key).Str(); ok {
				return s
			}
		}
	}
	return ""
}

// Load lee y analiza un ventoy.json. Si no existe, devuelve un objeto vacío.
func Load(path string) (*Value, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Value{Obj: &Object{}}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// UpdateFile aplica fn al ventoy.json de forma segura:
//  1. Si el JSON actual es inválido, no toca nada y devuelve error.
//  2. Guarda una copia de respaldo (path + ".speech-enabled-boot.bak").
//  3. Escribe en un temporal, hace fsync, lo valida y lo renombra encima.
func UpdateFile(path string, fn func(*Value) error) error {
	orig, err := os.ReadFile(path)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var root *Value
	if exists {
		if root, err = Parse(orig); err != nil {
			return fmt.Errorf("ventoy.json inválido, no se modifica: %w", err)
		}
	} else {
		root = &Value{Obj: &Object{}}
	}
	if err := fn(root); err != nil {
		return err
	}
	out := root.Marshal()
	if _, err := Parse(out); err != nil {
		return fmt.Errorf("error interno al generar ventoy.json: %w", err)
	}
	if exists {
		if err := writeSync(path+".speech-enabled-boot.bak", orig); err != nil {
			return fmt.Errorf("no se pudo crear el respaldo: %w", err)
		}
	}
	return WriteAtomic(path, out)
}

// WriteAtomic escribe data en path mediante temporal + fsync + rename.
func WriteAtomic(path string, data []byte) error {
	tmp := path + ".speech-enabled-boot.tmp"
	if err := writeSync(tmp, data); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

func writeSync(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
