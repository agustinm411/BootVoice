# Speech-Enabled Boot

Spoken image selector for Ventoy USB drives.

[Versión en español](README.md)

## What it is

Ventoy boots many images (ISO, IMG, VHD, WIM, EFI) from one USB drive. Its
menu is visual only: a blind person cannot tell which image they are
choosing.

Speech-Enabled Boot adds a selector that speaks. When booting from the drive:

1. You hear a beep and then a voice.
2. If the computer has more than one disk, it asks where to look for images:
   the Ventoy drive, each disk, or all of them.
3. The arrow keys go through the list and read each name.
4. Enter chooses. The computer restarts and boots that image once.
5. On the next boot, Speech-Enabled Boot comes back.

Default language: Spanish (Chile). It also includes English, Brazilian
Portuguese and French, and you can add more.

## User manual

The manual explains installation and use step by step. It is built into the
program: press **H** or **F1** and it is read aloud, section by section.

It is also available as text, in the ZIP's `docs` folder and here:

- [English](internal/manual/manual.en.md)
- [Español](internal/manual/manual.es.md)
- [Português](internal/manual/manual.pt.md)
- [Français](internal/manual/manual.fr.md)

This README summarizes the same and adds how to build and test.

## Status

Version 0.0.1. Tested in virtual machines (QEMU, with BIOS, UEFI and Secure
Boot), the Windows installer under Wine, and on a real desktop computer in
UEFI. Not yet tested:

- On laptops, especially sound on recent Intel (SOF), and enrolling the
  Secure Boot key.
- The Windows installer on real Windows, with NVDA or Narrator.
- The disk question with real disks from different makers.

If you try it, reports are very welcome:
[docs/prueba-hardware.en.md](docs/prueba-hardware.en.md) explains how.

## Requirements

- A USB drive with Ventoy (tested with Ventoy 1.1.19). From Windows, the
  installer can install Ventoy on the drive.
- An x86_64 (64-bit) computer, UEFI or legacy BIOS.
- To hear the voice: a supported sound card (Intel HDA, USB, AC97, Intel SOF
  and others), or HDMI. Without sound, it uses PC speaker beeps.

## Installation, in short

Details are in the manual, section "Install".

### From Windows

1. Download `speech-enabled-boot-0.0.1-windows-x86_64.zip` from the
   Releases page and unzip it ("Extract all").
2. Open `speech-enabled-boot.exe`. It is a console program for NVDA or
   Narrator: you answer with a number and Enter.
   1. Install on a drive that already has Ventoy.
   2. Prepare a drive with Ventoy (erases it) and install.
   3. Remove Speech-Enabled Boot.
   4. Show the drives' status.

Installing and removing need no administrator rights. The Windows disk is
never offered. Guide: [docs/prueba-windows.en.md](docs/prueba-windows.en.md).

Command line:
`speech-enabled-boot.exe install|uninstall|status|ventoy`, with `-target E:`,
`-yes`, `-lang es|en`; for `ventoy`: `-gpt`, `-nosb`, `-all`.

### From Linux

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
```

```bash
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

```bash
cd speech-enabled-boot-0.0.1
```

```bash
sudo ./install.sh /dev/sdX
```

Replace `/dev/sdX` with the drive's disk (see `lsblk`). The installer checks
for Ventoy, does not delete your images, copies `speech-enabled-boot.iso` to
`/speech-enabled-boot` and adds to `/ventoy/ventoy.json` the line that makes
it boot, with a backup.

To remove it:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

### If you had Bootvoice

Speech-Enabled Boot was called Bootvoice. Install over it with either
installer: your configuration, added languages and the original Ventoy
configuration are kept, and the `bootvoice` folder is deleted.

## Use, in short

- Up and down arrows: move and hear each option.
- Home and End: first and last.
- Enter: choose. It asks for confirmation.
- Backspace: back to the disk question.
- A letter: jump to the next image starting with it (for H, L and R, hold
  Shift).
- R: repeat. H or F1: manual. L: language. Plus and minus: speed.
  Page Up and Page Down: volume. Escape: Ventoy's normal menu.

In the manual: down and up arrows, paragraph; right and left, section;
Escape, close.

The last entry, "Start from the internal disk", boots the installed system
without removing the drive.

Images on other disks (NTFS, exFAT, FAT, ext4, XFS) are read only in UEFI
mode, and nothing is written to them.

## Configuration

`speech-enabled-boot.json`, at the root of the drive. Changes made with the
keyboard are saved there.

