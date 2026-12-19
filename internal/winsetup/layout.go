package winsetup

import (
	"encoding/binary"
	"sort"
	"strings"
	"unicode/utf16"
)

// Lectura de las estructuras que devuelve DeviceIoControl (x64). Sin
// dependencias de Windows, para probarlas en cualquier sistema.

var le = binary.LittleEndian

const busTypeUsb = 7

type volExtent struct {
	disk   int
	offset int64
	length int64
}

// parseExtents lee VOLUME_DISK_EXTENTS: NumberOfDiskExtents (4 bytes y 4 de
// relleno) y DISK_EXTENT {DiskNumber, relleno, StartingOffset, ExtentLength}.
// Un volumen repartido en varios discos no sirve: solo se usa el primero.
func parseExtents(b []byte) (volExtent, bool) {
	if len(b) < 32 || le.Uint32(b[0:]) < 1 {
		return volExtent{}, false
	}
	return volExtent{
		disk:   int(le.Uint32(b[8:])),
		offset: int64(le.Uint64(b[16:])),
		length: int64(le.Uint64(b[24:])),
	}, true
}

// parseDeviceDescriptor lee STORAGE_DEVICE_DESCRIPTOR: RemovableMedia (10),
// VendorIdOffset (12), ProductIdOffset (16), BusType (28).
func parseDeviceDescriptor(b []byte, d *Disk) {
	if len(b) < 32 {
		return
	}
	d.Removable = b[10] != 0
	d.Vendor = cstr(b, le.Uint32(b[12:]))
	d.Product = cstr(b, le.Uint32(b[16:]))
	d.USB = le.Uint32(b[28:]) == busTypeUsb
}

// cstr lee una cadena ANSI terminada en cero desde off.
func cstr(b []byte, off uint32) string {
	if off == 0 || int(off) >= len(b) {
		return ""
	}
	end := int(off)
	for end < len(b) && b[end] != 0 {
		end++
	}
	return strings.TrimSpace(string(b[off:end]))
}

// parseLayout lee DRIVE_LAYOUT_INFORMATION_EX: cabecera de 48 bytes
// (PartitionStyle, PartitionCount, unión MBR/GPT) y entradas
// PARTITION_INFORMATION_EX de 144: StartingOffset (8), PartitionLength (16),
// y en la unión (32): MBR PartitionType (1 byte) o GPT Name (72, 36 UTF-16).
func parseLayout(b []byte) []Part {
	if len(b) < 48 {
		return nil
	}
	style := le.Uint32(b[0:])
	count := int(le.Uint32(b[4:]))
	var parts []Part
	for i := 0; i < count; i++ {
		if len(b) < 48+(i+1)*144 {
			break
		}
		e := b[48+i*144:]
		p := Part{Offset: int64(le.Uint64(e[8:])), Length: int64(le.Uint64(e[16:]))}
		if p.Length == 0 {
			continue
		}
		if style == 1 { // GPT
			name := make([]uint16, 0, 36)
			for j := 0; j < 36; j++ {
				c := le.Uint16(e[72+2*j:])
				if c == 0 {
					break
				}
				name = append(name, c)
			}
			p.Name = string(utf16.Decode(name))
		} else {
			p.MBRType = e[32]
		}
		parts = append(parts, p)
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].Offset < parts[j].Offset })
	return parts
}

// markSystem: si no se pudo saber qué disco tiene Windows, por prudencia se
// tratan como de sistema todos los que no son USB.
func markSystem(ds []Disk) {
	for _, d := range ds {
		if d.System {
			return
		}
	}
	for i := range ds {
		if !ds[i].USB {
			ds[i].System = true
		}
	}
}
