package system

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Variables UEFI del gestor de arranque (GUID EFI_GLOBAL_VARIABLE).
const efiGlobal = "8be4df61-93ca-11d2-aa0d-00e098032b8c"

// efivarsDir es donde el núcleo muestra las variables UEFI (efivarfs).
var efivarsDir = "/sys/firmware/efi/efivars"

// BootNextCurrent pide al firmware que el próximo arranque sea, una sola vez,
// por la misma entrada que este (BootNext = BootCurrent). Sin esto, si la
// memoria se eligió con el menú de arranque del equipo (F8, F12...), el
// reinicio vuelve al orden normal y arranca el disco interno.
//
// Devuelve el número de entrada usado. Sin UEFI no hace nada (0, nil).
func BootNextCurrent() (uint16, error) {
	if !UEFI() {
		return 0, nil
	}
	if _, err := os.Stat(filepath.Join(efivarsDir, "BootCurrent-"+efiGlobal)); err != nil {
		// efivarfs puede no estar montado todavía.
		_ = unix.Mount("efivarfs", efivarsDir, "efivarfs", 0, "")
	}
	return setBootNextCurrent()
}

func setBootNextCurrent() (uint16, error) {
	cur, err := readVar16("BootCurrent")
	if err != nil {
		return 0, fmt.Errorf("BootCurrent: %w", err)
	}
	if _, err := os.Stat(filepath.Join(efivarsDir, fmt.Sprintf("Boot%04X-%s", cur, efiGlobal))); err != nil {
		return cur, fmt.Errorf("no existe la entrada Boot%04X", cur)
	}
	if next, err := readVar16("BootNext"); err == nil && next == cur {
		return cur, nil
	}
	p := filepath.Join(efivarsDir, "BootNext-"+efiGlobal)
	mutable(p)
	// Atributos NON_VOLATILE | BOOTSERVICE_ACCESS | RUNTIME_ACCESS y el
	// número de entrada, en una sola escritura (efivarfs lo exige).
	buf := []byte{0x07, 0, 0, 0, 0, 0}
	binary.LittleEndian.PutUint16(buf[4:], cur)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return cur, err
	}
	if _, err = f.Write(buf); err != nil {
		f.Close()
		return cur, err
	}
	return cur, f.Close()
}

// readVar16 lee una variable UEFI de 2 bytes (sin los 4 de atributos).
func readVar16(name string) (uint16, error) {
	b, err := os.ReadFile(filepath.Join(efivarsDir, name+"-"+efiGlobal))
	if err != nil {
		return 0, err
	}
	if len(b) != 6 {
		return 0, fmt.Errorf("%s: tamaño %d", name, len(b))
	}
	return binary.LittleEndian.Uint16(b[4:]), nil
}

// fsImmutable es FS_IMMUTABLE_FL (linux/fs.h).
const fsImmutable = 0x10

// mutable quita la marca de inmutable que efivarfs pone a las variables
// existentes. Si el archivo no existe o no es efivarfs, no hace nada.
func mutable(p string) {
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	fl, err := unix.IoctlGetUint32(int(f.Fd()), unix.FS_IOC_GETFLAGS)
	if err != nil || fl&fsImmutable == 0 {
		return
	}
	_ = unix.IoctlSetPointerInt(int(f.Fd()), unix.FS_IOC_SETFLAGS, int(fl&^fsImmutable))
}
