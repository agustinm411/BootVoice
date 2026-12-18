// Package images busca en la partición de Ventoy las imágenes que Ventoy sabe arrancar.
package images

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Image es una imagen arrancable.
type Image struct {
	Path string // ruta desde la raíz de la partición, con "/" inicial (formato Ventoy)
	Name string // texto que se lee en voz alta
}

// Options controla la búsqueda.
type Options struct {
	UEFI       bool   // los .efi solo arrancan en UEFI
	SearchRoot string // VTOY_DEFAULT_SEARCH_ROOT, si está definido
}

var exts = map[string]bool{".iso": true, ".img": true, ".vhd": true, ".vhdx": true, ".wim": true, ".vtoy": true, ".efi": true}

var skipDirs = map[string]bool{
	"/ventoy": true, "/bootvoice": true, "/system volume information": true,
	"/$recycle.bin": true, "/lost+found": true, "/efi": true,
}

// Scan recorre root y devuelve las imágenes ordenadas como en Ventoy
// (por ruta, sin distinguir mayúsculas).
func Scan(root string, opt Options) ([]Image, error) {
	start := root
	if opt.SearchRoot != "" && strings.HasPrefix(opt.SearchRoot, "/") {
		start = filepath.Join(root, filepath.FromSlash(opt.SearchRoot))
	}
	var out []Image
	err := filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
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
			if strings.HasPrefix(d.Name(), ".") || skipDirs[strings.ToLower(vpath)] {
				return filepath.SkipDir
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
		if !exts[ext] || (ext == ".efi" && !opt.UEFI) {
			return nil
		}
		out = append(out, Image{Path: vpath})
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path)
	})
	return out, err
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
