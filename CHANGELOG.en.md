# Changes

One section per version, newest first. Release notes are taken from here
and from CHANGELOG.md (`scripts/release-notes.sh`).

## Unreleased

- Quick check of each image: reads the start of the file and warns after the
  name if it is incomplete (cut-off download or copy), an ISO with no boot
  loader, or not in the expected format.
- Images that do not look bootable are hidden, and the voice says how many
  there are. F2 shows or hides them (`show_unbootable`, off by default).

## 0.0.1

First version. Includes everything in 0.0.1-rc.1, plus:

- New name: **Speech-Enabled Boot** (formerly Bootvoice). Files and folders
  become `speech-enabled-boot`. The name is spoken with the English voice.
- If the computer has more than one disk, at start it asks where to look for
  images (Ventoy drive, each disk, or all). The choice is remembered
  (`last_disk`). Backspace returns to the question.
- Built-in user manual: H or F1 opens it; it is read by sections and
  paragraphs. It covers installation, use, troubleshooting and a glossary,
  in all four languages, and ships in the ZIP's `docs` folder.
- Fix: speech cut out, especially with an HDMI monitor or TV. Each phrase
  opened and closed the sound output, and the monitor takes a moment to
  enable sound each time, so the start of phrases was lost. Now the output
  stays open, with silence between phrases, and a slow HDMI output no
  longer holds back the main one.
- Spanish texts in Chilean Spanish, informal "tú". Error messages say what
  to do.

- Languages: Spanish and English. The L key switches between them. The ISO
  only carries the voices for those two languages (11 MB less).
- The list starts at the last chosen image (`remember_last`, on by default).
  Home goes to the first one.
- English guides: testing on real computers, Secure Boot and the Windows
  installer.
- After choosing an image, the computer returns to the drive even if it was
  picked with the computer's boot menu (F8, F12...). UEFI only; in legacy
  BIOS the drive must go first in the boot order.
- Removed automatic speech in the chosen system (per-distribution rules).
  The program boots each image as it is; the screen reader is turned on the
  way each system provides.
- Images on other drives: internal disks and other USB drives (NTFS, exFAT,
  FAT, ext4, XFS), read-only, in UEFI mode. They are read ending with "on another disk".
- Sound through HDMI and DisplayPort: if a monitor with sound is connected,
  speech also comes out of it (Intel graphics; AMD and NVIDIA depending on
  the computer).

## 0.0.1-rc.1

First published version (release candidate).

Status: tested in virtual machines (QEMU) and with Wine. Not yet tested on
real computers or on real Windows; see "Status" in the README.

- Spoken image selector for Ventoy: lists the ISO/IMG/VHD/EFI files on the
  drive, reads their names aloud and boots the chosen one once.
- Keys: arrows, Home, End, Enter with confirmation, letters (Shift+H, L and R
  for those letters), R repeat, H or F1 help, + and - rate, Page Up and Page
  Down volume, L language, Escape Ventoy menu.
- Spanish (default) and English; translations in JSON.
- PC speaker beeps when there is no sound card.
- The chosen system boots with speech when the way is known: Arch, Debian
  (installer), Ubuntu desktop, Linux Mint and Debian live; hints for
  Fedora, Windows and openSUSE (Agama).
- Sound on modern laptops (Intel SOF, SoundWire, UCM profiles) and a
  diagnostic log `bootvoice/diag.log`.
- "Internal disk of this computer" entry.
- Drive in exFAT, NTFS, FAT32 or ext4.
- Secure Boot (Ventoy key enrollment guided by keys).
- Windows installer (`bootvoice.exe`, a console program for NVDA and
  Narrator): installs or removes Bootvoice and prepares the drive with
  Ventoy2Disk.
- BIOS and UEFI x86_64. Reproducible image.
