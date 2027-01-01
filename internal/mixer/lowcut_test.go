// SPDX-License-Identifier: GPL-3.0-only

package mixer

import "testing"

func TestLowCutMeasuredTaper(t *testing.T) {
	if got := LowCutHz(0); got != 20 {
		t.Fatalf("LowCutHz(0) = %d, want 20", got)
	}
	if got := LowCutHz(92); got != 234 {
		t.Fatalf("LowCutHz(92) = %d, want measured 234", got)
	}
	if got := LowCutHz(127); got != 600 {
		t.Fatalf("LowCutHz(127) = %d, want 600", got)
	}
	if got := lowCutHzToCC(426); got != 114 {
		t.Fatalf("lowCutHzToCC(426) = CC %d, want CC 114 (423 Hz)", got)
	}
	if got := lowCutHzToCC(600); got != 127 {
		t.Fatalf("lowCutHzToCC(600) = CC %d, want 127", got)
	}
}

func TestFormatLowCutUsesMeasuredFrequency(t *testing.T) {
	if got := FormatLowCut(114); got != "423 Hz" {
		t.Fatalf("FormatLowCut(114) = %q, want 423 Hz", got)
	}
}

func putPackedU16(t *testing.T, data []byte, loOff, hiOff int, value uint16) {
	put := func(pos int, b byte) {
		groupPos := (pos + 2) % 7
		if groupPos == 0 || pos < groupPos {
			t.Fatalf("test offset %d cannot carry a high bit", pos)
		}
		msbOff := pos - groupPos
		data[pos] = b & 0x7F
		if b&0x80 != 0 {
			data[msbOff] |= 1 << (groupPos - 1)
		}
	}
	put(loOff, byte(value))
	put(hiOff, byte(value>>8))
}

func TestApplySysExDumpDecodesLowCutLittleEndianBytes(t *testing.T) {
	data := validTestDump(0x0C00)
	putPackedU16(t, data, channelLowCuts[0].loOff, channelLowCuts[0].hiOff, 137)
	putPackedU16(t, data, channelLowCuts[1].loOff, channelLowCuts[1].hiOff, 600)

	result, err := ApplySysExDump(DefaultState(), data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	if got := result.State.Channels[0].LowCut; got != 72 {
		t.Fatalf("channel 1 low cut = CC %d, want CC 72 (137 Hz)", got)
	}
	if got := result.State.Channels[1].LowCut; got != 127 {
		t.Fatalf("channel 2 low cut = CC %d, want CC 127 (600 Hz)", got)
	}
}
