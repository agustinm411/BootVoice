# Secure Boot

Many computers with Windows 8 or later have Secure Boot turned on. Ventoy
works with it, but the first time the drive is used on each computer,
Ventoy's key has to be enrolled. That step is done by a program of the
computer (MokManager) that has no speech. This guide gives the exact keys to
do it without seeing the screen.

It is done **only once per computer**. After that, Speech-Enabled Boot starts and
speaks as usual.

If your computer does not have Secure Boot turned on, or the key was enrolled
before, none of this is needed: Speech-Enabled Boot speaks in less than a minute.

## How to know if it is needed

Boot from the drive. If a minute passes with no voice and no beeps, and the
drive works on other computers, Secure Boot is probably stopping it. Follow
the steps.

## Steps

Press each key once and wait one second between keys.

1. Boot from the USB drive and wait 20 seconds. The screen shows a
   verification error.
2. Press **Enter**. You have 10 seconds for the next step.
3. Press **Enter** again. The key management menu opens.
4. Press **Down Arrow** and **Enter**: "Enroll key from disk".
5. Press **Enter**: chooses the drive (its name is VTOYEFI).
6. Press **Down Arrow** three times and **Enter**: chooses Ventoy's key file.
7. Press **Down Arrow** and **Enter**: "Continue".
8. Press **Down Arrow** and **Enter**: "Yes".
9. Press **Enter**: "Reboot".

Wait up to a minute: Speech-Enabled Boot should speak.

## If it does not work

- If more than 10 seconds passed at step 2 or 3, the computer goes on by
  itself and returns to the error or restarts. Turn it off by holding the
  power button for 5 seconds and start again.
- If the computer has other disks, the list at step 5 may have more than one
  name and the drive may not be the first. If there is still no voice after
  restarting, repeat everything and at step 5 press **Down Arrow** once before
  **Enter**. If at any moment you want to leave without changing anything,
  press **Escape** several times.
- The wrong key cannot be enrolled by mistake: you have to choose the key
  file and confirm with "Yes".
- Another option is turning Secure Boot off in the computer's settings
  (BIOS/UEFI). That screen is visual and different for each brand; ask a
  sighted person for help.

## What each step does

Ventoy is not signed by Microsoft, so the first boot program (shim) does not
let it continue until its key is in the computer's list of allowed keys
(MOK). Speech-Enabled Boot itself boots through Ubuntu's signed chain (signed shim and
GRUB, kernel signed by Canonical).

The key sequence is tested in QEMU with
`sudo tests/e2e/secureboot_qemu.sh out`, with Ventoy 1.1.19. Other Ventoy
versions may change the order of the files at step 6.
