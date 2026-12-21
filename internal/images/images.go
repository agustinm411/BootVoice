// Package images busca en la partición de Ventoy las imágenes que Ventoy sabe arrancar.
package images

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Image es una imagen arrancable.
type Image struct {
	Path string // ruta desde la raíz de la partición, con "/" inicial (formato Ventoy)
	Name string // texto que se lee en voz alta
	// Problem es el problema que se vio en la cabecera del archivo
	// (Truncated, NotBootable, Unknown) o "" si ninguno. Ver Check.
	Problem string
}

// Options controla la búsqueda.
type Options struct {
	UEFI       bool   // los .efi solo arrancan en UEFI
	SearchRoot string // VTOY_DEFAULT_SEARCH_ROOT, si está definido
	// Other: otra unidad (disco interno...). Se saltan las carpetas del
	// sistema, no se listan .efi (hay muchos en las particiones EFI), se
	// baja como mucho MaxDepth carpetas y se para en Deadline.
	Other    bool
	MaxDepth int
	Deadline time.Time
}

// Carpetas de sistema que no se recorren en otras unidades (en minúsculas,
// en la raíz de la partición).
var otherSkip = map[string]bool{
	"/windows": true, "/program files": true, "/program files (x86)": true,
	"/programdata": true, "/recovery": true, "/$winreagent": true, "/msocache": true,
	"/boot": true, "/efi": true, "/proc": true, "/sys": true, "/dev": true, "/run": true,
	"/usr": true, "/var": true, "/etc": true, "/lib": true, "/lib32": true, "/lib64": true,
	"/bin": true, "/sbin": true, "/snap": true, "/opt": true, "/tmp": true, "/srv": true,
	"/ventoy": true, "/speech-enabled-boot": true,
}

var errDeadline = errors.New("tiempo agotado")

var exts = map[string]bool{".iso": true, ".img": true, ".vhd": true, ".vhdx": true, ".wim": true, ".vtoy": true, ".efi": true}

var skipDirs = map[string]bool{
	"/ventoy": true, "/speech-enabled-boot": true, "/system volume information": true,
	"/$recycle.bin": true, "/lost+found": true,
}

// Scan recorre root y devuelve las imágenes ordenadas como en Ventoy
// (por ruta, sin distinguir mayúsculas).
func Scan(root string, opt Options) ([]Image, error) {
	start := root
	if opt.SearchRoot != "" && strings.HasPrefix(opt.SearchRoot, "/") {
		start = filepath.Join(root, filepath.FromSlash(opt.SearchRoot))
	}
	var out []Image
	if opt.Other && fileExists(filepath.Join(root, ".ventoyignore")) {
		return nil, nil
	}
	err := filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
		if !opt.Deadline.IsZero() && time.Now().After(opt.Deadline) {
			return errDeadline
		}
		if err != nil {
			if p == start {
				return err
			}
			return nil // un directorio ilegible no detiene la búsqueda
		}
		rel, _ := filepath.Rel(root, p)
		vpath := "/" + filepath.ToSlash(rel)
		if d.IsDir() {
			if p == start {
				return nil
			}
			low := strings.ToLower(vpath)
			if strings.HasPrefix(d.Name(), ".") || skipDirs[low] {
				return filepath.SkipDir
			}
			if opt.Other {
				if otherSkip[low] || strings.EqualFold(d.Name(), "AppData") {
					return filepath.SkipDir
				}
				if opt.MaxDepth > 0 && strings.Count(vpath, "/") > opt.MaxDepth {
					return filepath.SkipDir
				}
			}
			// Ventoy ignora los directorios que contienen .ventoyignore.
			if fileExists(filepath.Join(p, ".ventoyignore")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if !exts[ext] || (ext == ".efi" && (!opt.UEFI || opt.Other)) {
			return nil
		}
		out = append(out, Image{Path: vpath, Problem: Check(p)})
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path)
	})
	if errors.Is(err, errDeadline) {
		err = nil // se devuelve lo encontrado hasta ahí
	}
	return out, err
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// Las imágenes de otras unidades se nombran "DRIVE:uuid:/ruta". El uuid es el
// del sistema de archivos, en el formato de GRUB.
const drivePrefix = "DRIVE:"

// DrivePath arma la ruta de una imagen de otra unidad.
func DrivePath(uuid, p string) string { return drivePrefix + uuid + ":" + p }

// ParseDrivePath separa una ruta de DrivePath. ok es false si es una imagen
// de la memoria de Ventoy.
func ParseDrivePath(s string) (uuid, p string, ok bool) {
	rest, found := strings.CutPrefix(s, drivePrefix)
	if !found {
		return "", "", false
	}
	uuid, p, found = strings.Cut(rest, ":")
	if !found || uuid == "" || !strings.HasPrefix(p, "/") {
		return "", "", false
	}
	return uuid, p, true
}

// VentoyType es el tipo que Ventoy usa para arrancar la imagen
// (iso_common_menuentry, wim_..., img_..., vhd_..., vtoy_...).
func VentoyType(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".iso":
		return "iso"
	case ".wim":
		return "wim"
	case ".img":
		return "img"
	case ".vhd", ".vhdx":
		return "vhd"
	case ".vtoy":
		return "vtoy"
	case ".efi":
		return "efi"
	}
	return ""
}
