# Bootvoice

Spoken image selector for Ventoy USB drives.

[Versión en español](README.md)

## What it is

Ventoy lets you boot many images (ISO, IMG, VHD, WIM, EFI) from a single USB
drive. Its menu is visual only: a blind person cannot tell which image is
selected.

Bootvoice adds a selector that speaks. When booting from the drive:

1. You hear a beep, then a voice with the instructions.
2. Arrow keys move through the list of images and read each name aloud.
3. After confirming with Enter, the computer restarts and boots that image once.
4. On the next boot, Bootvoice comes back.

Default language: Spanish. English, Brazilian Portuguese and French are
included, and more can be added.

## Status

Version 0.0.1, the first published one. Tested in virtual machines (QEMU,
with BIOS, UEFI and Secure Boot), and the Windows installer with Wine. Not yet
tested:

- On real computers, especially sound on recent Intel laptops (SOF) and
  enrolling the Secure Boot key.
- The Windows installer on real Windows, with NVDA or Narrator.

If you try it, reports are very welcome: the guide
[docs/prueba-hardware.en.md](docs/prueba-hardware.en.md) explains how.

## Requirements

- A USB drive with Ventoy (tested with Ventoy 1.1.19). On Windows, the
  Bootvoice installer can install Ventoy on the drive.
- An x86_64 (64-bit) computer, booting in UEFI or legacy BIOS mode.
- To hear speech: a supported sound card (Intel HDA, USB, AC97, Intel SOF in
  recent laptops and others). Without sound, Bootvoice uses beeps from the
  internal PC speaker.

## Installation

### From Windows

A console program, in Spanish or English depending on Windows, made to be
used with NVDA or Narrator: short sentences, one per line, and answers with
a number and Enter. Step-by-step guide: `docs/prueba-windows.en.md`.

1. Download `bootvoice-0.0.1-windows-x86_64.zip` from the project's Releases
   page on GitHub and extract it ("Extract All").
2. If the drive does not have Ventoy yet: download the Ventoy ZIP for Windows
   (github.com/ventoy/Ventoy/releases) and extract it inside the
   `bootvoice-0.0.1` folder.
3. Open `bootvoice.exe`. Options:
   1. Install Bootvoice on a drive that already has Ventoy.
   2. Prepare a drive with Ventoy (erases the drive; asks you to type ERASE)
      and install Bootvoice. It uses Ventoy2Disk in command-line mode, and
      Windows asks for administrator permission.
   3. Remove Bootvoice.
   4. Show the status of the drives.

Installing or removing Bootvoice needs no administrator permission and does
not touch other disks: only drives with the Ventoy layout. The Windows disk is
never offered. If Windows says "Windows protected your PC" (the program is
not signed): "More info" and "Run anyway".

It also works from the command line:
`bootvoice.exe install|uninstall|status|ventoy`, with `-target E:`, `-yes`,
`-lang es|en`, and for `ventoy`: `-gpt`, `-nosb` (no Secure Boot), `-all`
(also offer non-USB disks).

### From Linux

With the drive plugged in:

1. Download the latest version's ZIP from the project's Releases page on
   GitHub, for example `bootvoice-0.0.1-linux-x86_64.zip`, and its `.sha256` file.
2. Check and unzip:

```bash
sha256sum -c bootvoice-0.0.1-linux-x86_64.zip.sha256
```

```bash
unzip bootvoice-0.0.1-linux-x86_64.zip
```

3. Find the drive's disk name, for example with `lsblk`.
4. Go into the folder and run the installer:

```bash
cd bootvoice-0.0.1
```

```bash
sudo ./install.sh /dev/sdX
```

If you built Bootvoice yourself (see "Building"), run
`sudo scripts/install.sh --from out /dev/sdX` from the repository.

Replace `/dev/sdX` with your drive. The installer:

- Checks that the disk has Ventoy.
- Does not format anything or delete your images.
- Copies `bootvoice.iso` to the `/bootvoice` folder on the drive.
- Adds to `/ventoy/ventoy.json` the line that starts Bootvoice, keeping the
  rest of your configuration, with a backup copy (`ventoy.json.bootvoice.bak`).
- If you already had a `ventoy_grub.cfg`, it is kept as `ventoy_grub_user.cfg`
  (opened with F6 from the Ventoy menu).

