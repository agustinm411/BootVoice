//go:build windows

package winsetup

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Códigos de DeviceIoControl. Todos son FILE_ANY_ACCESS: funcionan con un
// manejador abierto sin permisos de lectura, o sea sin administrador.
const (
	ioctlVolumeGetVolumeDiskExtents = 0x00560000
	ioctlStorageQueryProperty       = 0x002D1400
	ioctlDiskGetDriveGeometryEx     = 0x000700A0
	ioctlDiskGetDriveLayoutEx       = 0x00070050
	ioctlStorageGetDeviceNumber     = 0x002D1080

	maxDisks = 64
)

// Windows es el Platform real.
type Windows struct{}

func (Windows) Sleep(d time.Duration) { time.Sleep(d) }

// UILang es "es" si Windows está en español y "en" en otro caso.
func UILang() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err == nil && len(langs) > 0 && strings.HasPrefix(strings.ToLower(langs[0]), "es") {
		return "es"
	}
	if err != nil || len(langs) == 0 {
		return "es"
	}
	return "en"
}

func openQuery(path string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, 0, 0)
}

func ioctl(h windows.Handle, code uint32, in []byte, size int) ([]byte, error) {
	for {
		out := make([]byte, size)
		var n uint32
		var inp *byte
		if len(in) > 0 {
			inp = &in[0]
		}
		err := windows.DeviceIoControl(h, code, inp, uint32(len(in)), &out[0], uint32(len(out)), &n, nil)
		if (errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || errors.Is(err, windows.ERROR_MORE_DATA)) && size < 1<<20 {
			size *= 4
			continue
		}
		if err != nil {
			return nil, err
		}
		return out[:n], nil
	}
}

func listVolumes() (map[int][]Volume, error) {
	buf := make([]uint16, windows.MAX_PATH+1)
	h, err := windows.FindFirstVolume(&buf[0], uint32(len(buf)))
	if err != nil {
		return nil, err
	}
	defer windows.FindVolumeClose(h)
	res := map[int][]Volume{}
	for {
		name := windows.UTF16ToString(buf)
		if v, ext, ok := volumeInfo(name); ok {
			res[ext.disk] = append(res[ext.disk], v)
		}
		if err := windows.FindNextVolume(h, &buf[0], uint32(len(buf))); err != nil {
			break
		}
	}
	return res, nil
}

