package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/agustinm411/bootvoice/internal/a11y"
	"github.com/agustinm411/bootvoice/internal/i18n"
)

func rulesDir(root string) string { return filepath.Join(a11y.LocalDir(root), "rules") }

func vars(cat *i18n.Catalog, lang string) a11y.Vars {
	l := cat.Get(lang)
	return a11y.Vars{Locale: l.Locale, Lang: l.Code}
}

// inspect reconoce una imagen (ruta en la memoria, ej. /iso/x.iso).
// Solo se abren archivos .iso.
func inspect(root string, rules []*a11y.Rule, image, mode string, v a11y.Vars) (*a11y.Plan, a11y.Status, error) {
	if !strings.EqualFold(filepath.Ext(image), ".iso") {
		return nil, a11y.Status{}, nil
	}
	return a11y.Inspect(rules, filepath.Join(root, filepath.FromSlash(image)), image, mode, v)
}

// prepareA11y escribe las entradas one-shot para que la imagen arranque con
// voz. Un fallo no impide el arranque: la imagen arranca como está.
func prepareA11y(root string, rules []*a11y.Rule, image, mode string, v a11y.Vars, logf func(string, ...any)) {
	p, st, err := inspect(root, rules, image, mode, v)
	switch {
	case err != nil:
		logf("a11y: %s: no se puede preparar la voz (regla %q): %v", image, st.Rule, err)
	case !p.Speech():
		logf("a11y: %s: sin modo con voz conocido en %s", image, mode)
	default:
		if err := a11y.Apply(root, p); errors.Is(err, a11y.ErrUserConfig) {
			logf("a11y: %s: ventoy.json ya tiene configuración propia; no se cambia", image)
		} else if err != nil {
			logf("a11y: %s: error al escribir: %v", image, err)
		} else {
			logf("a11y: %s arrancará con voz (regla %s, %s)", image, st.Rule, mode)
		}
	}
}

func modeFlag(fs *flag.FlagSet) *string {
	return fs.String("mode", a11y.UEFI, "modo de arranque: uefi o legacy")
}

func checkMode(m string) error {
	if m != a11y.UEFI && m != a11y.Legacy {
		return fmt.Errorf("modo inválido %q (uefi o legacy)", m)
	}
	return nil
}

// cmdA11y muestra qué regla reconoce cada imagen.
func cmdA11y(args []string) error {
	fs := flag.NewFlagSet("a11y", flag.ExitOnError)
	target := fs.String("target", "", "punto de montaje de la partición de datos de Ventoy")
	mode := modeFlag(fs)
	lang := fs.String("lang", "es", "idioma")
	fs.Parse(args)
	need(*target)
	if err := checkMode(*mode); err != nil {
		return err
	}
	cat, err := i18n.Load(filepath.Join(*target, "bootvoice", "lang"))
	if err != nil {
		return err
	}
	rules, errs := a11y.LoadRules(rulesDir(*target))
	for _, e := range errs {
		fmt.Println("regla ignorada:", e)
	}
	for _, img := range fs.Args() {
		_, st, err := inspect(*target, rules, img, *mode, vars(cat, *lang))
		switch {
		case err != nil:
			fmt.Printf("%s: regla %q, error: %v\n", img, st.Rule, err)
		case st.Rule == "":
			fmt.Printf("%s: sin regla\n", img)
		default:
			fmt.Printf("%s: regla %s, voz=%v, aviso=%q\n", img, st.Rule, st.Speech, st.Hint)
		}
	}
	return nil
}
