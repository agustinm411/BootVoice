# Speech-Enabled Boot user manual

Version 0.0.2, December 2026.

Speech-Enabled Boot is a spoken selector for USB drives with Ventoy. When you start the computer from the drive, a voice reads the list of images (ISO, IMG, VHD, WIM, EFI) and you choose with the keyboard which one to start. You do not need to see the screen.

You can listen to this manual inside the program: press H or F1. Down arrow and up arrow read the next and previous paragraph. Right arrow and left arrow jump to the next and previous section. Escape closes the manual.

## What you need

- A USB drive with Ventoy. Tested with Ventoy 1.1.19. If your drive does not have Ventoy yet, the Windows installer can add it.
- A 64-bit (x86_64) computer that starts in UEFI or legacy BIOS mode.
- To hear the voice: a sound card, USB headphones, or a monitor or TV with sound connected through HDMI or DisplayPort. Without sound, the program uses beeps from the computer's internal speaker, if it has one.

## Install from Windows

The installer is a console program in Spanish or English, depending on the Windows language. It works with NVDA and Narrator: it writes short sentences, one per line, and you answer with a number and Enter.

1. Download speech-enabled-boot-0.0.2-windows-x86_64.zip from the project's Releases page on GitHub.
2. Extract it with "Extract all".
3. If your drive does not have Ventoy, also download the Ventoy ZIP for Windows from github.com/ventoy/Ventoy/releases and extract it inside the speech-enabled-boot-0.0.2 folder.
4. Plug in the drive and open speech-enabled-boot.exe.
5. Choose an option with its number and Enter. Option 1: install on a drive that already has Ventoy. Option 2: prepare a drive with Ventoy and install; it erases everything on the drive and asks you to type ERASE to confirm. Option 3: remove Speech-Enabled Boot. Option 4: show the status of the drives.
6. When it finishes, you will hear "Done". You can now copy images to the drive.

If Windows says "Windows protected your PC", the program is not signed: choose "More info" and then "Run anyway".

Installing or removing does not need administrator rights. Only drives with Ventoy are offered; the Windows disk never appears. Option 2 does ask for administrator rights, because it installs Ventoy.

## Install from Linux

1. Download speech-enabled-boot-0.0.2-linux-x86_64.zip and its .sha256 file from the project's Releases page.
2. Check the download and extract it. In a terminal:

```bash
sha256sum -c speech-enabled-boot-0.0.2-linux-x86_64.zip.sha256
unzip speech-enabled-boot-0.0.2-linux-x86_64.zip
```

3. Find the disk name of the drive, for example with the lsblk command. It is usually /dev/sdb or /dev/sdc.
4. Enter the folder and run the installer, replacing /dev/sdX with your drive's disk:

```bash
cd speech-enabled-boot-0.0.2
sudo ./install.sh /dev/sdX
```

The installer checks that the disk has Ventoy. It does not format anything or delete your images. It copies the program to the speech-enabled-boot folder of the drive and adds to Ventoy's configuration the line that starts it, with a backup copy.

## Update

To update, install the new version on the same drive, from Windows or Linux, as in a normal installation.

## First start

1. Plug in the drive and turn on the computer.
2. Open the computer's boot menu and choose the USB drive. The key depends on the manufacturer; the most common are F12, F11, F10, F8 and Escape. On many computers you can also put the drive first in the boot order.
3. Wait for the beep. A few seconds later, the voice welcomes you.
4. If the computer has other disks with images, the voice asks which disk to search. If not, it reads how many images it found and the first one.

If you hear nothing after a minute, see the section "If there is no sound".

## Choose the disk

When the computer has more than one disk, the voice asks: "Which disk should I search for images?". Each disk is named by its type, model and size, for example "Internal disk, Samsung SSD 970, 512 gigabytes".

- Up arrow and down arrow: go through the disks.
- Enter: search the chosen disk.
- The last option is "All disks": it searches all of them.

The first option is always the Ventoy drive. Next time, the question starts at the disk you chose.

From the image list, the Backspace key goes back to this question to change disk.

If only the Ventoy drive is present, there is no question: the program searches the drive and says so.

## Choose and start an image

The voice says how many images it found, the instructions and the current image, for example "1 of 12, Ubuntu 24.04 desktop, 64 bit".