You can also pass the folder where the drive is mounted instead of the disk.

### Uninstalling

On Windows: option 3 in `bootvoice.exe`. On Linux, in the ZIP folder:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

Restores the previous Ventoy configuration. `bootvoice.json` is kept.

## Usage

When booting from the drive, Bootvoice says how many images it found, the
instructions, and the first image, for example: "1 of 12, Ubuntu 24.04
desktop, 64 bit".

### Keys

- Up and Down arrows: move through the list and hear each image.
- Home and End: go to the first or last image.
- Enter: choose. Bootvoice asks "Boot X? Enter for yes, Escape for no".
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

### Internal disk of this computer

The last entry in the list is "Internal disk of this computer". It boots the
system installed on the computer (Windows, Linux) without removing the drive.
This helps, for example, when an installer restarts and setup must continue
on the newly installed system.

- BIOS: boots the first disk that is not the USB drive.
- UEFI: looks for the Windows boot manager or a known distribution's boot
  loader on the other disks; if none is found, it hands control back to the
  computer, which goes on with its next boot option.
- If there is nothing to boot, Bootvoice comes back.

It can be removed with `"local_disk_entry": false` in `bootvoice.json`.

### If the chosen boot does not work

Before booting an image, the drive's boot loader clears the request in
`/bootvoice/grubenv` and checks that it was cleared. If it cannot (for
example, with a file system GRUB cannot write), it does not boot the image, to
avoid a loop. Bootvoice comes back and says so when it starts.

### Without sound

Bootvoice is never silent: without a sound card it uses the internal PC speaker.

Many laptops have no such speaker. If a computer stays silent, Bootvoice
leaves a report on the drive, `bootvoice/diag.log`. The guide
[docs/prueba-hardware.en.md](docs/prueba-hardware.en.md) explains how to
test a computer and send that report.

- Moving through the list: one tone; lower near the top, higher near the end.
- Top or end of the list: two low tones.
- Confirmation question: two rising tones.
- Choice accepted: three rising tones.
- Error: one long low tone.

## The chosen system starts with speech

If Bootvoice recognizes the image, it boots it in its speech mode, without
touching the image's menu. It says so when reading the list: "1 of 3, Arch
Linux, starts with speech".

- Arch Linux: "with speech" entry (espeakup).
- Debian installer (netinst or DVD): "Install with speech synthesis".
- Ubuntu desktop 24.04, Linux Mint (Cinnamon) and Debian live (GNOME): Orca
  screen reader, in Bootvoice's language.

For other known images, Bootvoice says the shortcut before booting:

- Fedora Workstation: "To turn on the screen reader, press Super, Alt and S".
- Windows: "To turn on Narrator, press Control, Windows and Enter".
- openSUSE (Agama installer): "Warning: this image may not have a screen reader".

Only that boot changes. The entries Bootvoice adds to `ventoy.json` are
removed the next time Bootvoice starts. From the normal Ventoy menu, images
boot as always.

If `ventoy.json` already has its own `conf_replace` or `injection` for that
image, Bootvoice leaves them alone and the image boots as it is.

To turn this off: `"target_accessibility": false` in `bootvoice.json`.

### Rules

Each distribution has a JSON rule (`internal/a11y/rules/`). You can add or fix
rules without rebuilding, in the `/bootvoice/a11y/rules/` folder on the drive.
A rule with the same `id` replaces the built-in one.

A rule has:

- `match`: how to recognize the image. `exists` (files that must be there),
  `absent` (files that must not), `contains` (file and text).
- `replace`: image files to change (Ventoy's `conf_replace` plugin, at most 2
  per mode). Each one with `modes` (`legacy`, `uefi`, empty: both), `file`,
  `img` (1 to also change it inside the EFI image) and `edits`:
  - `find` and `replace`: Go regular expression; `count` limits the changes.
  - `require`: expression that must be present.
  - `prepend`, `append`: text at the start or the end.
  - `{locale}` (for example `en_US.UTF-8`) and `{lang}` can be used.
- `inject`: files added to the initramfs (`injection` plugin).
- `hint`: message with the shortcut, if the image has no automatic speech mode.

If a change does not find what it looks for, the image boots as it is.

To see which rule recognizes each image:

```bash
out/bootvoice a11y -target /media/VENTOY -mode uefi /iso/my-image.iso
```

