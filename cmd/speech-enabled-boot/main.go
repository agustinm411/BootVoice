// Speech-Enabled Boot: selector hablado de imágenes para Ventoy. GPLv3.
//
// Uso:
//
//	speech-enabled-boot run [-root DIR] [-no-reboot]   selector (dentro de speech-enabled-boot.iso)
//	speech-enabled-boot install -target DIR -iso F -cfg F
//	speech-enabled-boot uninstall -target DIR
//	speech-enabled-boot set-next -target DIR RUTA      pedido one-shot manual
//	speech-enabled-boot boot-next                      el próximo arranque vuelve a esta memoria (UEFI)
//	speech-enabled-boot name ARCHIVO...                muestra cómo se leerá cada nombre
//	speech-enabled-boot version                        versión
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/agustinm411/speech-enabled-boot/internal/a11y"
	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
	"github.com/agustinm411/speech-enabled-boot/internal/install"
	"github.com/agustinm411/speech-enabled-boot/internal/names"
)

// version se fija al compilar (scripts/build.sh, archivo VERSION).
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "version", "--version", "-version", "-v":
		fmt.Println("speech-enabled-boot", version)
		return
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "install":
		fs := flag.NewFlagSet("install", flag.ExitOnError)
		target := fs.String("target", "", "punto de montaje de la partición de datos de Ventoy")
		iso := fs.String("iso", "speech-enabled-boot.iso", "imagen de Speech-Enabled Boot")
		cfg := fs.String("cfg", "ventoy_grub.cfg", "ventoy_grub.cfg de Speech-Enabled Boot")
		fs.Parse(os.Args[2:])
		need(*target)
		if w := install.CheckFS(*target); w != "" {
			fmt.Fprintln(os.Stderr, w)
		}
		err = install.Install(*target, *iso, *cfg)
	case "uninstall":
		fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
		target := fs.String("target", "", "punto de montaje de la partición de datos de Ventoy")
		fs.Parse(os.Args[2:])
		need(*target)
		err = install.Uninstall(*target)
	case "set-next":
		fs := flag.NewFlagSet("set-next", flag.ExitOnError)
		target := fs.String("target", "", "punto de montaje de la partición de datos de Ventoy")
		fs.Parse(os.Args[2:])
		need(*target)
		if fs.NArg() != 1 {
			usage()
		}
		a11y.Cleanup(*target)
		err = install.SetNext(*target, fs.Arg(0))
	case "boot-next":
		bootNext(func(f string, a ...any) { fmt.Printf(f+"\n", a...) })
	case "name":
		fs := flag.NewFlagSet("name", flag.ExitOnError)
		lang := fs.String("lang", "es", "idioma")
		fs.Parse(os.Args[2:])
		cat, e := i18n.Load("")
		if e != nil {
			err = e
			break
		}
		for _, a := range fs.Args() {
			fmt.Println(names.Spoken(a, cat.Get(*lang)))
		}
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "speech-enabled-boot:", err)
		os.Exit(1)
	}
}

func need(s string) {
	if s == "" {
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `uso:
  speech-enabled-boot run [-root DIR] [-no-reboot]
  speech-enabled-boot install -target DIR -iso speech-enabled-boot.iso -cfg ventoy_grub.cfg
  speech-enabled-boot uninstall -target DIR
  speech-enabled-boot set-next -target DIR /ruta/imagen.iso
  speech-enabled-boot boot-next
  speech-enabled-boot name [-lang es] ARCHIVO...
  speech-enabled-boot version`)
	os.Exit(2)
}
