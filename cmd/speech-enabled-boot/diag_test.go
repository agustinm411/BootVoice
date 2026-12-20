package main

import "testing"

func TestKernelAudioFilter(t *testing.T) {
	for l, want := range map[string]bool{
		"<6>[ 0.8] Performance Events: PMU not available, using software events only.":                          false,
		"<6>[ 3.1] sof-audio-pci-intel-tgl 0000:00:1f.3: DSP detected with PCI class/subclass/prog-if 0x040100": true,
		"<3>[ 4.2] snd_hda_intel 0000:00:1f.3: no codecs found!":                                                true,
		"<4>[ 5.0] cs35l41-hda i2c-CSC3551:00-cs35l41-hda.0: Direct firmware load for cirrus/x.wmfw failed":     true,
		"<6>[ 1.3] pps_core: Software ver. 5.3.6":                                                               false,
	} {
		if got := reKernelAudio.MatchString(l); got != want {
			t.Errorf("%q: %v", l, got)
		}
	}
}
