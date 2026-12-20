package names

import (
	"testing"

	"github.com/agustinm411/speech-enabled-boot/internal/i18n"
)

func TestSpoken(t *testing.T) {
	c, err := i18n.Load("")
	if err != nil {
		t.Fatal(err)
	}
	es, en := c.Get("es"), c.Get("en")
	cases := []struct {
		in   string
		lang *i18n.Lang
		want string
	}{
		{"ubuntu-24.04.1-desktop-amd64.iso", es, "Ubuntu 24.04.1 escritorio, 64 bits"},
		{"/iso/linux/ubuntu-24.04.1-desktop-amd64.iso", en, "Ubuntu 24.04.1 desktop, 64 bit"},
		{"debian-12.7.0-amd64-netinst.iso", es, "Debian 12.7.0 instalación por red, 64 bits"},
		{"Win11_23H2_Spanish_x64v2.iso", es, "Windows 11 23H2 español, 64 bits"},
		{"Fedora-Workstation-Live-x86_64-40-1.14.iso", es, "Fedora Workstation en vivo 40 1.14, 64 bits"},
		{"archlinux-2024.09.01-x86_64.iso", es, "Arch Linux 2024.09.01, 64 bits"},
		{"linuxmint-22-cinnamon-64bit.iso", es, "Linux Mint 22 Cinnamon 64bit"},
		{"memtest86.img", es, "Memtest86, imagen de disco"},
		{"tools.vhdx", en, "Tools, virtual disk"},
		{"Alpine.Standard.3.20.iso", es, "Alpine Standard 3.20"},
		{"i386-amd64.iso", es, "32 bits, 64 bits"},
		{"---.iso", es, "---.iso"},
		{"sin_extension_conocida.xyz", es, "Sin extension conocida xyz"},
	}
	for _, tc := range cases {
		if got := Spoken(tc.in, tc.lang); got != tc.want {
			t.Errorf("%s (%s): %q, se esperaba %q", tc.in, tc.lang.Code, got, tc.want)
		}
	}
}

func TestFirstLetter(t *testing.T) {
	for in, want := range map[string]rune{"Ubuntu": 'u', "Ésta": 'e', "Ñandú": 'ñ', "  9x": '9', "": 0} {
		if got := FirstLetter(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
