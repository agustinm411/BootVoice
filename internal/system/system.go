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

// Tipos de sistema de archivos que admite la partición de datos de Ventoy.
var fsTypes = []string{"exfat", "vfat", "ntfs3", "ext4", "xfs", "btrfs"}

// IsBootvoiceUSB indica si root es la partición de Ventoy con Bootvoice instalado.
func IsBootvoiceUSB(root string) bool {
	_, err1 := os.Stat(filepath.Join(root, "bootvoice", "bootvoice.iso"))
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
		for _, fs := range fsTypes {
			if err := unix.Mount(dev, mnt, fs, unix.MS_NOATIME, ""); err != nil {
				continue
			}
			if IsBootvoiceUSB(mnt) {
				return dev, nil
			}
			unix.Unmount(mnt, 0)
			break
		}
	}
	return "", fmt.Errorf("no se encontró la memoria de Ventoy con Bootvoice")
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