## Configuration

The `bootvoice.json` file, at the root of the drive, stores preferences.
Changes made with the keyboard (language, rate, volume) are saved there.

```json
{
    "language": "en",
    "voice": "",
    "rate": 160,
    "volume": 80,
    "idle_repeat_seconds": 30,
    "target_accessibility": true,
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
- `target_accessibility`: boot the chosen image in its speech mode.
- `local_disk_entry`: show the "Internal disk of this computer" entry.
- `remember_last`: start the list at the last chosen image (Bootvoice stores
  it in `last_image`).
- `aliases`: the name to read for each image.

Bootvoice also uses the `menu_alias` entries of `ventoy.json`.
If an image has an alias in both files, the one in `bootvoice.json` wins.

### How file names are read

Without an alias, the file name is turned into readable text:

- `ubuntu-24.04.1-desktop-amd64.iso` is read "Ubuntu 24.04.1 desktop, 64 bit".
- `debian-12.7.0-amd64-netinst.iso` is read "Debian 12.7.0 network install, 64 bit".

To check how a name will be read:

```bash
out/bootvoice name -lang en my-image.iso
```

## Translations

Texts live in `internal/i18n/lang/` (one JSON file per language).
To add or fix a language without rebuilding, copy the file to the
`/bootvoice/lang/` folder on the drive, for example `/bootvoice/lang/pt.json`.

Each file has:

- `code`, `name` and `voice` (espeak-ng voice).
- `messages`: interface messages.
- `words`: file name words to translate (for example `desktop`).
- `arch`: architectures (for example `amd64` to "64 bit").
- `files`: file type added to the name (for example `img`).

## How it works

- `ventoy.json` contains `"VTOY_DEFAULT_IMAGE": "F6>bootvoice"`. This makes
  Ventoy run `/ventoy/ventoy_grub.cfg` on every boot, before its menu.
- That file reads the `bv_next` variable from `/bootvoice/grubenv` (the same
  format `grub-reboot` uses).
  - If an image was requested, it clears the request, checks that it was
    cleared, and boots the image.
  - Otherwise it boots `bootvoice.iso`.
  - If anything fails, the normal Ventoy menu is shown. The drive always stays bootable.
- `bootvoice.iso` is a minimal Linux (Ubuntu 24.04 kernel and an initramfs with
  busybox, ALSA and espeak-ng). The selector is written in Go.
- On UEFI, `bootvoice.iso` boots through Ubuntu's signed chain (signed shim
  and GRUB, signed kernel), so it also works with Secure Boot.
- When you choose an image, the selector writes `bv_next` and restarts.
- On laptops with ASoC sound (Intel SOF, SoundWire) it applies the card's UCM
  profile with `alsaucm` (speakers if present, else headphones) and plays on
  the output the profile names.
- For speech in the chosen system, the selector reads the ISO (ISO9660,
  without mounting it), writes modified copies of its menus to
  `/bootvoice/a11y/` and adds `conf_replace` / `injection` entries to
  `ventoy.json` for that image only.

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

Output goes to `out/`: `bootvoice.iso` (about 61 MB), `ventoy_grub.cfg`,
`bootvoice` (Linux installer), `bootvoice.exe` (Windows installer) and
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
without publishing it. `bootvoice version` shows the version, which also
appears in `bootvoice/diag.log`.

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
- Speech in real ISOs (Arch, Debian, Ubuntu, Mint, Debian live, Fedora;
  download them first; `ISOS="..."` picks which):
  `sudo tests/e2e/a11y_qemu.sh ISO_DIR uefi out`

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
  Windows left an NTFS drive without ejecting it, Bootvoice still mounts it.
- Installers that restart several times (Windows) come back to Bootvoice on
  the second boot, just as Ventoy returns to its menu. To continue with the
  installed system, choose "Internal disk of this computer".
- Speech in the chosen system: tested with Arch 2026.12, Debian 13.8 netinst,
  Ubuntu 24.04.5 desktop, Linux Mint 27 Cinnamon and Debian live 13.8 GNOME.
  Other versions may need rule changes. On Mint, Cinnamon with Orca reads less
  than GNOME. On Fedora 45, Orca speaks at first but then stops responding
  (under study): Bootvoice only gives the shortcut.

## License

GPLv3. See [LICENSE](LICENSE).
