// Package winsetup es el instalador de Speech-Enabled Boot para Windows: encuentra las
// memorias con Ventoy, instala o quita Speech-Enabled Boot y, con Ventoy2Disk.exe en
// modo línea de comandos (VTOYCLI), prepara una memoria con Ventoy.
//
// La lógica no depende de Windows (se prueba en Linux con un Platform falso);
// platform_windows.go habla con el sistema.
package winsetup

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agustinm411/speech-enabled-boot/internal/install"
)

const (
	// Ventoy deja la partición de datos a 1 MiB del principio del disco y
	// VTOYEFI, de 32 MiB, justo después.
	ventoyDataOffset = 1 << 20
	ventoyEFISize    = 32 << 20
)

// Volume es una partición con sistema de archivos que Windows reconoce.
type Volume struct {
	Path    string   // \\?\Volume{GUID}\ (siempre con barra final)
	Letters []string // por ejemplo "E:\"
	Label   string
	FS      string
	Offset  int64 // dentro del disco
	Length  int64
}

// Root es la carpeta raíz del volumen: la letra si tiene, si no la ruta GUID.
func (v Volume) Root() string {
	if len(v.Letters) > 0 {
		return v.Letters[0]
	}
	return v.Path
}

// Name es cómo se nombra el volumen al usuario.
func (v Volume) Name() string {
	if len(v.Letters) > 0 {
		return strings.TrimSuffix(v.Letters[0], `\`)
	}
	return v.Path
}

// Part es una entrada de la tabla de particiones.
type Part struct {
	Offset  int64
	Length  int64
	Name    string // nombre GPT
	MBRType byte   // tipo MBR (0 en GPT)
}

// Disk es un disco físico (\\.\PhysicalDriveN).
type Disk struct {
	Number    int
	Vendor    string
	Product   string
	Size      int64
	USB       bool
	Removable bool
	System    bool   // tiene Windows: nunca se ofrece para Ventoy
	Parts     []Part // ordenadas por posición; vacío si no se pudo leer
	Volumes   []Volume
	// VentoyVersion se lee de VTOYEFI (grub/grub.cfg); vacío si no hay Ventoy
	// o no se pudo leer.
	VentoyVersion string
}

// Model es fabricante y modelo, sin espacios sobrantes.
func (d Disk) Model() string {
	m := strings.TrimSpace(strings.TrimSpace(d.Vendor) + " " + strings.TrimSpace(d.Product))
	if m == "" {
		return "?"
	}
	return strings.Join(strings.Fields(m), " ")
}

// Ventoy devuelve la partición de datos (y VTOYEFI, si Windows la muestra)
// cuando el disco tiene Ventoy. Se reconoce por la tabla de particiones: la 1
// a 1 MiB y la 2, de 32 MiB, justo después, llamada VTOYEFI (GPT) o de tipo
// 0xEF (MBR). Sin tabla, por la etiqueta VTOYEFI del volumen.
func (d Disk) Ventoy() (data, efi *Volume, ok bool) {
	var efiOff int64 = -1
	if len(d.Parts) >= 2 {
		p1, p2 := d.Parts[0], d.Parts[1]
		if p1.Offset == ventoyDataOffset && p2.Offset == p1.Offset+p1.Length &&
			p2.Length == ventoyEFISize && (strings.EqualFold(p2.Name, "VTOYEFI") || p2.MBRType == 0xEF) {
			efiOff = p2.Offset
		}
	} else {
		for _, v := range d.Volumes {
			if strings.EqualFold(v.Label, "VTOYEFI") && v.Length == ventoyEFISize {
				efiOff = v.Offset
			}
		}
	}
	if efiOff < 0 {
		return nil, nil, false
	}
	for i := range d.Volumes {
		v := &d.Volumes[i]
		switch {
		case v.Offset == efiOff:
			efi = v
		case v.Offset == ventoyDataOffset && v.Offset+v.Length == efiOff:
			data = v
		}
	}
	return data, efi, data != nil
}

var reVentoyVersion = regexp.MustCompile(`(?m)^\s*set\s+VENTOY_VERSION="([^"]+)"`)

// ReadVentoyVersion lee la versión de Ventoy de la raíz de VTOYEFI.
func ReadVentoyVersion(efiRoot string) string {
	f, err := os.Open(filepath.Join(efiRoot, "grub", "grub.cfg"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if m := reVentoyVersion.FindStringSubmatch(sc.Text()); m != nil {
			return m[1]
		}
	}
	return ""
}

// HasInstall dice si la partición de datos ya tiene Speech-Enabled Boot, o
// la versión anterior (Bootvoice), que la instalación actualiza.
func HasInstall(root string) bool {
	_, err := os.Stat(filepath.Join(root, "speech-enabled-boot", "speech-enabled-boot.iso"))
	return err == nil || install.HasLegacy(root)
}

// sizeText da el tamaño en GB (o MB) con una cifra decimal.
func sizeText(n int64, lang string) string {
	unit, v := "GB", float64(n)/1e9
	if v < 1 {
		unit, v = "MB", float64(n)/1e6
	}
	s := fmt.Sprintf("%.1f", v)
	s = strings.TrimSuffix(s, ".0")
	if lang == "es" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s + " " + unit
}
