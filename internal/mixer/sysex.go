// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	sysexStart = 0xF0
	sysexEnd   = 0xF7

	levelDBMin = -70.0
	levelDBMax = 10.0
	gainMin    = -20.0
	gainMax    = 60.0
	eqMin      = -15.0
	eqMax      = 15.0
	panMin     = -1.0
	panMax     = 1.0
	balMin     = -1.0
	balMax     = 1.0
	limiterMin = -30.0
	limiterMax = 0.0

	namesStart        = 0x0554
	namesStride       = 0x1E
	nameScanLen       = 14
	matrixStart       = 24
	matrixWidth       = 16
	inputBlockStart   = 1580
	inputBlockStride  = 56
	inputEQFreqOffset = 28
	busBlockStart     = 1972
	busBlockStride    = 100
	busEQFreqOffset   = 36
	minEQFrequency    = 20
	maxEQFrequency    = 20000
	minDumpSize       = 100
	maxParamCC        = 127
	compScaleMax      = 100.0
)

var behringerID = []byte{0x00, 0x20, 0x32}

type floatParam struct {
	msbOff     int
	dataOffs   [4]int
	bitIndices [4]uint8
}

type lowCutParam struct {
	loOff int
	hiOff int
}

type boolParam struct {
	offset   int
	inverted bool
}

type fxSysExLayout struct {
	param1Off int
	param2Off int
	presetOff int
}

type SyncResult struct {
	State          *State
	ParameterCount int
	DumpSize       int
}

func ValidateSysExDump(data []byte) error {
	if len(data) < minDumpSize {
		return fmt.Errorf("dump too small: %d bytes", len(data))
	}
	if data[0] != sysexStart {
		return fmt.Errorf("missing SysEx start byte")
	}
	if data[len(data)-1] != sysexEnd {
		return fmt.Errorf("missing SysEx end byte")
	}
	if len(data) < 5 || data[1] != behringerID[0] || data[2] != behringerID[1] || data[3] != behringerID[2] {
		return fmt.Errorf("unexpected manufacturer ID")
	}
	if data[4] != 0x21 {
		return fmt.Errorf("unexpected model byte 0x%02X", data[4])
	}
	return nil
}

func unpackSysExPayload(data []byte) []byte {
	if len(data) < 6 {
		return nil
	}
	end := len(data) - 1
	unpacked := make([]byte, 0, 2622)
	for pos := 5; pos+7 <= end; pos += 7 {
		mask := data[pos]
		for bit := 0; bit < 6; bit++ {
			b := data[pos+1+bit]
			if mask&(1<<bit) != 0 {
				b |= 0x80
			}
			unpacked = append(unpacked, b)
		}
	}
	return unpacked
}

func decodeUint16(data []byte, off int) (int, bool) {
	if off < 0 || off+2 > len(data) {
		return 0, false
	}
	return int(binary.LittleEndian.Uint16(data[off : off+2])), true
}

func decodeEQFrequency(data []byte, off int) (int, bool) {
	hz, ok := decodeUint16(data, off)
	if !ok || hz < minEQFrequency || hz > maxEQFrequency {
		return 0, false
	}
	return hz, true
}

func decodeMatrixFloat(data []byte, source, destination int) (float32, bool) {
	if source < 0 || source >= matrixWidth || destination < 0 || destination >= matrixWidth {
		return 0, false
	}
	off := matrixStart + 4*(matrixWidth*source+destination)
	if off+4 > len(data) {
		return 0, false
	}
	v := math.Float32frombits(binary.LittleEndian.Uint32(data[off : off+4]))
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0, false
	}
	return v, true
}

func decodeFloat(data []byte, param floatParam) (float32, bool) {
	maxOff := param.dataOffs[0]
	for _, off := range param.dataOffs[1:] {
		if off > maxOff {
			maxOff = off
		}
	}
	if param.msbOff >= len(data) || maxOff >= len(data) {
		return 0, false
	}
	msb := data[param.msbOff]
	var raw [4]byte
	for i := 0; i < 4; i++ {
		b := data[param.dataOffs[i]]
		if msb&(1<<param.bitIndices[i]) != 0 {
			b |= 0x80
		}
		raw[i] = b
	}
	v := math.Float32frombits(binary.LittleEndian.Uint32(raw[:]))
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0, false
	}
	return v, true
}

