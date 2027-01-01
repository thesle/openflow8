// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"encoding/binary"
	"math"
	"testing"
)

func validTestDump(size int) []byte {
	data := make([]byte, size)
	data[0] = 0xF0
	data[1] = 0x00
	data[2] = 0x20
	data[3] = 0x32
	data[4] = 0x21
	data[len(data)-1] = 0xF7
	return data
}

func putPackedFloat(data []byte, param floatParam, value float32) {
	var raw [4]byte
	binary.LittleEndian.PutUint32(raw[:], math.Float32bits(value))
	data[param.msbOff] = 0
	for i := 0; i < 4; i++ {
		data[param.dataOffs[i]] = raw[i] & 0x7F
		if raw[i]&0x80 != 0 {
			data[param.msbOff] |= 1 << param.bitIndices[i]
		}
	}
}

func putMatrixFloat(data []byte, source, destination int, value float32) {
	unpackedOff := matrixStart + 4*(matrixWidth*source+destination)
	var raw [4]byte
	binary.LittleEndian.PutUint32(raw[:], math.Float32bits(value))
	for i := 0; i < 4; i++ {
		n := unpackedOff + i
		group, bit := n/6, n%6
		pos := 6 + 7*group + bit
		maskOff := 5 + 7*group
		data[pos] = raw[i] & 0x7F
		if raw[i]&0x80 != 0 {
			data[maskOff] |= 1 << bit
		}
	}
}

func putUnpackedUint16(data []byte, unpackedOff int, value uint16) {
	var raw [2]byte
	binary.LittleEndian.PutUint16(raw[:], value)
	for i := 0; i < 2; i++ {
		n := unpackedOff + i
		group, bit := n/6, n%6
		pos := 6 + 7*group + bit
		maskOff := 5 + 7*group
		data[pos] = raw[i] & 0x7F
		if raw[i]&0x80 != 0 {
			data[maskOff] |= 1 << bit
		}
	}
}

