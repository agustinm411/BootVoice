// Package system busca y monta la partición de datos de Ventoy y reinicia el equipo.
package system

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// Tipos de sistema de archivos que admite la partición de datos de Ventoy,
// con las opciones de montaje que se prueban en orden.
//   - vfat: utf8, para que los nombres con tildes y eñes se lean bien
//     (el núcleo usa iso8859-1 por defecto).
//   - ntfs3: si Windows dejó el volumen "sucio" (memoria quitada sin
//     expulsar, inicio rápido), solo se monta con "force".
var fsTypes = []struct {
	name string
	opts []string
}{
	{"exfat", []string{""}},
	{"vfat", []string{"utf8", ""}},
	{"ntfs3", []string{"", "force"}},
	{"ext4", []string{""}},
	{"xfs", []string{""}},
	{"btrfs", []string{""}},
}

// IsInstalledUSB indica si root es la partición de Ventoy con Speech-Enabled Boot instalado.
func IsInstalledUSB(root string) bool {
	_, err1 := os.Stat(filepath.Join(root, "speech-enabled-boot", "speech-enabled-boot.iso"))
	_, err2 := os.Stat(filepath.Join(root, "ventoy", "ventoy_grub.cfg"))
	return err1 == nil && err2 == nil
}

// candidates devuelve las particiones número 1 (Ventoy siempre usa la 1 para datos).
func candidates() []string {
	var out []string
	parts, _ := filepath.Glob("/sys/class/block/*/partition")
	for _, p := range parts {
		b, err := os.ReadFile(p)
		if err != nil || strings.TrimSpace(string(b)) != "1" {
			continue
		}
		out = append(out, "/dev/"+filepath.Base(filepath.Dir(p)))
	}
	sort.Strings(out)
	return out
}

// FindAndMount busca la memoria y la monta en mnt (lectura y escritura).
func FindAndMount(mnt string) (string, error) {
	if err := os.MkdirAll(mnt, 0o755); err != nil {
		return "", err
	}
	for _, dev := range candidates() {
		// Se prueba solo para lectura: puede ser un disco interno.
		if _, _, ok := mountAny(dev, mnt, unix.MS_RDONLY); !ok {
			continue
		}
		found := IsInstalledUSB(mnt)
		unix.Unmount(mnt, 0)
		if !found {
			continue
		}
		// Es la memoria: ahora sí, lectura y escritura (ntfs3 puede
		// necesitar "force" si Windows la dejó sucia).
		if _, _, ok := mountAny(dev, mnt, 0); !ok || !IsInstalledUSB(mnt) {
			unix.Unmount(mnt, 0)
			return "", fmt.Errorf("%s: no se pudo montar para escritura", dev)
		}
		return dev, nil
	}
	return "", fmt.Errorf("no se encontró la memoria de Ventoy con Speech-Enabled Boot")
}

func mountAny(dev, mnt string, flags uintptr) (fs, opt string, ok bool) {
	for _, f := range fsTypes {
		for _, o := range f.opts {
			if unix.Mount(dev, mnt, f.name, unix.MS_NOATIME|flags, o) == nil {
				return f.name, o, true
			}
		}
	}
	return "", "", false
}

// WaitAndMount reintenta hasta encontrar la memoria; tick se llama cada intento.
func WaitAndMount(mnt string, every time.Duration, tick func(attempt int)) string {
	for i := 0; ; i++ {
		if dev, err := FindAndMount(mnt); err == nil {
			return dev
		}
		if tick != nil {
			tick(i)
		}
		time.Sleep(every)
	}
}

// UEFI indica si el sistema arrancó en modo UEFI.
func UEFI() bool {
	_, err := os.Stat("/sys/firmware/efi")
	return err == nil
}

// Reboot sincroniza, desmonta y reinicia.
func Reboot(mnt string) error {
	unix.Sync()
	if mnt != "" {
		unix.Unmount(mnt, 0)
	}
	unix.Sync()
	return unix.Reboot(unix.LINUX_REBOOT_CMD_RESTART)
}
