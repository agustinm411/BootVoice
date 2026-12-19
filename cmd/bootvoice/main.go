// Bootvoice: selector hablado de imágenes para Ventoy. GPLv3.
//
// Uso:
//
//	bootvoice run [-root DIR] [-no-reboot]   selector (dentro de bootvoice.iso)
//	bootvoice install -target DIR -iso F -cfg F
//	bootvoice uninstall -target DIR
//	bootvoice set-next -target DIR [-a11y -mode M -lang L] RUTA
//	                                         pedido one-shot manual
//	bootvoice boot-next                      el próximo arranque vuelve a esta memoria (UEFI)
//	bootvoice a11y -target DIR [-mode M] RUTA...   regla de voz de cada imagen
//	bootvoice name ARCHIVO...                muestra cómo se leerá cada nombre
//	bootvoice version                        versión
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/agustinm411/bootvoice/internal/a11y"
	"github.com/agustinm411/bootvoice/internal/i18n"
	"github.com/agustinm411/bootvoice/internal/install"
	"github.com/agustinm411/bootvoice/internal/names"
)

// version se fija al compilar (scripts/build.sh, archivo VERSION).
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "version", "--version", "-version", "-v":
		fmt.Println("bootvoice", version)
		return
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "install":
		fs := flag.NewFlagSet("install", flag.ExitOnError)
		target := fs.String("target", "", "punto de montaje de la partición de datos de Ventoy")
		iso := fs.String("iso", "bootvoice.iso", "imagen de Bootvoice")
		cfg := fs.String("cfg", "ventoy_grub.cfg", "ventoy_grub.cfg de Bootvoice")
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
		withA11y := fs.Bool("a11y", false, "preparar también el arranque con voz")
		mode := modeFlag(fs)
		lang := fs.String("lang", "es", "idioma (para el locale de la ISO destino)")
		fs.Parse(os.Args[2:])
		need(*target)
		if fs.NArg() != 1 {
			usage()
		}
		if err = checkMode(*mode); err != nil {
			break
		}
		a11y.Cleanup(*target)
		if *withA11y {
			cat, e := i18n.Load("")
			if e != nil {
				err = e
				break
			}
			rules, _ := a11y.LoadRules(rulesDir(*target))
			prepareA11y(*target, rules, fs.Arg(0), *mode, vars(cat, *lang), func(f string, a ...any) {
				fmt.Printf(f+"\n", a...)
			})
		}
		err = install.SetNext(*target, fs.Arg(0))
	case "boot-next":
		bootNext(func(f string, a ...any) { fmt.Printf(f+"\n", a...) })
	case "a11y":
		err = cmdA11y(os.Args[2:])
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
		fmt.Fprintln(os.Stderr, "bootvoice:", err)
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
  bootvoice run [-root DIR] [-no-reboot]
  bootvoice install -target DIR -iso bootvoice.iso -cfg ventoy_grub.cfg
  bootvoice uninstall -target DIR
  bootvoice set-next -target DIR [-a11y] [-mode uefi|legacy] [-lang es] /ruta/imagen.iso
  bootvoice boot-next
  bootvoice a11y -target DIR [-mode uefi|legacy] /ruta/imagen.iso...
  bootvoice name [-lang es] ARCHIVO...
  bootvoice version`)
	os.Exit(2)
}