func TestApplySysExDumpDecodesEQFrequencies(t *testing.T) {
	data := validTestDump(0x0C00)
	putUnpackedUint16(data, inputBlockStart+inputEQFreqOffset, 100)
	putUnpackedUint16(data, inputBlockStart+inputEQFreqOffset+2, 500)
	putUnpackedUint16(data, inputBlockStart+inputBlockStride+inputEQFreqOffset+4, 1500)
	mainBlock := busBlockStart + (15-10)*busBlockStride
	mon1Block := busBlockStart
	putUnpackedUint16(data, mainBlock+busEQFreqOffset, 63)
	putUnpackedUint16(data, mon1Block+busEQFreqOffset+2*8, 16000)

	result, err := ApplySysExDump(DefaultState(), data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	if got := result.State.Channels[0].EQFrequency[0]; got != 100 {
		t.Fatalf("channel 1 band 1 frequency = %d, want 100", got)
	}
	if got := result.State.Channels[0].EQFrequency[1]; got != 500 {
		t.Fatalf("channel 1 band 2 frequency = %d, want 500", got)
	}
	if got := result.State.Channels[1].EQFrequency[2]; got != 1500 {
		t.Fatalf("channel 2 band 3 frequency = %d, want 1500", got)
	}
	if got := result.State.Buses[0].EQFrequency[0]; got != 63 {
		t.Fatalf("Main band 1 frequency = %d, want 63", got)
	}
	if got := result.State.Buses[1].EQFrequency[8]; got != 16000 {
		t.Fatalf("Mon 1 band 9 frequency = %d, want 16000", got)
	}
}

func TestApplySysExDumpPacksMainLevelAndControls(t *testing.T) {
	data := validTestDump(0x0C00)
	putMatrixFloat(data, 15, 15, -13.3)
	putMatrixFloat(data, 0, 15, -20)
	data[channelMutes[0].offset] = 1
	data[channelSolos[1].offset] = 1
	data[fxSysex[0].param1Off] = 37
	data[fxSysex[0].param2Off] = 1
	data[fxSysex[0].presetOff] = 3

	result, err := ApplySysExDump(DefaultState(), data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	if got := result.State.Buses[0].Level; got != 90 {
		t.Fatalf("Main level = %d, want 90", got)
	}
	if got := result.State.Channels[0].Level; got != 80 {
		t.Fatalf("channel level = %d, want 80", got)
	}
	if !result.State.Channels[0].Mute {
		t.Fatal("channel 1 mute was not decoded")
	}
	if !result.State.Channels[1].Solo {
		t.Fatal("channel 2 solo was not decoded")
	}
	if got := result.State.FX[0].Param1; got != 37 {
		t.Fatalf("FX param1 = %d, want 37", got)
	}
	if got := result.State.FX[0].Param2; got != 1 {
		t.Fatalf("FX param2 = %d, want 1", got)
	}
	if got := result.State.FX[0].Preset; got != 2 {
		t.Fatalf("FX preset = %d, want 2", got)
	}
}

func TestValidateSysExDumpRejectsBadDump(t *testing.T) {
	if err := ValidateSysExDump([]byte{1, 2, 3}); err == nil {
		t.Fatal("short dump accepted")
	}
	data := validTestDump(128)
	data[4] = 0x22
	if err := ValidateSysExDump(data); err == nil {
		t.Fatal("wrong model accepted")
	}
}

func TestApplySysExDumpPreservesCustomNames(t *testing.T) {
	base := DefaultState()
	base.Channels[0].CustomName = "Vocal"
	base.Channels[0].Name = "Hardware"
	base.Buses[1].CustomName = "Wedges"
	data := validTestDump(0x0C00)

	result, err := ApplySysExDump(base, data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	if got := result.State.Channels[0].CustomName; got != "Vocal" {
		t.Fatalf("channel custom name = %q, want Vocal", got)
	}
	if got := result.State.Buses[1].CustomName; got != "Wedges" {
		t.Fatalf("bus custom name = %q, want Wedges", got)
	}
}

func TestApplySysExDumpPacksPhonesLevel(t *testing.T) {
	data := validTestDump(0x0C00)
	putMatrixFloat(data, 9, 9, -10)

	result, err := ApplySysExDump(DefaultState(), data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	if got := result.State.PhonesLevel; got != 96 {
		t.Fatalf("Phones level = %d, want 96", got)
	}
}

func TestApplySysExDumpDecodesIndependentBusMatrixLevels(t *testing.T) {
	data := validTestDump(0x0C00)
	putMatrixFloat(data, 15, 15, 0)
	putMatrixFloat(data, 10, 10, -20)
	putMatrixFloat(data, 11, 11, -30)
	putMatrixFloat(data, 12, 12, -40)
	putMatrixFloat(data, 13, 13, -50)

	result, err := ApplySysExDump(DefaultState(), data)
	if err != nil {
		t.Fatalf("ApplySysExDump: %v", err)
	}
	want := [BusCount]int{111, 80, 64, 48, 33}
	for bus, expected := range want {
		if got := result.State.Buses[bus].Level; got != expected {
			t.Fatalf("bus %d level = %d, want %d", bus, got, expected)
		}
	}
}

func TestUnpackSysExPayloadRestoresMatrixAcrossPackingGroups(t *testing.T) {
	data := validTestDump(0x0C00)
	putMatrixFloat(data, 11, 11, -30)
	unpacked := unpackSysExPayload(data)
	if len(unpacked) == 0 {
		t.Fatal("payload did not unpack")
	}
	got, ok := decodeMatrixFloat(unpacked, 11, 11)
	if !ok {
		t.Fatal("matrix value did not decode")
	}
	if math.Abs(float64(got+30)) > 0.001 {
		t.Fatalf("matrix value = %f, want -30", got)
	}
}
