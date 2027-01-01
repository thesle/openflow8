// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"math"
	"sort"
)

// faderTable is the FLOW 8's 256-step internal level taper, in dB.
var faderTable = [256]float64{
	-144.0, -88.118, -86.235, -84.353, -82.471, -80.588, -78.706, -76.824,
	-74.941, -73.059, -71.176, -69.294, -67.412, -65.529, -63.647, -61.765,
	-59.961, -59.333, -58.706, -58.078, -57.451, -56.824, -56.196, -55.569,
	-54.941, -54.314, -53.686, -53.059, -52.431, -51.804, -51.176, -50.549,
	-49.922, -49.294, -48.667, -48.039, -47.412, -46.784, -46.157, -45.529,
	-44.902, -44.275, -43.647, -43.02, -42.392, -41.765, -41.137, -40.51,
	-39.882, -39.255, -38.627, -38.0, -37.373, -36.745, -36.118, -35.49,
	-34.863, -34.235, -33.608, -32.98, -32.353, -31.725, -31.098, -30.471,
	-29.922, -29.608, -29.294, -28.98, -28.667, -28.353, -28.039, -27.725,
	-27.412, -27.098, -26.784, -26.471, -26.157, -25.843, -25.529, -25.216,
	-24.902, -24.588, -24.275, -23.961, -23.647, -23.333, -23.02, -22.706,
	-22.392, -22.078, -21.765, -21.451, -21.137, -20.824, -20.51, -20.196,
	-19.882, -19.569, -19.255, -18.941, -18.627, -18.314, -18.0, -17.686,
	-17.373, -17.059, -16.745, -16.431, -16.118, -15.804, -15.49, -15.176,
	-14.863, -14.549, -14.235, -13.922, -13.608, -13.294, -12.98, -12.667,
	-12.353, -12.039, -11.725, -11.412, -11.098, -10.784, -10.471, -10.157,
	-9.922, -9.765, -9.608, -9.451, -9.294, -9.137, -8.98, -8.824,
	-8.667, -8.51, -8.353, -8.196, -8.039, -7.882, -7.725, -7.569,
	-7.412, -7.255, -7.098, -6.941, -6.784, -6.627, -6.471, -6.314,
	-6.157, -6.0, -5.843, -5.686, -5.529, -5.373, -5.216, -5.059,
	-4.902, -4.745, -4.588, -4.431, -4.275, -4.118, -3.961, -3.804,
	-3.647, -3.49, -3.333, -3.176, -3.02, -2.863, -2.706, -2.549,
	-2.392, -2.235, -2.078, -1.922, -1.765, -1.608, -1.451, -1.294,
	-1.137, -0.98, -0.824, -0.667, -0.51, -0.353, -0.196, 0.0,
	0.118, 0.275, 0.431, 0.588, 0.745, 0.902, 1.059, 1.216,
	1.373, 1.529, 1.686, 1.843, 2.0, 2.157, 2.314, 2.471,
	2.627, 2.784, 2.941, 3.098, 3.255, 3.412, 3.569, 3.725,
	3.882, 4.039, 4.196, 4.353, 4.51, 4.667, 4.824, 4.98,
	5.137, 5.294, 5.451, 5.608, 5.765, 5.922, 6.078, 6.235,
	6.392, 6.549, 6.706, 6.863, 7.02, 7.176, 7.333, 7.49,
	7.647, 7.804, 7.961, 8.118, 8.275, 8.431, 8.588, 8.745,
	8.902, 9.059, 9.216, 9.373, 9.529, 9.686, 9.843, 10.0,
}

// FaderIndexForDB returns the nearest FLOW 8 fader-table index for a dB value.
func FaderIndexForDB(db float64) int {
	if db <= faderTable[0] {
		return 0
	}
	best := 0
	bestDistance := math.Abs(db - faderTable[0])
	for i := 1; i < len(faderTable); i++ {
		distance := math.Abs(db - faderTable[i])
		if distance < bestDistance {
			best = i
			bestDistance = distance
		}
	}
	return best
}

// FaderPositionForDB converts dB to a normalized mixer-fader position using
// the FLOW 8 taper. Position zero is the bottom/off end and one is +10 dB.
func FaderPositionForDB(db float64) float64 {
	if db <= faderTable[0] {
		return 0
	}
	if db >= faderTable[len(faderTable)-1] {
		return 1
	}
	upper := sort.Search(len(faderTable), func(i int) bool { return faderTable[i] >= db })
	if upper <= 0 {
		return 0
	}
	if faderTable[upper] == db {
		return float64(upper) / float64(len(faderTable)-1)
	}
	lower := upper - 1
	span := faderTable[upper] - faderTable[lower]
	fraction := 0.0
	if span != 0 {
		fraction = (db - faderTable[lower]) / span
	}
	return (float64(lower) + fraction) / float64(len(faderTable)-1)
}

// FaderDBForPosition converts a normalized mixer-fader position back to dB
// using the FLOW 8 taper.
func FaderDBForPosition(position float64) float64 {
	if position <= 0 {
		return faderTable[0]
	}
	if position >= 1 {
		return faderTable[len(faderTable)-1]
	}
	scaled := position * float64(len(faderTable)-1)
	lower := int(math.Floor(scaled))
	if lower >= len(faderTable)-1 {
		return faderTable[len(faderTable)-1]
	}
	fraction := scaled - float64(lower)
	return faderTable[lower] + (faderTable[lower+1]-faderTable[lower])*fraction
}

// LevelPosition converts a MIDI-style level CC to its position on the
// console-shaped FLOW 8 fader taper.
func LevelPosition(cc int) float32 {
	if cc <= 0 {
		return 0
	}
	return float32(FaderPositionForDB(LevelDB(cc)))
}

// LevelCCForPosition converts a position on the console-shaped FLOW 8 fader
// taper back to the nearest MIDI-style level CC. The bottom of the throw is
// reserved for OFF; the documented MIDI CC range itself remains unchanged.
func LevelCCForPosition(position float32) int {
	if position <= 0 {
		return 0
	}
	db := FaderDBForPosition(float64(position))
	if db < levelDBMin {
		db = levelDBMin
	}
	cc := 1 + (db-levelDBMin)/(levelDBMax-levelDBMin)*126
	return clampInt(int(math.Round(cc)), 0, 127)
}
