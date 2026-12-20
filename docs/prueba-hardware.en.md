# Testing on a real computer

This guide is for testing Speech-Enabled Boot on a specific computer, especially laptops
from 2019 onwards. It is written so that a blind person can follow it alone.
You do not need to see the screen.

The test changes nothing on the computer's disk. It only writes to the USB
drive.

## What you need

- The USB drive with Ventoy and Speech-Enabled Boot installed.
- The computer you want to test, turned off.
- Another computer to read the result at the end.
- The key that opens that computer's boot menu. The most common ones:
  - Dell, Lenovo ThinkPad, Toshiba: F12.
  - HP: Escape and then F9, or F9 directly.
  - Lenovo IdeaPad: F12, or the small "Novo" button on the side.
  - Asus: Escape or F8.
  - Acer: F12 (sometimes it has to be enabled in the settings).
  - MSI: F11.
  - Apple with an Intel processor: hold Option (Alt) while turning it on.

## Steps

1. Plug in the USB drive with the computer turned off.
2. Turn it on and press the boot menu key several times, once per second,
   for about 10 seconds.
3. In the boot menu, the USB drive is usually the first or second option.
   Press Down Arrow as many times as needed and then Enter. If you do not know
   its position, try the first option first (Enter without moving).
4. Wait up to 1 minute.

### If you hear the voice or tones from the speakers

Speech-Enabled Boot works on that computer. To complete the test:

1. Press Down Arrow and Up Arrow: you should hear the image names.
2. Press Page Up to raise the volume and Page Down to lower it.
3. Press Escape: the computer restarts and shows the Ventoy menu. Hold the
   power button for about 5 seconds to turn it off.

If the voice comes out of the headphones but not the speakers, or the other
way round, write it down: it is useful information.

### If you hear only beeps from the internal speaker

There is fallback sound, but Speech-Enabled Boot did not find the sound card or could
not use it. Wait 2 more minutes (sometimes the card is slow) and then go on
with "If you hear nothing".

### If you hear nothing

Many modern laptops have no internal speaker for beeps, so silence is also a
result.

1. Wait 2 minutes after choosing the USB drive. During that time Speech-Enabled Boot
   writes the diagnostic log to the drive.
2. Hold the power button for about 5 seconds until the computer turns off.

Speech-Enabled Boot may not have started at all (for example, if the computer booted
from its own disk). In that case the log is not written and the file date
will be that of an earlier test.

## Sending the result

1. Plug the USB drive into another computer.
2. Open the `speech-enabled-boot` folder on the drive and copy the file `diag.log`.
3. Send it together with:
   - Make and model of the tested computer.
   - What you heard: voice, only beeps, or nothing.
   - If you tried headphones, what happened with them.

`diag.log` is a text file. It contains the computer model, the sound devices
the system found, the output Speech-Enabled Boot chose, the sound profile (UCM) it
applied and the kernel messages about sound and firmware. It contains no user
names, passwords or the list of images on the drive.

## What to expect

- Classic Intel HDA (almost all desktops, and laptops up to 2018): voice.
- USB (headphones or USB sound card), any computer: voice.
- Intel SOF with HDA (`sof-hda-dsp`), many Intel laptops since 2019: voice.
- Intel SOF with SoundWire (`sof-soundwire`), mid and high-end Intel laptops
  since 2021: voice, to be tested.
- Cirrus (CS35L41) or TI (TAS2781) amplifiers, some Lenovo, Asus, HP and Dell:
  voice, to be tested.
- AMD with a DSP (ACP/SOF), some recent AMD laptops: probably silence (missing
  firmware).
- Chromebooks and Apple Silicon: not supported.
