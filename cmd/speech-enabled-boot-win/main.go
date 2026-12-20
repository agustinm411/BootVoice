// Instalador de Speech-Enabled Boot para Windows (speech-enabled-boot.exe). GPLv3.
//
// Uso:
//
//	speech-enabled-boot.exe                     menú (doble clic)
//	speech-enabled-boot.exe install [-target E:] [-yes]
//	speech-enabled-boot.exe uninstall [-target E:] [-yes]
//	speech-enabled-boot.exe status
//	speech-enabled-boot.exe ventoy [-gpt] [-nosb] [-all]
//	speech-enabled-boot.exe version
//
// Opciones comunes: -lang es|en, -pause (esperar Enter al terminar).
// Programa de consola: mensajes cortos, uno por línea, para NVDA y el Narrador.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/agustinm411/speech-enabled-boot/internal/winsetup"
)

// version se fija al compilar (scripts/build.sh).
var version = "dev"

func main() {
	args := os.Args[1:]
	cmd := "menu"
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}
	if cmd == "version" || cmd == "--version" {
		fmt.Println("speech-enabled-boot", version)
		return
	}
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	lang := fs.String("lang", "", "idioma: es o en (por defecto, el de Windows)")
	pause := fs.Bool("pause", cmd == "menu", "esperar Enter al terminar")
	target := fs.String("target", "", "letra de la partición de datos de Ventoy, por ejemplo E:")
	yes := fs.Bool("yes", false, "no pedir confirmación (install, uninstall)")
	force := fs.Bool("force", false, "install, uninstall: no comprobar que -target sea Ventoy (pruebas)")
	gpt := fs.Bool("gpt", false, "ventoy: tabla de particiones GPT")
	nosb := fs.Bool("nosb", false, "ventoy: sin soporte de Secure Boot")
	all := fs.Bool("all", false, "ventoy: ofrecer también discos que no son USB")
	fs.Parse(args)

	l := *lang
	if l != "es" && l != "en" {
		l = winsetup.UILang()
	}
	a := &winsetup.App{
		P:       winsetup.Windows{},
		In:      bufio.NewReader(os.Stdin),
		Out:     os.Stdout,
		Lang:    l,
		Dir:     winsetup.ExeDir(),
		Version: version,
	}
	o := winsetup.VentoyOpts{GPT: *gpt, NoSB: *nosb, All: *all}
	a.Title()
	var err error
	switch cmd {
	case "menu":
		err = a.Menu(o)
	case "install":
		err = a.Install(*target, *yes, *force)
	case "uninstall":
		err = a.Uninstall(*target, *yes, *force)
	case "status":
		err = a.Status()
	case "ventoy":
		err = a.Ventoy(o)
	default:
		fmt.Fprintln(os.Stderr, "uso: speech-enabled-boot.exe [install|uninstall|status|ventoy|version] [-lang es|en] [-pause]")
		os.Exit(2)
	}
	if *pause {
		fmt.Fprintln(os.Stdout, a.T("press_enter"))
		a.In.ReadString('\n')
	}
	if err != nil {
		if !errors.Is(err, winsetup.ErrReported) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}
