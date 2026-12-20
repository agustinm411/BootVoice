package install

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// Sistemas de archivos de la partición de datos en los que se probó el
// arranque único (GRUB debe poder reescribir /speech-enabled-boot/grubenv).
var testedFS = map[int64]string{
	0x2011BAB0: "exFAT",
	0x4d44:     "FAT32",
	0x7366746e: "NTFS",
	0xEF53:     "ext4",
}

const fuseMagic = 0x65735546 // exfat-fuse, ntfs-3g...: no se sabe cuál

// CheckFS devuelve un aviso si la partición usa un sistema de archivos en el
// que el arranque único no se probó, o "" si está bien. No impide instalar:
// si GRUB no puede borrar el pedido, el despachador no arranca la imagen y
// vuelve a Speech-Enabled Boot, que lo avisa.
func CheckFS(root string) string {
	var st unix.Statfs_t
	if err := unix.Statfs(root, &st); err != nil {
		return ""
	}
	t := int64(st.Type)
	if _, ok := testedFS[t]; ok || t == fuseMagic {
		return ""
	}
	return fmt.Sprintf("aviso: la partición usa un sistema de archivos no probado (0x%x). "+
		"Speech-Enabled Boot funciona con exFAT, FAT32, NTFS y ext4. Si al elegir una imagen "+
		"vuelve a arrancar Speech-Enabled Boot en lugar de la imagen, usa exFAT.", t)
}
