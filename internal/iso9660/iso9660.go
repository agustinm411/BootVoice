// Package iso9660 lee archivos de una imagen ISO9660 sin montarla.
// Entiende los nombres Rock Ridge (NM, con continuaciones CE). Sin Rock Ridge
// usa los nombres ISO9660 (sin ";1" ni el punto final), comparados sin
// distinguir mayúsculas. Solo lectura y solo lo necesario para Bootvoice.
package iso9660

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const sector = 2048

var (
	ErrNotISO   = errors.New("iso9660: no es una imagen ISO9660")
	ErrNotFound = errors.New("iso9660: no existe")
	ErrTooBig   = errors.New("iso9660: archivo demasiado grande")
)

// Entry es una entrada de directorio.
type Entry struct {
	Name  string
	IsDir bool
	Size  int64
	lba   int64
}

// FS es una imagen abierta.
type FS struct {
	r    io.ReaderAt
	f    *os.File
	root Entry
	rr   bool // la imagen usa Rock Ridge
	skip int  // bytes a saltar en el área de sistema (SUSP "SP")
}

// OpenFile abre una imagen desde un archivo.
func OpenFile(path string) (*FS, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	fs, err := Open(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	fs.f = f
	return fs, nil
}

// Close cierra el archivo si se abrió con OpenFile.
func (fs *FS) Close() error {
	if fs.f != nil {
		return fs.f.Close()
	}
	return nil
}

// Open lee el descriptor primario de volumen.
func Open(r io.ReaderAt) (*FS, error) {
	fs := &FS{r: r}
	for i := int64(16); i < 32; i++ {
		b := make([]byte, sector)
		if _, err := r.ReadAt(b, i*sector); err != nil {
			return nil, ErrNotISO
		}
		if string(b[1:6]) != "CD001" {
			return nil, ErrNotISO
		}
		if b[0] == 255 {
			break
		}
		if b[0] != 1 {
			continue
		}
		e, _, ok := parseRecord(b[156 : 156+34])
		if !ok {
			return nil, ErrNotISO
		}
		fs.root = e
		fs.root.IsDir = true
		fs.detectRR()
		return fs, nil
	}
	return nil, ErrNotISO
}

// parseRecord lee un registro de directorio. Devuelve la entrada, el área de
// sistema (system use) y si es válido.
func parseRecord(b []byte) (Entry, []byte, bool) {
	if len(b) < 34 || int(b[0]) > len(b) || b[0] < 34 {
		return Entry{}, nil, false
	}
	n := int(b[0])
	nl := int(b[32])
	if 33+nl > n {
		return Entry{}, nil, false
	}
	e := Entry{
		lba:   int64(binary.LittleEndian.Uint32(b[2:6])),
		Size:  int64(binary.LittleEndian.Uint32(b[10:14])),
		IsDir: b[25]&2 != 0,
	}
	id := b[33 : 33+nl]
	switch {
	case nl == 1 && id[0] == 0:
		e.Name = "."
	case nl == 1 && id[0] == 1:
		e.Name = ".."
	default:
		e.Name = string(id)
	}
	su := 33 + nl
	if nl%2 == 0 {
		su++
	}
	var sys []byte
	if su < n {
		sys = b[su:n]
	}
	return e, sys, true
}

// detectRR busca la marca SUSP "SP" y un "RR"/"NM"/"PX" en el registro "."
// del directorio raíz.
func (fs *FS) detectRR() {
	b := make([]byte, sector)
	if _, err := fs.r.ReadAt(b, fs.root.lba*sector); err != nil {
		return
	}
	_, sys, ok := parseRecord(b)
	if !ok || len(sys) < 7 || string(sys[0:2]) != "SP" || sys[4] != 0xBE || sys[5] != 0xEF {
		return
	}
	fs.skip = int(sys[6])
	fs.rr = true
}

// rrName extrae el nombre Rock Ridge del área de sistema (siguiendo CE).
func (fs *FS) rrName(sys []byte) (string, bool) {
	var name []byte
	found := false
	for hops := 0; hops < 8 && sys != nil; hops++ {
		var next []byte
		for len(sys) >= 4 {
			l := int(sys[2])
			if l < 4 || l > len(sys) {
				break
			}
			sig := string(sys[0:2])
			switch sig {
			case "NM":
				if l >= 5 {
					flags := sys[4]
					if flags&2 != 0 {
						name, found = []byte("."), true
					} else if flags&4 != 0 {
						name, found = []byte(".."), true
					} else {
						name = append(name, sys[5:l]...)
						found = true
					}
				}
			case "CE":
				if l >= 28 {
					blk := int64(binary.LittleEndian.Uint32(sys[4:8]))
					off := int64(binary.LittleEndian.Uint32(sys[12:16]))
					ln := int64(binary.LittleEndian.Uint32(sys[20:24]))
					if ln > 0 && ln <= sector {
						buf := make([]byte, ln)
						if _, err := fs.r.ReadAt(buf, blk*sector+off); err == nil {
							next = buf
						}
					}
				}
			case "ST":
				sys = nil
			}
			if sys == nil {
				break
			}
			sys = sys[l:]
		}
		sys = next
	}
	return string(name), found
}

func isoName(s string) string {
	if i := strings.IndexByte(s, ';'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSuffix(s, ".")
}

// readDir lee las entradas de un directorio (sin "." ni "..").
func (fs *FS) readDir(d Entry) ([]Entry, error) {
	if d.Size > 64<<20 {
		return nil, ErrTooBig
	}
	buf := make([]byte, d.Size)
	if _, err := fs.r.ReadAt(buf, d.lba*sector); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	var out []Entry
	for off := 0; off < len(buf); {
		if buf[off] == 0 {
			off = (off/sector + 1) * sector
			continue
		}
		n := int(buf[off])
		if off+n > len(buf) {
			break
		}
		e, sys, ok := parseRecord(buf[off : off+n])
		off += n
		if !ok || e.Name == "." || e.Name == ".." {
			continue
		}
		if fs.rr && len(sys) > fs.skip {
			if nm, ok := fs.rrName(sys[fs.skip:]); ok {
				e.Name = nm
			} else {
				e.Name = isoName(e.Name)
			}
		} else {
			e.Name = isoName(e.Name)
		}
		// Archivos en varias partes (multi-extent): se suman los tamaños.
		if len(out) > 0 && out[len(out)-1].Name == e.Name && !e.IsDir {
			out[len(out)-1].Size += e.Size
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// Stat busca una ruta absoluta ("/boot/grub/grub.cfg"). Primero compara el
// nombre exacto y luego sin distinguir mayúsculas.
func (fs *FS) Stat(path string) (Entry, error) {
	cur := fs.root
	for _, part := range strings.Split(strings.Trim(path, "/"), "/") {
		if part == "" {
			continue
		}
		if !cur.IsDir {
			return Entry{}, ErrNotFound
		}
		list, err := fs.readDir(cur)
		if err != nil {
			return Entry{}, err
		}
		found := -1
		for i, e := range list {
			if e.Name == part {
				found = i
				break
			}
		}
		if found < 0 {
			for i, e := range list {
				if strings.EqualFold(e.Name, part) {
					found = i
					break
				}
			}
		}
		if found < 0 {
			return Entry{}, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		cur = list[found]
	}
	return cur, nil
}

// Exists indica si la ruta existe.
func (fs *FS) Exists(path string) bool {
	_, err := fs.Stat(path)
	return err == nil
}

// ReadDir lista un directorio.
func (fs *FS) ReadDir(path string) ([]Entry, error) {
	e, err := fs.Stat(path)
	if err != nil {
		return nil, err
	}
	if !e.IsDir {
		return nil, fmt.Errorf("iso9660: %s no es un directorio", path)
	}
	return fs.readDir(e)
}

// ReadFile lee un archivo de hasta max bytes (contiguo, como los de
// configuración que se buscan aquí).
func (fs *FS) ReadFile(path string, max int64) ([]byte, error) {
	e, err := fs.Stat(path)
	if err != nil {
		return nil, err
	}
	if e.IsDir {
		return nil, fmt.Errorf("iso9660: %s es un directorio", path)
	}
	if e.Size > max {
		return nil, ErrTooBig
	}
	b := make([]byte, e.Size)
	if _, err := fs.r.ReadAt(b, e.lba*sector); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return b, nil
}