func dbToCC(db float32) int {
	if db < float32(levelDBMin) {
		return 0
	}
	clamped := clampFloat(float64(db), levelDBMin, levelDBMax)
	cc := 1 + ((clamped-levelDBMin)/(levelDBMax-levelDBMin))*126
	return clampInt(int(math.Round(cc)), 0, 127)
}

func rangeToCC(value, min, max float32) int {
	clamped := clampFloat(float64(value), float64(min), float64(max))
	normalized := (clamped - float64(min)) / (float64(max) - float64(min))
	return clampInt(int(math.Round(normalized*maxParamCC)), 0, 127)
}

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func decodeLowCut(data []byte, param lowCutParam) (int, bool) {
	if param.loOff <= 0 || param.loOff >= len(data) || param.hiOff >= len(data) {
		return 0, false
	}
	lo, ok := restoreSysExByte(data, param.loOff)
	if !ok {
		return 0, false
	}
	hi, ok := restoreSysExByte(data, param.hiOff)
	if !ok {
		return 0, false
	}
	return int(lo) + int(hi)*256, true
}

func decodeBool(data []byte, param boolParam) (bool, bool) {
	if param.offset >= len(data) {
		return false, false
	}
	raw := data[param.offset]
	if param.inverted {
		return raw == 0, true
	}
	return raw != 0, true
}

func restoreSysExByte(data []byte, pos int) (byte, bool) {
	if pos >= len(data) {
		return 0, false
	}
	groupPos := (pos + 2) % 7
	if groupPos == 0 {
		return 0, false
	}
	if pos < groupPos {
		return data[pos], true
	}
	msbOff := pos - groupPos
	if msbOff >= len(data) {
		return data[pos], true
	}
	b := data[pos]
	bitIndex := groupPos - 1
	if data[msbOff]&(1<<bitIndex) != 0 {
		b |= 0x80
	}
	return b, true
}

func decodeSysExName(data []byte, start int) string {
	end := start + nameScanLen
	if end > len(data) {
		end = len(data)
	}
	var restored []byte
	for i := start; i < end; i++ {
		if b, ok := restoreSysExByte(data, i); ok {
			restored = append(restored, b)
		}
	}
	nameStart := len(restored)
	for i, b := range restored {
		if b >= 0x20 {
			nameStart = i
			break
		}
	}
	after := restored[nameStart:]
	nameLen := len(after)
	for i, b := range after {
		if b == 0 {
			nameLen = i
			break
		}
	}
	return string(after[:nameLen])
}

func copyState(src *State) *State {
	if src == nil {
		return DefaultState()
	}
	cp := *src
	return &cp
}

