# Speech-Enabled Boot

Spoken image selector for Ventoy USB drives.

[Versión en español](README.md)

## What it is

Ventoy lets you boot many images (ISO, IMG, VHD, WIM, EFI) from a single USB
drive. Its menu is visual only: a blind person cannot tell which image is
selected.

Speech-Enabled Boot adds a selector that speaks. When booting from the drive:

1. You hear a beep, then a voice with the instructions.
2. Arrow keys move through the list of images and read each name aloud.
3. After confirming with Enter, the computer restarts and boots that image once.
4. On the next boot, Speech-Enabled Boot comes back.

Default language: Spanish. English, Brazilian Portuguese and French are
included, and more can be added.

## Status

Version 0.0.1, the first published one. Tested in virtual machines (QEMU,
with BIOS, UEFI and Secure Boot), the Windows installer with Wine, and on a
real desktop computer in UEFI mode (USB headset, Ubuntu chosen through the
computer's boot menu). Not yet tested:

- On laptops, especially sound on recent Intel ones (SOF), and enrolling the
  Secure Boot key.
- The Windows installer on real Windows, with NVDA or Narrator.

If you try it, reports are very welcome: the guide
[docs/prueba-hardware.en.md](docs/prueba-hardware.en.md) explains how.

## Requirements

- A USB drive with Ventoy (tested with Ventoy 1.1.19). On Windows, the
  Speech-Enabled Boot installer can install Ventoy on the drive.
- An x86_64 (64-bit) computer, booting in UEFI or legacy BIOS mode.
- To hear speech: a supported sound card (Intel HDA, USB, AC97, Intel SOF in
  recent laptops and others). Without sound, Speech-Enabled Boot uses beeps from the
  internal PC speaker.

## Installation

### From Windows

A console program, in Spanish or English depending on Windows, made to be
used with NVDA or Narrator: short sentences, one per line, and answers with
a number and Enter. Step-by-step guide: `docs/prueba-windows.en.md`.

1. Download `speech-enabled-boot-0.0.1-windows-x86_64.zip` from the project's Releases
   page on GitHub and extract it ("Extract All").
2. If the drive does not have Ventoy yet: download the Ventoy ZIP for Windows
   (github.com/ventoy/Ventoy/releases) and extract it inside the
   `speech-enabled-boot-0.0.1` folder.
3. Open `speech-enabled-boot.exe`. Options:
   1. Install Speech-Enabled Boot on a drive that already has Ventoy.
   2. Prepare a drive with Ventoy (erases the drive; asks you to type ERASE)
      and install Speech-Enabled Boot. It uses Ventoy2Disk in command-line mode, and
      Windows asks for administrator permission.
   3. Remove Speech-Enabled Boot.
   4. Show the status of the drives.

Installing or removing Speech-Enabled Boot needs no administrator permission and does
not touch other disks: only drives with the Ventoy layout. The Windows disk is
never offered. If Windows says "Windows protected your PC" (the program is
not signed): "More info" and "Run anyway".

It also works from the command line:
`speech-enabled-boot.exe install|uninstall|status|ventoy`, with `-target E:`, `-yes`,
`-lang es|en`, and for `ventoy`: `-gpt`, `-nosb` (no Secure Boot), `-all`
(also offer non-USB disks).

### From Linux

With the drive plugged in:

1. Download the latest version's ZIP from the project's Releases page on
   GitHub, for example `speech-enabled-boot-0.0.1-linux-x86_64.zip`, and its `.sha256` file.
2. Check and unzip:

```bash
sha256sum -c speech-enabled-boot-0.0.1-linux-x86_64.zip.sha256
```

```bash
unzip speech-enabled-boot-0.0.1-linux-x86_64.zip
```

3. Find the drive's disk name, for example with `lsblk`.
4. Go into the folder and run the installer:

```bash
cd speech-enabled-boot-0.0.1
```

```bash
sudo ./install.sh /dev/sdX
```

If you built Speech-Enabled Boot yourself (see "Building"), run
`sudo scripts/install.sh --from out /dev/sdX` from the repository.

Replace `/dev/sdX` with your drive. The installer:

- Checks that the disk has Ventoy.
- Does not format anything or delete your images.
- Copies `speech-enabled-boot.iso` to the `/speech-enabled-boot` folder on the drive.
- Adds to `/ventoy/ventoy.json` the line that starts Speech-Enabled Boot, keeping the
  rest of your configuration, with a backup copy (`ventoy.json.speech-enabled-boot.bak`).
- If you already had a `ventoy_grub.cfg`, it is kept as `ventoy_grub_user.cfg`
  (opened with F6 from the Ventoy menu).

You can also pass the folder where the drive is mounted instead of the disk.

### Uninstalling

On Windows: option 3 in `speech-enabled-boot.exe`. On Linux, in the ZIP folder:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

Restores the previous Ventoy configuration. `speech-enabled-boot.json` is kept.

## Usage

When booting from the drive, Speech-Enabled Boot says how many images it found, the
instructions, and the first image, for example: "1 of 12, Ubuntu 24.04
desktop, 64 bit".

### Keys

- Up and Down arrows: move through the list and hear each image.
- Home and End: go to the first or last image.
- Enter: choose. Speech-Enabled Boot asks "Boot X? Enter for yes, Escape for no".
- A letter: jump to the next image starting with that letter.
  For H, L and R, which are commands, hold Shift and press the letter.
- R: repeat the current image.
- H or F1: spoken help.
- Plus and minus: speech rate.
- Page Up and Page Down: volume.
- L: change language (announced in the new language). Order: English,
  Spanish, French, Portuguese.
- Escape: open the normal Ventoy menu.

If no key is pressed for 30 seconds, the instructions are repeated.

The list starts at the last chosen image: after an installer restarts, Enter
is enough to go back to it. Home goes to the first one.

Note: with Caps Lock on, H, L and R jump to images instead of being commands.
F1 is always help.

### Images on other drives

Speech-Enabled Boot also looks for images on the computer's other drives: internal
disks and other USB drives or disks. They are read after the ones on the
drive, ending with "on another drive": "4 of 6, Ubuntu 24.04, on another
drive".

- File systems: NTFS, exFAT, FAT, ext4 and XFS. Drives are opened read-only:
  Speech-Enabled Boot changes nothing on them.
- It looks up to four folders deep (for example `Users\Ana\Downloads`) and
  skips system folders (`Windows`, `Program Files`, `AppData`, `/usr`...). A
  partition with a `.ventoyignore` file at its root is not searched.
- When you choose one, Ventoy boots it as in its "browse" mode (F2).
- UEFI mode only. In legacy BIOS Ventoy does not manage to boot them, so they
  are not listed.
- Encrypted drives (BitLocker) are not read, nor the Windows partition when
  Windows left it hibernated in a way that cannot be opened.

It can be turned off with `"other_drives": false` in `speech-enabled-boot.json`.

### Internal disk of this computer

The last entry in the list is "Internal disk of this computer". It boots the
system installed on the computer (Windows, Linux) without removing the drive.
This helps, for example, when an installer restarts and setup must continue
on the newly installed system.

- BIOS: boots the first disk that is not the USB drive.
- UEFI: looks for the Windows boot manager or a known distribution's boot
  loader on the other disks; if none is found, it hands control back to the
  computer, which goes on with its next boot option.
- If there is nothing to boot, Speech-Enabled Boot comes back.

It can be removed with `"local_disk_entry": false` in `speech-enabled-boot.json`.

### If the chosen boot does not work

Before booting an image, the drive's boot loader clears the request in
`/speech-enabled-boot/grubenv` and checks that it was cleared. If it cannot (for
example, with a file system GRUB cannot write), it does not boot the image, to
avoid a loop. Speech-Enabled Boot comes back and says so when it starts.

### Without sound

Speech-Enabled Boot is never silent: without a sound card it uses the internal PC speaker.

If a monitor or TV is connected through HDMI or DisplayPort, speech also
comes out of it, besides the sound card. Intel graphics are included; with
AMD and NVIDIA it may or may not work, depending on the computer.

Many laptops have no such speaker. If a computer stays silent, Speech-Enabled Boot
leaves a report on the drive, `speech-enabled-boot/diag.log`. The guide
[docs/prueba-hardware.en.md](docs/prueba-hardware.en.md) explains how to
test a computer and send that report.

- Moving through the list: one tone; lower near the top, higher near the end.
- Top or end of the list: two low tones.
- Confirmation question: two rising tones.
- Choice accepted: three rising tones.
- Error: one long low tone.

## Screen reader of the chosen system

Speech-Enabled Boot boots the image as it is, without changing its menus. The chosen
system's screen reader is turned on the way that system provides. Some
common shortcuts:

- Windows (setup and desktop): Control, Windows and Enter turns on Narrator.
- Ubuntu, Fedora and other GNOME desktops: Super, Alt and S turns on Orca.
- Debian installer: at the boot menu, the S key and Enter choose the install
  with speech synthesis.

## Configuration

The `speech-enabled-boot.json` file, at the root of the drive, stores preferences.
Changes made with the keyboard (language, rate, volume) are saved there.

```json
{
    "language": "en",
    "voice": "",
    "rate": 160,
    "volume": 80,
    "idle_repeat_seconds": 30,
    "local_disk_entry": true,
    "remember_last": true,
    "aliases": {
        "/iso/Win11_24H2_English_x64.iso": "Windows 11 for reinstalling"
    }
}
```

- `language`: interface language (`es`, `en`, `pt`, `fr`).
- `voice`: espeak-ng voice. Empty: the language's voice (for example `en-us`).
- `rate`: speech rate, 80 to 400 words per minute.
- `volume`: volume, 10 to 100.
- `idle_repeat_seconds`: seconds without keys before repeating the instructions.
  0 turns repetition off.
- `local_disk_entry`: show the "Internal disk of this computer" entry.
- `remember_last`: start the list at the last chosen image (Speech-Enabled Boot stores
  it in `last_image`).
- `other_drives`: also look for images on the other drives.
- `hdmi_audio`: also speak through HDMI or DisplayPort when a monitor with
  sound is connected.
- `aliases`: the name to read for each image.

Speech-Enabled Boot also uses the `menu_alias` entries of `ventoy.json`.
If an image has an alias in both files, the one in `speech-enabled-boot.json` wins.

### How file names are read

Without an alias, the file name is turned into readable text:

- `ubuntu-24.04.1-desktop-amd64.iso` is read "Ubuntu 24.04.1 desktop, 64 bit".
- `debian-12.7.0-amd64-netinst.iso` is read "Debian 12.7.0 network install, 64 bit".

To check how a name will be read:

```bash
out/speech-enabled-boot name -lang en my-image.iso
```

## Translations

Texts live in `internal/i18n/lang/` (one JSON file per language).
To add or fix a language without rebuilding, copy the file to the
`/speech-enabled-boot/lang/` folder on the drive, for example `/speech-enabled-boot/lang/pt.json`.

Each file has:

- `code`, `name` and `voice` (espeak-ng voice).
- `messages`: interface messages.
- `words`: file name words to translate (for example `desktop`).
- `arch`: architectures (for example `amd64` to "64 bit").
- `files`: file type added to the name (for example `img`).

## How it works

- `ventoy.json` contains `"VTOY_DEFAULT_IMAGE": "F6>speech-enabled-boot"`. This makes
  Ventoy run `/ventoy/ventoy_grub.cfg` on every boot, before its menu.
- That file reads the `bv_next` variable from `/speech-enabled-boot/grubenv` (the same
  format `grub-reboot` uses).
  - If an image was requested, it clears the request, checks that it was
    cleared, and boots the image.
  - Otherwise it boots `speech-enabled-boot.iso`.
  - If anything fails, the normal Ventoy menu is shown. The drive always stays bootable.
- `speech-enabled-boot.iso` is a minimal Linux (Ubuntu 24.04 kernel and an initramfs with
  busybox, ALSA and espeak-ng). The selector is written in Go.
- On UEFI, `speech-enabled-boot.iso` boots through Ubuntu's signed chain (signed shim
  and GRUB, signed kernel), so it also works with Secure Boot.
