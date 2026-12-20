// Package names convierte nombres de archivo en texto fácil de escuchar.
//
//	ubuntu-24.04.1-desktop-amd64.iso -> "Ubuntu 24.04.1 escritorio, 64 bits"
package names

import (
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
)

// Proper son nombres propios conocidos, comunes a todos los idiomas.
// Clave en minúsculas.
var Proper = map[string]string{
	"ubuntu": "Ubuntu", "kubuntu": "Kubuntu", "xubuntu": "Xubuntu", "lubuntu": "Lubuntu",
	"debian": "Debian", "fedora": "Fedora", "linuxmint": "Linux Mint", "mint": "Mint",
	"archlinux": "Arch Linux", "arch": "Arch", "manjaro": "Manjaro", "opensuse": "openSUSE",
	"suse": "SUSE", "tumbleweed": "Tumbleweed", "leap": "Leap", "centos": "CentOS",
	"rocky": "Rocky", "almalinux": "AlmaLinux", "alpine": "Alpine", "gentoo": "Gentoo",
	"kali": "Kali", "tails": "Tails", "popos": "Pop OS", "pop": "Pop", "os": "OS",
	"elementaryos": "elementary OS", "zorin": "Zorin", "mx": "MX", "endeavouros": "EndeavourOS",
	"freebsd": "FreeBSD", "openbsd": "OpenBSD", "netbsd": "NetBSD", "proxmox": "Proxmox",
	"truenas": "TrueNAS", "gparted": "GParted", "clonezilla": "Clonezilla", "memtest86": "Memtest86",
	"hirens": "Hiren's", "systemrescue": "SystemRescue", "rescuezilla": "Rescuezilla",
	"windows": "Windows", "win": "Windows", "server": "Server", "kde": "KDE", "gnome": "GNOME",
	"xfce": "Xfce", "lxqt": "LXQt", "mate": "MATE", "cinnamon": "Cinnamon", "budgie": "Budgie",
	"plasma": "Plasma", "lts": "LTS", "uefi": "UEFI", "bios": "BIOS", "usb": "USB",
	"winpe": "Windows PE", "ventoy": "Ventoy", "speech-enabled-boot": "Speech-Enabled Boot", "bootvoice": "Bootvoice", "nixos": "NixOS",
	"voidlinux": "Void Linux", "slackware": "Slackware", "rhel": "Red Hat Enterprise Linux",
	"orca": "Orca", "vinux": "Vinux", "accessible": "Accessible",
}

var (
	reX8664    = regexp.MustCompile(`(?i)x86[_-]64`)
	reSep      = regexp.MustCompile(`[-_\s+()\[\]]+`)
	reAlphaNum = regexp.MustCompile(`^([a-zA-Z]+)(\d[\d.]*)$`)
	reArchV    = regexp.MustCompile(`^(.+?)v\d$`) // x64v2, amd64v3
)

// Spoken devuelve el texto hablado para la ruta de una imagen.
func Spoken(file string, l *i18n.Lang) string {
	base := path.Base(strings.ReplaceAll(file, `\`, "/"))
	ext := ""
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		ext = strings.ToLower(base[i+1:])
		if _, known := l.Files[ext]; known {
			base = base[:i]
		} else {
			ext = ""
		}
	}
	base = reX8664.ReplaceAllString(base, "x8664") // sin "_" para no partirlo
	base = splitDots(base)
	raw := reSep.Split(base, -1)

	var words, archs []string
	seenArch := map[string]bool{}
	for _, tok := range raw {
		if tok == "" {
			continue
		}
		if strings.EqualFold(tok, "x8664") {
			tok = "x86_64"
		}
		low := strings.ToLower(tok)
		if a, ok := archOf(low, l); ok {
			if !seenArch[a] {
				seenArch[a] = true
				archs = append(archs, a)
			}
			continue
		}
		// "win11" -> "Windows 11", "ubuntu24.04" -> "Ubuntu 24.04"
		if m := reAlphaNum.FindStringSubmatch(tok); m != nil {
			if w, ok := lookup(strings.ToLower(m[1]), l); ok {
				words = append(words, w, m[2])
				continue
			}
		}
		if w, ok := lookup(low, l); ok {
			if w != "" {
				words = append(words, w)
			}
			continue
		}
		words = append(words, tok)
	}
	if len(words) > 0 {
		words[0] = capitalize(words[0])
	}
	out := strings.Join(words, " ")
	if kind := l.Files[ext]; kind != "" {
		if out != "" {
			out += ", "
		}
		out += kind
	}
	if len(archs) > 0 {
		if out != "" {
			out += ", "
		}
		out += strings.Join(archs, ", ")
	}
	if out == "" {
		return path.Base(file)
	}
	return out
}

// splitDots cambia los puntos por espacios salvo entre dígitos (versiones).
func splitDots(s string) string {
	r := []rune(s)
	for i, c := range r {
		if c != '.' {
			continue
		}
		prevDigit := i > 0 && unicode.IsDigit(r[i-1])
		nextDigit := i+1 < len(r) && unicode.IsDigit(r[i+1])
		if !(prevDigit && nextDigit) {
			r[i] = ' '
		}
	}
	return string(r)
}

func archOf(low string, l *i18n.Lang) (string, bool) {
	if a, ok := l.Arch[low]; ok {
		return a, true
	}
	if m := reArchV.FindStringSubmatch(low); m != nil {
		if a, ok := l.Arch[m[1]]; ok {
			return a, true
		}
	}
	return "", false
}

func lookup(low string, l *i18n.Lang) (string, bool) {
	if w, ok := l.Words[low]; ok {
		return w, true
	}
	if w, ok := Proper[low]; ok {
		return w, true
	}
	return "", false
}

func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || !unicode.IsLower(r) {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// FirstLetter devuelve la primera letra (en minúsculas, sin tilde) del texto, o 0.
func FirstLetter(s string) rune {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return Fold(r)
		}
	}
	return 0
}

// Fold pasa a minúsculas y quita tildes comunes (á -> a; la ñ se conserva).
func Fold(r rune) rune {
	r = unicode.ToLower(r)
	switch r {
	case 'á', 'à', 'â', 'ä', 'ã':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'ö', 'õ':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	}
	return r
}