func volumeInfo(name string) (Volume, volExtent, bool) {
	v := Volume{Path: name}
	h, err := openQuery(strings.TrimSuffix(name, `\`))
	if err != nil {
		return v, volExtent{}, false
	}
	out, err := ioctl(h, ioctlVolumeGetVolumeDiskExtents, nil, 256)
	windows.CloseHandle(h)
	if err != nil {
		return v, volExtent{}, false
	}
	ext, ok := parseExtents(out)
	if !ok {
		return v, volExtent{}, false
	}
	v.Offset, v.Length = ext.offset, ext.length

	np, _ := windows.UTF16PtrFromString(name)
	paths := make([]uint16, 1024)
	var n uint32
	if windows.GetVolumePathNamesForVolumeName(np, &paths[0], uint32(len(paths)), &n) == nil {
		for _, p := range strings.Split(string(utf16ToRunes(paths[:n])), "\x00") {
			if len(p) == 3 && p[1] == ':' {
				v.Letters = append(v.Letters, strings.ToUpper(p))
			}
		}
		sort.Strings(v.Letters)
	}
	label := make([]uint16, windows.MAX_PATH+1)
	fs := make([]uint16, windows.MAX_PATH+1)
	if windows.GetVolumeInformation(np, &label[0], uint32(len(label)), nil, nil, nil, &fs[0], uint32(len(fs))) == nil {
		v.Label = windows.UTF16ToString(label)
		v.FS = windows.UTF16ToString(fs)
	}
	return v, ext, true
}

func utf16ToRunes(s []uint16) []rune {
	r := make([]rune, 0, len(s))
	for _, c := range s {
		r = append(r, rune(c))
	}
	return r
}

func diskInfo(n int) (Disk, bool) {
	d := Disk{Number: n}
	h, err := openQuery(`\\.\PhysicalDrive` + itoa(n))
	if err != nil {
		return d, false
	}
	defer windows.CloseHandle(h)
	q := make([]byte, 12) // STORAGE_PROPERTY_QUERY: StorageDeviceProperty, PropertyStandardQuery
	if out, err := ioctl(h, ioctlStorageQueryProperty, q, 1024); err == nil {
		parseDeviceDescriptor(out, &d)
	}
	if out, err := ioctl(h, ioctlDiskGetDriveGeometryEx, nil, 256); err == nil && len(out) >= 32 {
		d.Size = int64(le.Uint64(out[24:]))
	}
	if out, err := ioctl(h, ioctlDiskGetDriveLayoutEx, nil, 4096); err == nil {
		d.Parts = parseLayout(out)
	}
	return d, true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// Disks lista los discos físicos, sus particiones y volúmenes.
func (Windows) Disks() ([]Disk, error) {
	vols, err := listVolumes()
	if err != nil {
		return nil, err
	}
	sysLetter, sysDisk := "", -1
	if wd, err := windows.GetSystemWindowsDirectory(); err == nil && len(wd) >= 2 {
		sysLetter = strings.ToUpper(wd[:2]) + `\`
		// Número de disco de C: directamente (STORAGE_DEVICE_NUMBER:
		// DeviceType, DeviceNumber, PartitionNumber).
		if h, err := openQuery(`\\.\` + strings.ToUpper(wd[:2])); err == nil {
			if out, err := ioctl(h, ioctlStorageGetDeviceNumber, nil, 64); err == nil && len(out) >= 8 {
				sysDisk = int(le.Uint32(out[4:]))
			}
			windows.CloseHandle(h)
		}
	}
	var ds []Disk
	for n := 0; n < maxDisks; n++ {
		d, ok := diskInfo(n)
		if !ok {
			continue
		}
		d.Volumes = vols[n]
		sort.Slice(d.Volumes, func(i, j int) bool { return d.Volumes[i].Offset < d.Volumes[j].Offset })
		d.System = n == sysDisk
		for _, v := range d.Volumes {
			for _, l := range v.Letters {
				if l == sysLetter {
					d.System = true
				}
			}
		}
		if _, efi, ok := d.Ventoy(); ok && efi != nil {
			d.VentoyVersion = ReadVentoyVersion(efi.Path)
		}
		ds = append(ds, d)
	}
	markSystem(ds)
	return ds, nil
}

// shellExecuteInfo es SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	cbSize         uint32
	fMask          uint32
	hwnd           uintptr
	lpVerb         *uint16
	lpFile         *uint16
	lpParameters   *uint16
	lpDirectory    *uint16
	nShow          int32
	hInstApp       uintptr
	lpIDList       uintptr
	lpClass        *uint16
	hkeyClass      uintptr
	dwHotKey       uint32
	hIconOrMonitor uintptr
	hProcess       windows.Handle
}

const (
	seeMaskNoCloseProcess = 0x00000040
	seeMaskNoAsync        = 0x00000100
	seeMaskFlagNoUI       = 0x00000400
	swHide                = 0
)

var procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// RunElevated lanza exe con el verbo "runas" (aviso UAC) y espera.
func (Windows) RunElevated(exe, params, dir string, tick func()) (uint32, error) {
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0, err
	}
	par, _ := windows.UTF16PtrFromString(params)
	wd, _ := windows.UTF16PtrFromString(dir)
	sei := shellExecuteInfo{
		fMask:        seeMaskNoCloseProcess | seeMaskNoAsync | seeMaskFlagNoUI,
		lpVerb:       verb,
		lpFile:       file,
		lpParameters: par,
		lpDirectory:  wd,
		nShow:        swHide,
	}
	sei.cbSize = uint32(unsafe.Sizeof(sei))
	r, _, e := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&sei)))
	if r == 0 {
		if errors.Is(e, windows.ERROR_CANCELLED) {
			return 0, ErrDenied
		}
		return 0, e
	}
	if sei.hProcess == 0 {
		return 0, errors.New("Ventoy2Disk no devolvió un proceso")
	}
	defer windows.CloseHandle(sei.hProcess)
	deadline := time.Now().Add(30 * time.Minute)
	for {
		ev, err := windows.WaitForSingleObject(sei.hProcess, 500)
		if err != nil {
			return 0, err
		}
		if ev == uint32(windows.WAIT_TIMEOUT) {
			if tick != nil {
				tick()
			}
			if time.Now().After(deadline) {
				return 0, errors.New("Ventoy2Disk tardó más de 30 minutos")
			}
			continue
		}
		break
	}
	if tick != nil {
		tick()
	}
	var code uint32
	if err := windows.GetExitCodeProcess(sei.hProcess, &code); err != nil {
		return 0, err
	}
	return code, nil
}

// ExeDir es la carpeta del programa.
func ExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