- When you choose an image, the selector writes `bv_next` and restarts.
- On laptops with ASoC sound (Intel SOF, SoundWire) it applies the card's UCM
  profile with `alsaucm` (speakers if present, else headphones) and plays on
  the output the profile names.

More details (in Spanish): [docs/fase0-informe.md](docs/fase0-informe.md) and
[docs/fase2a-informe.md](docs/fase2a-informe.md).

## Building

On Ubuntu 24.04 (or a recent Debian):

```bash
sudo apt install gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools dosfstools binutils faketime
```

Go 1.24 or newer (go.dev/dl), with `go` in the `PATH`.

```bash
scripts/build.sh
```

Output goes to `out/`: `speech-enabled-boot.iso` (about 61 MB), `ventoy_grub.cfg`,
`speech-enabled-boot` (Linux installer), `speech-enabled-boot.exe` (Windows installer) and
`SHA256SUMS`.

Ubuntu packages are downloaded from snapshot.ubuntu.com at a fixed date and
checked with SHA-256 (`build/packages.lock`).

The build is reproducible: with the same commit and the same tool versions
(listed in `BUILDINFO`), `SHA256SUMS` comes out the same on any machine. To
compare with a published release:
`SOURCE_DATE_EPOCH=$(git log -1 --format=%ct) scripts/build.sh`.