1. Go through the list with up arrow and down arrow.
2. Press Enter on the image you want. The voice asks "Start Ubuntu 24.04 desktop, 64 bit? Enter for yes, Escape for no".
3. Press Enter again to confirm. The computer restarts and starts that image once.
4. On the next start, Speech-Enabled Boot comes back, on the last image chosen. So if an installer restarts the computer, just press Enter to return to it.

Speech-Enabled Boot checks the start of each image. Images that do not look bootable are hidden, and the voice says how many there are at the start. Press F2 to show or hide them. When shown, the problem is said after the name:

- "incomplete file, may not start": the file is smaller than it should be. This happens when a download or a copy was cut off. Download or copy it again.
- "not bootable": it is a data-only ISO, with no boot loader.
- "unrecognized format, may be damaged": the start of the file is not that of its format. It may be damaged or have the wrong extension.

An image shown with a warning can still be chosen. If there is no warning, the image may still be damaged elsewhere: the check only reads the start of the file.

## Keys

- Up arrow and down arrow: move through the list.
- Home and End: go to the first or last entry.
- Enter: choose. In the confirmation question, Enter means yes.
- Escape: in the confirmation question, it means no. In the list, it opens the normal Ventoy menu.
- A letter: jump to the next entry starting with that letter. For H, L and R, which are commands, hold Shift and press the letter.
- R: repeat the current entry.
- H or F1: open this manual.
- F2: show or hide images that do not look bootable.
- Backspace: go back to the disk question.
- Plus and minus: raise and lower the speech rate.
- Page Up and Page Down: raise and lower the volume.
- L: change language. It is announced in the new language. The languages are Spanish and English.

If you press no key for 30 seconds, the voice repeats the instructions.

With Caps Lock on, H, L and R jump to entries instead of being commands. F1 always opens the manual.

## Read this manual

- H or F1: open the manual. It announces how many sections it has and the title of the first one.
- Down arrow: next paragraph. At the end of a section, it goes to the title of the next one.
- Up arrow: previous paragraph.
- Right arrow: next section.
- Left arrow: previous section.
- Home: start of the manual. End: last paragraph.
- R or Enter: repeat the current paragraph.
- Escape, H, F1 or Backspace: close the manual and go back to where you were.

The rate and volume keys also work inside the manual.

The same manual is in the docs folder of the downloaded ZIP file, in Spanish and English.

## Images on other disks

Speech-Enabled Boot can start images stored on the computer's internal disks or on other USB drives and disks, not only on the Ventoy drive. In the list they end with "on another disk", for example "4 of 6, Ubuntu 24.04, on another disk".

- It reads disks with NTFS, exFAT, FAT, ext4 and XFS.
- It opens them read-only: it changes nothing on them.
- It searches up to four folders deep, for example Users, Ana, Downloads, and skips system folders such as Windows, Program Files or AppData.
- A partition with a .ventoyignore file in its main folder is not searched.
- It only works in UEFI mode. In legacy BIOS, Ventoy cannot start images from another disk, so only the drive is offered.
- Disks encrypted with BitLocker are not read, nor the Windows partition if it was left hibernated.

## Start the system on the internal disk

The last entry in the list is "Start from the internal disk". It starts the system installed on the computer (Windows or Linux) without removing the drive. It is useful, for example, when an installer restarts and you need to continue with the newly installed system.

If there is nothing to start on the internal disk, Speech-Enabled Boot comes back.

## Screen reader of the chosen system

Speech-Enabled Boot starts the image as it is. Its screen reader is turned on the way that system indicates. Some common shortcuts:

- Windows setup and desktop: Control, Windows and Enter turns on Narrator.
- Ubuntu, Fedora and other GNOME desktops: Super, Alt and S turns on Orca.
- Debian installer: in its boot menu, the S key and then Enter chooses the installation with speech synthesis.

## If there is no sound

The program never stays silent on purpose. If it finds no sound card, it uses beeps from the computer's internal speaker. Many laptops do not have that speaker.

- Try other headphones or speakers, or USB headphones.
- If a monitor or TV is connected through HDMI or DisplayPort, the voice also plays there.
- Raise the volume with Page Up.

