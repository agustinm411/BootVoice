package images

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Problemas que puede tener una imagen (Image.Problem). Vacío: no se vio
// ningún problema. La revisión solo lee la cabecera del archivo: una imagen
// sin problema visible puede estar dañada igual.
const (
	Truncated   = "truncated"    // el archivo es más chico de lo que declara (copia o descarga cortada)
	NotBootable = "not_bootable" // ISO sin registro de arranque El Torito
	Unknown     = "unknown"      // la cabecera no es la del formato (dañado o renombrado)
)

const (
	isoSector      = 2048
	isoDescStart   = 16 * isoSector // primer descriptor de volumen
	isoMaxDescs    = 32
	elToritoID     = "EL TORITO SPECIFICATION"
	vhdFooterBytes = 512
)

// Check revisa la cabecera del archivo p según su extensión y devuelve el
// problema encontrado ("" si ninguno). Un archivo que no se puede leer da
// Unknown.
func Check(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return Unknown
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() == 0 {
		return Unknown
	}
	size := st.Size()
	head := make([]byte, 4096)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	switch strings.ToLower(filepath.Ext(p)) {
	case ".iso":
		return checkISO(f, size)
	case ".img":
		// Imagen de disco: firma de arranque 55 AA del MBR (también la
		// llevan los discos GPT, en su MBR de protección).
		if len(head) >= 512 && head[510] == 0x55 && head[511] == 0xAA {
			return ""
		}
		return Unknown
	case ".vhd":
		// VHD fijo: pie "conectix" en los últimos 512 bytes (si falta, el
		// archivo quedó cortado). VHD dinámico: copia del pie al principio.
		if bytes.HasPrefix(head, []byte("conectix")) {
			return ""
		}
		if size >= vhdFooterBytes {
			foot := make([]byte, 8)
			if _, err := f.ReadAt(foot, size-vhdFooterBytes); err == nil && string(foot) == "conectix" {
				return ""
			}
		}
		return Unknown
	case ".vhdx":
		if bytes.HasPrefix(head, []byte("vhdxfile")) {
			return ""
		}
		return Unknown
	case ".wim":
		if bytes.HasPrefix(head, []byte("MSWIM\x00\x00\x00")) {
			return ""
		}
		return Unknown
	case ".efi":
		if bytes.HasPrefix(head, []byte("MZ")) {
			return ""
		}
		return Unknown
	}
	return "" // .vtoy y otros: no se revisan
}

// checkISO busca los descriptores de volumen ISO 9660: el primario (con el
// tamaño del volumen) y el de arranque El Torito.
func checkISO(f *os.File, size int64) string {
	sec := make([]byte, isoSector)
	iso9660, bootable, udf := false, false, false
	var volBytes int64
	for i := 0; i < isoMaxDescs; i++ {
		if _, err := f.ReadAt(sec, isoDescStart+int64(i)*isoSector); err != nil {
			break
		}
		id := string(sec[1:6])
		switch id {
		case "CD001":
		case "BEA01", "NSR02", "NSR03", "TEA01":
			udf = true // ISO solo UDF: no se puede revisar más
			continue
		default:
			i = isoMaxDescs // fin de los descriptores
			continue
		}
		iso9660 = true
		switch sec[0] {
		case 0: // registro de arranque
			if strings.HasPrefix(string(sec[7:]), elToritoID) {
				bootable = true
			}
		case 1: // descriptor primario
			blocks := int64(binary.LittleEndian.Uint32(sec[80:84]))
			bsize := int64(binary.LittleEndian.Uint16(sec[128:130]))
			volBytes = blocks * bsize
		case 255: // terminador
			i = isoMaxDescs
		}
	}
	switch {
	case !iso9660 && udf:
		return ""
	case !iso9660:
		return Unknown
	case volBytes > 0 && size < volBytes:
		return Truncated
	case !bootable:
		return NotBootable
	}
	return ""
}