On Ubuntu 24.04 the dependencies can be installed with
`sudo scripts/ci-deps.sh build` (or `e2e` for the QEMU tests).

### Publishing a version

1. Change the number in `VERSION` and add its section to `CHANGELOG.md` and
   `CHANGELOG.en.md`.
2. Push a matching tag, for example `v0.0.1`. A version with a hyphen
   (`v0.0.1-rc.1`) is published as a release candidate (prerelease).
3. The GitHub "Publicación" action runs the whole CI (tests, double build to
   check it is reproducible, QEMU tests), builds the ZIP with
   `scripts/package.sh` and creates the release with the notes from both
   CHANGELOGs.

The same action can be started by hand on any branch: it builds the ZIP
without publishing it. `speech-enabled-boot version` shows the version, which also
appears in `speech-enabled-boot/diag.log`.

## Tests

- Unit tests: `go test ./...`
- One-shot boot mechanism with real Ventoy in QEMU: `sudo tests/fase0/oneshot_qemu.sh`
- End-to-end test in QEMU, BIOS and UEFI, with audio, without a sound card
  and with an internal disk: `sudo tests/e2e/e2e_qemu.sh all out`
- The same with another file system on the drive:
  `sudo FS=ntfs tests/e2e/e2e_qemu.sh "bios uefi" out` (also `fat32`, `ext4`)