If a computer stays silent, the program leaves a report on the drive, in the file speech-enabled-boot/diag.log. You can send it to the project to ask for help; the hardware test guide, in the docs folder, explains how.

## Beep signals

Without a sound card, beeps tell you what is happening:

- When you move through the list: one tone, lower near the top and higher near the end.
- Top or end of the list: two low tones.
- Confirmation question: two rising tones.
- Choice accepted: three rising tones.
- Error: one long low tone.

## Settings

Preferences are saved in the file speech-enabled-boot.json, in the main folder of the drive. Changes you make with the keyboard (language, rate, volume, unbootable images, last disk and last image) are saved automatically. To change other options, open the file with a text editor.

- language: language: es or en.
- voice: espeak-ng voice. Empty uses the language's voice.
- rate: speech rate, from 80 to 400 words per minute. Initial value: 160.
- volume: volume, from 10 to 100. Initial value: 80.
- idle_repeat_seconds: seconds without keys before repeating the instructions. 0 turns repetition off.
- local_disk_entry: true shows the "Start from the internal disk" entry; false removes it.
- remember_last: true starts the list at the last image chosen.
- other_drives: true also searches for images on other disks; false only on the drive, without asking.
- hdmi_audio: true also speaks through HDMI or DisplayPort.
- show_unbootable: true also shows images that do not look bootable. Default: false, they are hidden. F2 changes it.
- aliases: a custom name for each image. For example, "/iso/Win11_24H2_English_x64.iso": "Windows 11 for reinstalling".

The program also uses the names in menu_alias of Ventoy's ventoy.json file. If an image has a name in both files, the one in speech-enabled-boot.json is used.

## How names are read

Without a custom name, the file name is turned into text that is easy to listen to. For example, ubuntu-24.04.1-desktop-amd64.iso is read "Ubuntu 24.04.1 desktop, 64 bit".

If a name sounds wrong, give it a custom name in aliases.

## Troubleshooting

- The computer starts Windows or another system instead of the drive: choose the drive in the computer's boot menu. In legacy BIOS, the computer must have the drive first in the boot order.
- An image has a warning after its name, such as "incomplete file": see the section "Choose and start an image".
- You chose an image and Speech-Enabled Boot comes back with the warning "the chosen image could not be started": the image may be damaged. Copy it to the drive again. If the warning says the boot loader cannot write to the drive, format the drive with exFAT, Ventoy's usual format, using Ventoy.
- The voice says "I cannot find the Ventoy drive": the drive was unplugged or the computer does not recognize it. Plug it into another port, preferably directly on the computer.
- A disk does not appear in the question: it has no file system Ventoy can read, it is encrypted, or the computer started in legacy BIOS.
- An image you copied is not in the list: if the voice said at the start that some images are hidden, press F2 to see them and hear the warning. Otherwise, check that its extension is .iso, .img, .vhd, .vhdx, .wim, .vtoy or .efi, and that it is not in a system folder.
- To use the normal Ventoy menu, press Escape in the list.

## Uninstall

From Windows: open speech-enabled-boot.exe and choose option 3.

From Linux, in the ZIP folder:

```bash
sudo ./install.sh --uninstall /dev/sdX
```

Ventoy's configuration is left as it was before installing. Your images and the speech-enabled-boot.json file are not deleted.

## Privacy

Speech-Enabled Boot does not use the Internet or send data. It only writes to the Ventoy drive: your preferences, the boot request and the sound report diag.log, which has technical data about the computer and is not sent anywhere. Other disks are opened read-only.

## Glossary

- Ventoy: free program that lets you start many images from a single USB drive.
- Image: a file with a complete system, for example a Windows or Linux installer. The most common is the ISO.
- UEFI and BIOS: the two ways computers start. Recent computers use UEFI; old ones, BIOS.
- Boot menu: the computer's menu for choosing which disk to start from. It opens with a key when turning on, such as F12.
- Secure Boot: a UEFI protection that only lets signed programs start. Speech-Enabled Boot works with it.
- espeak-ng: the speech synthesizer the program uses.

## Help and contact

To report a problem or suggest an improvement, open an issue on the project page on GitHub: github.com/agustinm411/speech-enabled-boot. If the problem is about sound, attach the diag.log file.

Speech-Enabled Boot is free software, licensed under the GPL version 3.
