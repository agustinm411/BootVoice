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

Default language: Spanish. English is included, and more can be added.

## Requirements

- A USB drive with Ventoy already installed (tested with Ventoy 1.1.19).
- An x86_64 (64-bit) computer, booting in UEFI or legacy BIOS mode.
- To hear speech: a supported sound card (Intel HDA, USB, AC97 and others).
  Without sound, Bootvoice uses beeps from the internal PC speaker.

## Installation

From Linux, with the drive plugged in:

1. Get the files `bootvoice.iso`, `ventoy_grub.cfg` and `bootvoice`
   (from a release, or by building: see "Building").
2. Find the drive's disk name, for example with `lsblk`.
3. Run:

```bash
sudo scripts/install.sh --from out /dev/sdX
```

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

```bash
sudo scripts/install.sh --uninstall /dev/sdX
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
- R: repeat the current image.
- H or F1: spoken help.
- Plus and minus: speech rate.
- Page Up and Page Down: volume.
- L: change language (announced in the new language).
- Escape: open the normal Ventoy menu.

If no key is pressed for 30 seconds, the instructions are repeated.

Note: H, L and R are commands, so they cannot jump to images starting with
those letters. Use the arrows to reach them.

### Without sound

Bootvoice is never silent: without a sound card it uses the internal PC speaker.

- Moving through the list: one tone; lower near the top, higher near the end.
- Top or end of the list: two low tones.
- Confirmation question: two rising tones.
- Choice accepted: three rising tones.
- Error: one long low tone.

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
    "aliases": {
        "/iso/Win11_24H2_English_x64.iso": "Windows 11 for reinstalling"
    }
}
```

- `language`: interface language (`es`, `en`).
- `voice`: espeak-ng voice. Empty: the language's voice (for example `en-us`).
- `rate`: speech rate, 80 to 400 words per minute.
- `volume`: volume, 10 to 100.
- `idle_repeat_seconds`: seconds without keys before repeating the instructions.
  0 turns repetition off.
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
- When you choose an image, the selector writes `bv_next` and restarts.

More details (in Spanish): [docs/fase0-informe.md](docs/fase0-informe.md).

## Building

On Ubuntu 24.04 (or a recent Debian):

```bash
sudo apt install golang gcc curl zstd cpio kmod grub-common grub-pc-bin grub-efi-amd64-bin xorriso mtools binutils faketime
```

```bash
scripts/build.sh
```

Output goes to `out/`: `bootvoice.iso` (about 37 MB), `ventoy_grub.cfg`,
`bootvoice` (installer program) and `SHA256SUMS`.

Ubuntu packages are downloaded from snapshot.ubuntu.com at a fixed date and
checked with SHA-256 (`build/packages.lock`).

## Tests

- Unit tests: `go test ./...`
- One-shot boot mechanism with real Ventoy in QEMU: `sudo tests/fase0/oneshot_qemu.sh`
- End-to-end test in QEMU, BIOS and UEFI, with audio:
  `sudo tests/e2e/e2e_qemu.sh all out`

## Known limitations

- x86_64 only.
- Many recent laptops use Intel SOF sound, which needs firmware not yet
  included. Those computers will get beeps.
- Secure Boot: depends on the Ventoy setup; not tested.
- Tested with the data partition in exFAT (Ventoy's default).
  NTFS, FAT32 and ext4 are not tested yet.
- Installers that restart several times (Windows) come back to Bootvoice on
  the second boot, just as Ventoy returns to its menu.

## License

GPLv3. See [LICENSE](LICENSE).
