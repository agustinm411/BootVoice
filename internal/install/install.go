// Package install instala y desinstala Speech-Enabled Boot en la partición de datos de
// una memoria con Ventoy ya instalado.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agustinm411/speech-enabled-boot/internal/a11y"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/agustinm411/speech-enabled-boot/internal/config"
	"github.com/agustinm411/speech-enabled-boot/internal/grubenv"
	"github.com/agustinm411/speech-enabled-boot/internal/ventoyjson"
)

// Marker identifica nuestro ventoy_grub.cfg; LegacyMarker, el de la versión
// anterior (cuando el programa se llamaba Bootvoice).
const (
	Marker       = "Speech-Enabled Boot: despachador one-shot"
	LegacyMarker = "Bootvoice: despachador one-shot"
)

func oursCfg(b []byte) bool {
	return strings.Contains(string(b), Marker) || strings.Contains(string(b), LegacyMarker)
}

const (
	userCfg   = "ventoy_grub_user.cfg"
	stateFile = "install-state.json"
)

type state struct {
	Previous ventoyjson.Previous `json:"previous_default_image"`
}

// Paths de una instalación sobre la partición montada en Root.
type Paths struct{ Root string }

func (p Paths) VentoyDir() string  { return filepath.Join(p.Root, "ventoy") }
func (p Paths) VentoyJSON() string { return filepath.Join(p.VentoyDir(), "ventoy.json") }
func (p Paths) GrubCfg() string    { return filepath.Join(p.VentoyDir(), "ventoy_grub.cfg") }
func (p Paths) UserCfg() string    { return filepath.Join(p.VentoyDir(), userCfg) }
func (p Paths) Dir() string        { return filepath.Join(p.Root, "speech-enabled-boot") }
func (p Paths) ISO() string        { return filepath.Join(p.Dir(), "speech-enabled-boot.iso") }
func (p Paths) GrubEnv() string    { return filepath.Join(p.Dir(), "grubenv") }
func (p Paths) State() string      { return filepath.Join(p.Dir(), stateFile) }
func (p Paths) Config() string     { return filepath.Join(p.Root, "speech-enabled-boot.json") }
func (p Paths) Lang() string       { return filepath.Join(p.Dir(), "lang") }

// legacy son las rutas de la versión anterior (Bootvoice).
type legacy struct{ Root string }

func (l legacy) Dir() string     { return filepath.Join(l.Root, "bootvoice") }
func (l legacy) ISO() string     { return filepath.Join(l.Dir(), "bootvoice.iso") }
func (l legacy) GrubEnv() string { return filepath.Join(l.Dir(), "grubenv") }
func (l legacy) State() string   { return filepath.Join(l.Dir(), stateFile) }
func (l legacy) Lang() string    { return filepath.Join(l.Dir(), "lang") }
func (l legacy) Config() string  { return filepath.Join(l.Root, "bootvoice.json") }

// present indica si la memoria tiene la versión anterior instalada.
func (l legacy) present() bool {
	for _, f := range []string{l.ISO(), l.State(), l.GrubEnv()} {
		if _, err := os.Stat(f); err == nil {
			return true
		}
	}
	return false
}

// HasLegacy indica si la memoria montada en root tiene la versión anterior
// (Bootvoice). Install la migra.
func HasLegacy(root string) bool { return legacy{root}.present() }