- Secure Boot, enrolling the key with keys only:
  `sudo tests/e2e/secureboot_qemu.sh out`
- Windows installer under Wine (install, remove, fake Ventoy2Disk):
  `tests/wine/wine_test.sh out`

## Known limitations

- x86_64 only.
- Intel SOF sound (laptops since 2019): drivers, firmware and UCM profiles are
  included, but QEMU cannot emulate it and it has not been tested on real
  computers yet. AMD laptops with an audio DSP will probably stay silent:
  Ubuntu 24.04 does not ship that firmware.
- Secure Boot: works, but the first time on each computer Ventoy's key must
  be enrolled on a screen without speech. The guide
  [docs/secure-boot.en.md](docs/secure-boot.en.md) gives the exact keys.
- If the drive is chosen with the computer's boot menu (F8, F12...), the
  computer returns to the drive when restarting in UEFI mode. In legacy BIOS
  mode it cannot: the drive must go first in the boot order (BIOS settings),
  or the computer starts from its internal disk after choosing an image.
- Drive file systems tested: exFAT (Ventoy's), NTFS, FAT32 and ext4. If
  Windows left an NTFS drive without ejecting it, Speech-Enabled Boot still mounts it.
- Installers that restart several times (Windows) come back to Speech-Enabled Boot on
  the second boot, just as Ventoy returns to its menu. To continue with the
  installed system, choose "Internal disk of this computer".

## License

GPLv3. See [LICENSE](LICENSE).
