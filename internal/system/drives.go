package system

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// Drive es una partición de otra unidad (disco interno, otra memoria),
// montada solo para lectura.
type Drive struct {
	Disk  string // disco al que pertenece (sda)
	Dev   string // /dev/sda2
	FS    string // exfat, vfat, ntfs3, ext4, xfs
	UUID  string // en el formato de GRUB (search --fs-uuid)
	Mount string
}

// Sistemas de archivos que Ventoy sabe leer para arrancar una imagen de otra
// unidad (ventoy_get_fs_type), con las opciones que se prueban.
var otherFS = []struct {
	name string
	opts []string
}{
	{"ntfs3", []string{""}},
	{"exfat", []string{""}},
	{"vfat", []string{"utf8", ""}},
	{"ext4", []string{""}},
	{"xfs", []string{"norecovery"}},
}

// skipBlock son dispositivos que no se revisan.
func skipBlock(name string) bool {
	for _, p := range []string{"loop", "ram", "zram", "sr", "dm-", "md", "nbd", "fd"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// diskOf devuelve el disco al que pertenece un dispositivo de bloque
// ("sda1" -> "sda", "sda" -> "sda").
func diskOf(name string) string {
	if _, err := os.Stat(filepath.Join(sysBlock, name, "partition")); err == nil {
		if l, err := filepath.EvalSymlinks(filepath.Join(sysBlock, name)); err == nil {
			return filepath.Base(filepath.Dir(l))
		}
	}
	return name
}

var sysBlock = "/sys/class/block"

// otherCandidates lista las particiones de los discos que no son el de
// Ventoy (excludeDev, por ejemplo /dev/sdb1), y los discos sin particiones.
func otherCandidates(excludeDev string) []string {
	skipDisk := diskOf(filepath.Base(excludeDev))
	ents, _ := os.ReadDir(sysBlock)
	hasParts := map[string]bool{}
	var parts, disks []string
	for _, e := range ents {
		n := e.Name()
		if skipBlock(n) {
			continue
		}
		if _, err := os.Stat(filepath.Join(sysBlock, n, "partition")); err == nil {
			d := diskOf(n)
			hasParts[d] = true
			if d != skipDisk {
				parts = append(parts, n)
			}
		} else {
			disks = append(disks, n)
		}
	}
	for _, d := range disks {
		if !hasParts[d] && d != skipDisk {
			parts = append(parts, d)
		}
	}
	sort.Strings(parts)
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = "/dev/" + p
	}
	return out
}

// MountOthers monta en base/N, solo para lectura, las particiones de las
// otras unidades con un sistema de archivos que Ventoy puede leer.
func MountOthers(excludeDev, base string) []Drive {
	var out []Drive
	for i, dev := range otherCandidates(excludeDev) {
		mnt := filepath.Join(base, fmt.Sprint(i))
		if err := os.MkdirAll(mnt, 0o755); err != nil {
			continue
		}
		fs := mountRO(dev, mnt)
		if fs == "" {
			os.Remove(mnt)
			continue
		}
		uuid := FSUUID(dev, fs)
		if uuid == "" {
			unix.Unmount(mnt, 0)
			os.Remove(mnt)
			continue
		}
		out = append(out, Drive{Disk: diskOf(filepath.Base(dev)), Dev: dev, FS: fs, UUID: uuid, Mount: mnt})
	}
	return out
}

// UnmountOthers desmonta lo que montó MountOthers.
func UnmountOthers(ds []Drive) {
	for _, d := range ds {
		unix.Unmount(d.Mount, 0)
	}
}

func mountRO(dev, mnt string) string {
	for _, fs := range otherFS {
		for _, o := range fs.opts {
			if unix.Mount(dev, mnt, fs.name, unix.MS_RDONLY|unix.MS_NOATIME, o) == nil {
				return fs.name
			}
		}
	}
	return ""
}

// FSUUID lee el identificador del sistema de archivos tal como lo escribe
// GRUB, para que "search --fs-uuid" encuentre la partición.
func FSUUID(dev, fs string) string {
	f, err := os.Open(dev)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, 4096)
	if n, _ := f.ReadAt(b, 0); n < 2048 {
		return ""
	}
	return uuidFrom(b, fs)
}

func uuidFrom(b []byte, fs string) string {
	le32 := func(o int) uint32 { return binary.LittleEndian.Uint32(b[o:]) }
	std := func(u []byte) string {
		return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
	}
	serial := func(s uint32) string { return fmt.Sprintf("%04x-%04x", s>>16, s&0xffff) }
	switch fs {
	case "exfat":
		return serial(le32(100))
	case "vfat":
		// FAT32 tiene 0 sectores por FAT en el campo de FAT12/16.
		if binary.LittleEndian.Uint16(b[22:]) == 0 {
			return serial(le32(0x43))
		}
		return serial(le32(0x27))
	case "ntfs3":
		return fmt.Sprintf("%016x", binary.LittleEndian.Uint64(b[0x48:]))
	case "ext4":
		return std(b[1024+0x68 : 1024+0x78])
	case "xfs":
		return std(b[32:48])
	}
	return ""
}

// DiskInfo describe un disco físico para nombrarlo en voz alta.
type DiskInfo struct {
	Name  string // sda, nvme0n1
	Key   string // identificador estable entre arranques
	Kind  string // "internal", "usb" o "card"
	Model string
	Size  int64 // bytes
}

// DiskOf devuelve el disco de un dispositivo ("/dev/sdb1" -> "sdb").
func DiskOf(dev string) string { return diskOf(filepath.Base(dev)) }

// DescribeDisk lee de /sys el modelo, el tamaño, el número de serie y el tipo
// de conexión de un disco. La clave usa el número de serie (o el WWID); si no
// hay, el modelo y el tamaño: el nombre (sda) cambia entre arranques.
func DescribeDisk(name string) DiskInfo {
	base := filepath.Join(sysBlock, name)
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(base, rel))
		if err != nil {
			return ""
		}
		return strings.Join(strings.Fields(string(b)), " ")
	}
	d := DiskInfo{Name: name, Kind: "internal"}
	d.Model = read("device/model")
	if v := read("device/vendor"); v != "" && d.Model != "" && !strings.HasPrefix(strings.ToLower(d.Model), strings.ToLower(v)) && !genericVendor(v) {
		d.Model = v + " " + d.Model
	}
	if n, err := strconv.ParseInt(read("size"), 10, 64); err == nil {
		d.Size = n * 512
	}
	if strings.HasPrefix(name, "mmcblk") {
		d.Kind = "card"
		if d.Model == "" {
			d.Model = read("device/name")
		}
	} else if l, err := filepath.EvalSymlinks(base); err == nil && strings.Contains(l, "/usb") {
		d.Kind = "usb"
	}
	switch {
	case read("device/serial") != "":
		d.Key = "serial:" + read("device/serial")
	case read("device/wwid") != "":
		d.Key = "wwid:" + read("device/wwid")
	case read("wwid") != "":
		d.Key = "wwid:" + read("wwid")
	default:
		d.Key = fmt.Sprintf("model:%s:%d", d.Model, d.Size)
	}
	return d
}

// genericVendor son fabricantes que el núcleo informa para todos los discos
// SATA ("ATA") y que no ayudan a reconocer el disco.
func genericVendor(v string) bool {
	switch strings.ToUpper(v) {
	case "ATA", "GENERIC", "USB", "MASS":
		return true
	}
	return false
}
