# Testing the Windows installer

This guide is for testing `speech-enabled-boot.exe` on Windows 10 or 11 with NVDA or
Narrator. It is written so that a blind person can follow it alone. The
messages below are the English ones, shown when Windows is not in Spanish.

**Warning:** part 3 erases all data on the USB drive. Use a test drive.

## What you need

- Windows 10 or 11.
- NVDA **installed** (portable NVDA does not read the Windows permission
  prompt) or Narrator: Control, Windows and Enter turns it on.
- A test USB drive, 8 GB or larger.
- The Speech-Enabled Boot ZIP for Windows: `speech-enabled-boot-VERSION-windows-x86_64.zip`.
- The Ventoy ZIP for Windows: `ventoy-VERSION-windows.zip`, from
  github.com/ventoy/Ventoy/releases.

## Part 1. Prepare the folder

1. In File Explorer, select the Speech-Enabled Boot ZIP and press Alt and Enter
   (Properties). If there is an "Unblock" check box, Tab to it, check it with
   Space and press Enter. This way Windows does not warn when the program
   opens.
2. With the ZIP selected, press the Applications key (or Shift and F10) and
   choose "Extract All". Press Enter twice. You get a folder
   `speech-enabled-boot-VERSION-windows-x86_64` with a folder `speech-enabled-boot-VERSION`
   inside.
3. Do the same with the Ventoy ZIP, and in "Extract All" type as destination
   the `speech-enabled-boot-VERSION` folder from the previous step. Ventoy2Disk.exe may
   end up inside one or two subfolders: the program finds it.

## Part 2. Open the program

1. Go into the `speech-enabled-boot-VERSION` folder, find `speech-enabled-boot.exe` (press S
   until you reach it) and press Enter.
2. If "Windows protected your PC" appears: Tab to "More info", Enter, then
   Tab to "Run anyway" and Enter.
3. A console window opens. The screen reader should read:
   "Speech-Enabled Boot VERSION. Installer for Windows." and the options, 1 to 4 and 0.
   If it does not read it by itself, with NVDA press NVDA and B; with
   Narrator, Narrator and H, or the review arrows.

Write down: did the screen reader read the menu by itself? Are all lines
clear?

## Part 3. Prepare the drive with Ventoy (erases the drive)

1. Plug in the test drive.
2. Type 2 and Enter.
3. You should hear "Using Ventoy VERSION from the folder..." and the list of
   USB drives, one per line: "Disk N: model, size, USB, without Ventoy". The
   Windows disk must not appear.
4. Type the disk number of the drive and Enter.
5. You should hear "Warning: all data on disk N will be erased...". Type
   ERASE in capital letters and Enter.
6. The Windows permission prompt appears ("Do you want to allow this app to
   make changes to your device?", Ventoy2Disk). Focus starts on No: press Tab
   or Shift and Tab until you hear "Yes", and Enter.
7. You should hear "Progress: 25 percent", then 50 and 75, then "Ventoy is
   installed on disk N", "Waiting for Windows to show the drive" and "Done.
   Speech-Enabled Boot is installed on E:" (with the drive letter).
8. Press Enter to close.

Write down: how long did it take? Did you hear every message? Did any window
appear besides the permission prompt?

Also try, with the same drive: open the program again, option 2, choose the
disk, and hear "This disk already has Ventoy VERSION" with the options update
or install again. Choose 0 to cancel.

## Part 4. Status, install and remove

1. Open the program, type 4 and Enter. You should hear the drive with
   "Ventoy VERSION on E:, with Speech-Enabled Boot".
2. Open the program, type 3 and Enter, then y and Enter. You should hear
   "Done. Speech-Enabled Boot was removed from E:".
3. Open the program, type 1 and Enter, then y and Enter. You should hear
   "Done. Speech-Enabled Boot is installed on E:".
4. Repeat step 3: it should work the same (installing twice does no harm).

## Part 5. Boot from the drive

Follow `docs/prueba-hardware.en.md` with this drive.

## If something fails

- What the console said: in the window, NVDA and B reads it all. To save it,
  open "Command Prompt" in the folder (type `cmd` in File Explorer's address
  bar and Enter) and run `speech-enabled-boot.exe status > status.txt`.
- If Ventoy2Disk failed: the file `log.txt` is in the Ventoy folder.
- Send those files and your notes, with the Windows version (Windows and
  Pause, or `winver`).