// Install copia los archivos y configura Ventoy. Es idempotente.
func Install(root, isoSrc, cfgSrc string) error {
	p := Paths{root}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return fmt.Errorf("destino inválido: %s", root)
	}
	cfgData, err := os.ReadFile(cfgSrc)
	if err != nil {
		return err
	}
	if !strings.Contains(string(cfgData), Marker) {
		return fmt.Errorf("%s no es el ventoy_grub.cfg de Speech-Enabled Boot", cfgSrc)
	}
	// Antes de tocar ventoy.json, comprobar que se puede leer bien.
	if _, err := ventoyjson.Load(p.VentoyJSON()); err != nil {
		return fmt.Errorf("ventoy.json inválido, no se modifica nada: %w", err)
	}
	if err := os.MkdirAll(p.Dir(), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(p.VentoyDir(), 0o755); err != nil {
		return err
	}
	// 1. Imagen y bloque de entorno (antes de activar el gancho).
	if err := copyAtomic(isoSrc, p.ISO()); err != nil {
		return err
	}
	if err := grubenv.Update(p.GrubEnv(), func(e *grubenv.Env) { e.Set("bv_next", "") }); err != nil {
		return err
	}
	// 2. ventoy_grub.cfg: conservar el del usuario, si había uno.
	if old, err := os.ReadFile(p.GrubCfg()); err == nil && !oursCfg(old) {
		if _, err := os.Stat(p.UserCfg()); err == nil {
			return fmt.Errorf("ya existen %s y %s; revíselos a mano", p.GrubCfg(), p.UserCfg())
		}
		if err := os.Rename(p.GrubCfg(), p.UserCfg()); err != nil {
			return err
		}
	}
	if err := ventoyjson.WriteAtomic(p.GrubCfg(), cfgData); err != nil {
		return err
	}
	// Versión anterior: configuración, idiomas agregados y valores previos
	// de ventoy.json pasan a las rutas nuevas.
	old := legacy{root}
	migrating := old.present()
	if migrating {
		if err := migrateFiles(p, old); err != nil {
			return fmt.Errorf("no se pudo migrar la versión anterior: %w", err)
		}
	}
	// 3. ventoy.json (último paso: activa el gancho).
	st := loadState(p)
	if migrating {
		for k, v := range loadStateFile(old.State()).Previous {
			if _, ok := st.Previous[k]; !ok {
				st.Previous[k] = v
			}
		}
	}
	err = ventoyjson.UpdateFile(p.VentoyJSON(), func(v *ventoyjson.Value) error {
		prev, err := ventoyjson.Install(v)
		for k, val := range prev {
			if _, ok := st.Previous[k]; !ok {
				st.Previous[k] = val
			}
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := saveState(p, st); err != nil {
		return err
	}
	// 4. Configuración por defecto.
	if _, err := os.Stat(p.Config()); errors.Is(err, os.ErrNotExist) {
		if err := config.Save(p.Config(), config.Default()); err != nil {
			return err
		}
	}
	// 5. Con el gancho nuevo activo, se borra la versión anterior.
	if migrating {
		if err := os.RemoveAll(old.Dir()); err != nil {
			return err
		}
		if err := os.Remove(old.Config()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// migrateFiles copia la configuración y mueve los idiomas agregados de la
// versión anterior, sin pisar lo que ya exista en las rutas nuevas.
func migrateFiles(p Paths, old legacy) error {
	if _, err := os.Stat(p.Config()); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(old.Config()); err == nil {
			if err := copyAtomic(old.Config(), p.Config()); err != nil {
				return err
			}
		}
	}
	ents, err := os.ReadDir(old.Lang())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(p.Lang(), 0o755); err != nil {
		return err
	}
	for _, e := range ents {
		dst := filepath.Join(p.Lang(), e.Name())
		if _, err := os.Stat(dst); err == nil || e.IsDir() {
			continue
		}
		if err := copyAtomic(filepath.Join(old.Lang(), e.Name()), dst); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall quita Speech-Enabled Boot y deja Ventoy como estaba. Conserva speech-enabled-boot.json.
func Uninstall(root string) error {
	p := Paths{root}
	if !ours(p) {
		return fmt.Errorf("%s no parece una carpeta de Speech-Enabled Boot; no se borra nada", p.Dir())
	}
	st := loadState(p)
	old := legacy{root}
	for k, v := range loadStateFile(old.State()).Previous {
		if _, ok := st.Previous[k]; !ok {
			st.Previous[k] = v
		}
	}
	if _, err := os.Stat(p.VentoyJSON()); err == nil {
		if err := ventoyjson.UpdateFile(p.VentoyJSON(), func(v *ventoyjson.Value) error {
			a11y.Strip(v) // entradas de voz one-shot pendientes
			return ventoyjson.Uninstall(v, st.Previous)
		}); err != nil {
			return err
		}
	}
	if b, err := os.ReadFile(p.GrubCfg()); err == nil && oursCfg(b) {
		if _, err := os.Stat(p.UserCfg()); err == nil {
			if err := os.Rename(p.UserCfg(), p.GrubCfg()); err != nil {
				return err
			}
		} else if err := os.Remove(p.GrubCfg()); err != nil {
			return err
		}
	}
	if old.present() {
		if err := os.RemoveAll(old.Dir()); err != nil {
			return err
		}
	}
	return os.RemoveAll(p.Dir())
}

// SetNext escribe el pedido one-shot (lo usa también el selector).
func SetNext(root, target string) error {
	return grubenv.Update(Paths{root}.GrubEnv(), func(e *grubenv.Env) { e.Set("bv_next", target) })
}

// SetNextDrive pide arrancar una imagen de otra unidad: bv_next=DRIVE y los
// datos que necesita ventoy_grub.cfg (uuid del sistema de archivos, ruta,
// tipo de Ventoy y tamaño en bytes).
func SetNextDrive(root, uuid, path, typ string, size int64) error {
	return grubenv.Update(Paths{root}.GrubEnv(), func(e *grubenv.Env) {
		e.Set("bv_uuid", uuid)
		e.Set("bv_path", path)
		e.Set("bv_type", typ)
		e.Set("bv_size", strconv.FormatInt(size, 10))
		e.Set("bv_next", "DRIVE")
	})
}

func loadState(p Paths) state { return loadStateFile(p.State()) }

func loadStateFile(path string) state {
	st := state{Previous: ventoyjson.Previous{}}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if st.Previous == nil {
		st.Previous = ventoyjson.Previous{}
	}
	return st
}

func saveState(p Paths, st state) error {
	b, _ := json.MarshalIndent(st, "", "    ")
	return ventoyjson.WriteAtomic(p.State(), append(b, '\n'))
}

func copyAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	return os.Rename(tmp, dst)
}

// ours indica si la carpeta /speech-enabled-boot no existe o es de Speech-Enabled Boot (tiene la
// imagen, el estado o el bloque de entorno). Evita borrar una carpeta ajena
// si se eligió mal el destino.
func ours(p Paths) bool {
	if _, err := os.Stat(p.Dir()); errors.Is(err, os.ErrNotExist) {
		return true
	}
	for _, f := range []string{p.ISO(), p.State(), p.GrubEnv()} {
		if _, err := os.Stat(f); err == nil {
			return true
		}
	}
	return false
}
