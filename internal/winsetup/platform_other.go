//go:build !windows

package winsetup

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Windows solo funciona en Windows; aquí existe para compilar y probar.
type Windows struct{}

var errOnlyWindows = errors.New("solo funciona en Windows")

func (Windows) Disks() ([]Disk, error) { return nil, errOnlyWindows }
func (Windows) RunElevated(string, string, string, func()) (uint32, error) {
	return 0, errOnlyWindows
}
func (Windows) Sleep(d time.Duration) { time.Sleep(d) }

// UILang fuera de Windows: español.
func UILang() string { return "es" }

// ExeDir es la carpeta del programa.
func ExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