```json
{
    "language": "en",
    "voice": "",
    "rate": 160,
    "volume": 80,
    "idle_repeat_seconds": 30,
    "local_disk_entry": true,
    "remember_last": true,
    "other_drives": true,
    "hdmi_audio": true,
    "aliases": {
        "/iso/Win11_24H2_English_x64.iso": "Windows 11 for reinstalling"
    }
}
```

- `language`: `es`, `en`, `pt` or `fr`.
- `voice`: espeak-ng voice. Empty: the language's own.
- `rate`: 80 to 400 words per minute. `volume`: 10 to 100.
- `idle_repeat_seconds`: seconds without keys before repeating. 0 turns it off.
- `local_disk_entry`: show "Start from the internal disk".
- `remember_last`: start at the last chosen image (`last_image`).
- `other_drives`: search other disks (UEFI only).
- `hdmi_audio`: also speak through HDMI or DisplayPort.
- `aliases`: name to read for each image. Ventoy's `menu_alias` entries in
  `ventoy.json` are used too.
- `last_disk`: written by the program; the last chosen disk.

To hear how a name will be read:

```bash
out/speech-enabled-boot name -lang en my-image.iso
```

## Translations

Texts are in `internal/i18n/lang/`, one JSON per language: `messages`,
`words` (words in file names), `arch` and `files`. To fix a language without
rebuilding, copy the file to `/speech-enabled-boot/lang/` on the drive.

The manual is in `internal/manual/manual.CODE.md`. Each `##` is a section,
and each paragraph or list item is read separately. A language without a
manual uses the English one.

## How it works

- `ventoy.json` contains `"VTOY_DEFAULT_IMAGE": "F6>speech-enabled-boot"`, so
  Ventoy runs `/ventoy/ventoy_grub.cfg` on every boot.
- That file reads `bv_next` from `/speech-enabled-boot/grubenv`. If an image
  was requested, it clears the request, checks it was cleared, and boots it.
  Otherwise it boots `speech-enabled-boot.iso`. If anything fails, Ventoy's
  menu is shown.
- `speech-enabled-boot.iso` is a minimal Linux (Ubuntu 24.04 signed kernel,
  busybox, ALSA and espeak-ng). The selector is written in Go. In UEFI it
  boots through signed shim and GRUB, so it works with Secure Boot.

Decisions (Spanish): [docs/decisiones.md](docs/decisiones.md). Earlier
reports, with the old name: [docs/historial/](docs/historial/).

## Building

On Ubuntu 24.04:

```bash
sudo apt install gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools dosfstools binutils faketime
```

Go 1.24 or newer, with `go` in `PATH`.

```bash
scripts/build.sh
```

Output in `out/`: `speech-enabled-boot.iso`, `ventoy_grub.cfg`,
`speech-enabled-boot` (Linux), `speech-enabled-boot.exe` (Windows) and
`SHA256SUMS`.

The build is reproducible: with the same commit and the tool versions in
`BUILDINFO`, `SHA256SUMS` comes out the same. Ubuntu packages come from
snapshot.ubuntu.com at a fixed date, checked with SHA-256
(`build/packages.lock`).

### Releasing

1. Change `VERSION` and add the section in `CHANGELOG.md` and `CHANGELOG.en.md`.
2. Push the tag, for example `v0.0.1`, or run the "Publicación" action by
   hand. It runs the whole CI, builds the ZIP and creates the release.

## Tests

- Unit: `go test ./...`
- One-shot boot with real Ventoy in QEMU: `sudo tests/fase0/oneshot_qemu.sh`
- End to end in QEMU (BIOS, UEFI, no sound, other disk, internal disk):
  `sudo tests/e2e/e2e_qemu.sh all out`
- Other file system: `sudo FS=ntfs tests/e2e/e2e_qemu.sh "bios uefi" out`
- Secure Boot: `sudo tests/e2e/secureboot_qemu.sh out`
- Windows installer under Wine: `tests/wine/wine_test.sh out`

## Known limitations

- x86_64 only.
- Intel SOF: included, but untested on real computers. AMD laptops with an
  audio DSP will probably have no voice.
- Secure Boot: the first time on each computer, Ventoy's key must be
  enrolled on a screen without speech. Exact keys:
  [docs/secure-boot.en.md](docs/secure-boot.en.md).
- In legacy BIOS, the drive must be first in the boot order, and other disks
  are not searched.
- Installers that restart several times return to Speech-Enabled Boot. To
  continue, choose "Start from the internal disk".

## License

GPLv3. See [LICENSE](LICENSE).
