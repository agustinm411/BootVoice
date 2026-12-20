package system

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestUUIDFrom(t *testing.T) {
	b := make([]byte, 4096)
	binary.LittleEndian.PutUint32(b[100:], 0xD163042C)
	if u := uuidFrom(b, "exfat"); u != "d163-042c" {
		t.Error("exfat", u)
	}
	binary.LittleEndian.PutUint32(b[0x43:], 0x1234ABCD) // FAT32: sectores por FAT (22) = 0
	if u := uuidFrom(b, "vfat"); u != "1234-abcd" {
		t.Error("fat32", u)
	}
	binary.LittleEndian.PutUint64(b[0x48:], 0x01D2A3B4C5D6E7F8)
	if u := uuidFrom(b, "ntfs3"); u != "01d2a3b4c5d6e7f8" {
		t.Error("ntfs", u)
	}
	copy(b[1024+0x68:], []byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef})
	if u := uuidFrom(b, "ext4"); u != "12345678-9abc-def0-0123-456789abcdef" {
		t.Error("ext4", u)
	}
}

func TestOtherCandidates(t *testing.T) {
	r := t.TempDir()
	sysBlock = filepath.Join(r, "class")
	defer func() { sysBlock = "/sys/class/block" }()
	dev := filepath.Join(r, "devices")
	mk := func(disk, part string) {
		d := filepath.Join(dev, disk)
		if part != "" {
			d = filepath.Join(d, part)
			os.MkdirAll(d, 0o755)
			os.WriteFile(filepath.Join(d, "partition"), []byte("1"), 0o644)
		} else {
			os.MkdirAll(d, 0o755)
		}
		name := disk
		if part != "" {
			name = part
		}
		os.MkdirAll(sysBlock, 0o755)
		os.Symlink(d, filepath.Join(sysBlock, name))
	}
	mk("sda", "")
	mk("sda", "sda1")
	mk("sda", "sda2")
	mk("sdb", "")
	mk("sdb", "sdb1")
	mk("sdb", "sdb2")
	mk("sdc", "") // sin particiones
	mk("loop0", "")
	mk("nvme0n1", "")
	mk("nvme0n1", "nvme0n1p3")
	got := otherCandidates("/dev/sdb1")
	want := []string{"/dev/nvme0n1p3", "/dev/sda1", "/dev/sda2", "/dev/sdc"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
}

func TestDescribeDisk(t *testing.T) {
	r := t.TempDir()
	sysBlock = filepath.Join(r, "class")
	defer func() { sysBlock = "/sys/class/block" }()
	os.MkdirAll(sysBlock, 0o755)
	mk := func(path, name string, files map[string]string) {
		d := filepath.Join(r, "devices", path)
		os.MkdirAll(filepath.Join(d, "device"), 0o755)
		for f, v := range files {
			os.WriteFile(filepath.Join(d, f), []byte(v), 0o644)
		}
		os.Symlink(d, filepath.Join(sysBlock, name))
	}
	mk("pci0000:00/ata1/host0/block/sda", "sda", map[string]string{
		"size": "1000215216\n", "device/model": "Samsung SSD 870 EVO 500GB\n", "device/vendor": "ATA     \n",
		"device/wwid": "t10.ATA     Samsung SSD 870  S62ANJ0R\n"})
	mk("pci0000:00/usb2/2-1/host6/block/sdb", "sdb", map[string]string{
		"size": "62521344\n", "device/model": "Ultra\n", "device/vendor": "SanDisk \n"})
	mk("pci0000:00/nvme/nvme0/nvme0n1", "nvme0n1", map[string]string{
		"size": "1953525168\n", "device/model": "WD Blue SN570 1TB\n", "device/serial": "  22123F800123  \n"})
	mk("pci0000:00/mmc0/mmc0:0001/block/mmcblk0", "mmcblk0", map[string]string{
		"size": "31116288\n", "device/name": "SD32G\n"})

	for _, c := range []struct {
		name string
		want DiskInfo
	}{
		{"sda", DiskInfo{Name: "sda", Key: "wwid:t10.ATA Samsung SSD 870 S62ANJ0R", Kind: "internal", Model: "Samsung SSD 870 EVO 500GB", Size: 512110190592}},
		{"sdb", DiskInfo{Name: "sdb", Key: "model:SanDisk Ultra:32010928128", Kind: "usb", Model: "SanDisk Ultra", Size: 32010928128}},
		{"nvme0n1", DiskInfo{Name: "nvme0n1", Key: "serial:22123F800123", Kind: "internal", Model: "WD Blue SN570 1TB", Size: 1000204886016}},
		{"mmcblk0", DiskInfo{Name: "mmcblk0", Key: "model:SD32G:15931539456", Kind: "card", Model: "SD32G", Size: 15931539456}},
	} {
		if got := DescribeDisk(c.name); got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}