// ApplySysExDump parses a FLOW 8 state dump and returns a complete updated
// copy of base. The encoding is the reverse-engineered packed format used by
// the reference abelroes/flow-8-midi implementation: floats are stored as four
// 7-bit bytes with their high bits collected in nearby MSB bytes.
func ApplySysExDump(base *State, data []byte) (*SyncResult, error) {
	if err := ValidateSysExDump(data); err != nil {
		return nil, err
	}
	state := copyState(base)
	count := 0
	unpacked := unpackSysExPayload(data)

	for i := 0; i < ChannelCount; i++ {
		if v, ok := decodeMatrixFloat(unpacked, i, 15); ok {
			state.Channels[i].Level = dbToCC(v)
			count++
		}
		if i < len(channelGains) && i < 6 {
			if v, ok := decodeFloat(data, channelGains[i]); ok {
				state.Channels[i].Gain = rangeToCC(v, gainMin, gainMax)
				count++
			}
		}
		if i < len(channelPans) {
			if v, ok := decodeFloat(data, channelPans[i]); ok {
				state.Channels[i].Balance = rangeToCC(v, panMin, panMax)
				count++
			}
		}
		if i < len(channelCompressors) && i < 6 {
			if v, ok := decodeFloat(data, channelCompressors[i]); ok {
				state.Channels[i].Compressor = int(math.Round(float64(clampFloat(float64(v), 0, 1) * compScaleMax)))
				count++
			}
		}
		if i < len(channelLowCuts) && i < 6 {
			if hz, ok := decodeLowCut(data, channelLowCuts[i]); ok {
				state.Channels[i].LowCut = lowCutHzToCC(hz)
				count++
			}
		}

		inputBlock := inputBlockStart + i*inputBlockStride
		for band := range state.Channels[i].EQFrequency {
			if hz, ok := decodeEQFrequency(unpacked, inputBlock+inputEQFreqOffset+2*band); ok {
				state.Channels[i].EQFrequency[band] = hz
				count++
			}
		}

		eqTables := [][]floatParam{channelEqLow, channelEqLowMid, channelEqHiMid, channelEqHi}
		for band, table := range eqTables {
			if i >= len(table) {
				continue
			}
			if v, ok := decodeFloat(data, table[i]); ok {
				state.Channels[i].EQ[band] = rangeToCC(v, eqMin, eqMax)
				count++
			}
		}

		sendDestinations := [4]int{10, 11, 12, 13}
		for send, destination := range sendDestinations {
			if v, ok := decodeMatrixFloat(unpacked, i, destination); ok {
				state.Channels[i].Sends[send] = dbToCC(v)
				count++
			}
		}

		if i < len(channelMutes) {
			if muted, ok := decodeBool(data, channelMutes[i]); ok {
				state.Channels[i].Mute = muted
				count++
			}
		}
		if i < len(channelSolos) {
			if solo, ok := decodeBool(data, channelSolos[i]); ok {
				state.Channels[i].Solo = solo
				count++
			}
		}
		if i < len(channelPhantoms) {
			if phantom, ok := decodeBool(data, channelPhantoms[i]); ok {
				state.Channels[i].Phantom = phantom
				count++
			}
		}

		nameOff := namesStart + i*namesStride
		if nameOff+nameScanLen <= len(data) {
			state.Channels[i].Name = decodeSysExName(data, nameOff)
		}
	}

	if v, ok := decodeMatrixFloat(unpacked, 9, 9); ok {
		state.PhonesLevel = dbToCC(v)
		count++
	}

	busSources := [BusCount]int{15, 10, 11, 12, 13}
	for i := 0; i < BusCount; i++ {
		if v, ok := decodeMatrixFloat(unpacked, busSources[i], busSources[i]); ok {
			state.Buses[i].Level = dbToCC(v)
			count++
		}
		// Only Main has a balance control in the FLOW 8 protocol model.
		if i == 0 && i < len(busBalances) {
			if v, ok := decodeFloat(data, busBalances[i]); ok {
				state.Buses[i].Balance = rangeToCC(v, balMin, balMax)
				count++
			}
		}
		// Main and the two monitor buses have limiters and 9-band EQ; FX buses don't.
		if i < 3 && i < len(busLimiters) {
			if v, ok := decodeFloat(data, busLimiters[i]); ok {
				state.Buses[i].Limiter = rangeToCC(v, limiterMin, limiterMax)
				count++
			}
		}
		if i < 3 {
			busBlock := busBlockStart + (busSources[i]-10)*busBlockStride
			for band := range state.Buses[i].EQFrequency {
				if hz, ok := decodeEQFrequency(unpacked, busBlock+busEQFreqOffset+2*band); ok {
					state.Buses[i].EQFrequency[band] = hz
					count++
				}
			}
			eqTables := [][]floatParam{
				nineBand62Hz, nineBand125Hz, nineBand250Hz,
				nineBand500Hz, nineBand1Khz, nineBand2Khz,
				nineBand4Khz, nineBand8Khz, nineBand16Khz,
			}
			for band, table := range eqTables {
				if i >= len(table) {
					continue
				}
				if v, ok := decodeFloat(data, table[i]); ok {
					state.Buses[i].EQ[band] = rangeToCC(v, eqMin, eqMax)
					count++
				}
			}
		}
	}

	for i := 0; i < 2 && i < len(fxSysex); i++ {
		layout := fxSysex[i]
		if layout.presetOff < len(data) {
			presetRaw := data[layout.presetOff]
			if presetRaw > 0 && presetRaw <= 16 {
				state.FX[i].Preset = int(presetRaw - 1)
				count++
			}
		}
		if layout.param1Off < len(data) {
			state.FX[i].Param1 = clampInt(int(data[layout.param1Off]), 0, 100)
			count++
		}
		if layout.param2Off < len(data) {
			state.FX[i].Param2 = clampInt(int(data[layout.param2Off]), 0, 127)
			count++
		}
	}

	state.Clamp()
	return &SyncResult{State: state, ParameterCount: count, DumpSize: len(data)}, nil
}
