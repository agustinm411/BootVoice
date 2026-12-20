// Prueba de la capa de Windows del instalador con Wine: lista los discos y
// lanza un programa con RunElevated (ShellExecuteEx "runas" y espera).
//
//	probe disks
//	probe run EXE DIR PARAMS
package main

import (
	"fmt"
	"os"

	"github.com/agustinm411/speech-enabled-boot/internal/winsetup"
)

func main() {
	p := winsetup.Windows{}
	switch os.Args[1] {
	case "disks":
		ds, err := p.Disks()
		fmt.Printf("disks=%d err=%v\n", len(ds), err)
		for _, d := range ds {
			fmt.Printf("%d %q %d usb=%v system=%v parts=%d vols=%d\n", d.Number, d.Model(), d.Size, d.USB, d.System, len(d.Parts), len(d.Volumes))
		}
	case "run":
		ticks := 0
		code, err := p.RunElevated(os.Args[2], os.Args[4], os.Args[3], func() { ticks++ })
		fmt.Printf("code=%d err=%v ticks>=3:%v\n", code, err, ticks >= 3)
	}
}
