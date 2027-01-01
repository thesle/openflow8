// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFormatLevel(t *testing.T) {
	if got := FormatLevel(0); got != "OFF" {
		t.Fatalf("FormatLevel(0) = %q, want OFF", got)
	}
	if got := FormatLevel(1); got != "-70.0 dB" {
		t.Fatalf("FormatLevel(1) = %q, want -70.0 dB", got)
	}
	if got := FormatLevel(111); got != "0 dB" {
		t.Fatalf("FormatLevel(111) = %q, want 0 dB", got)
	}
	if got := FormatLevel(127); got != "10.0 dB" {
		t.Fatalf("FormatLevel(127) = %q, want 10.0 dB", got)
	}
	if got := FormatGain(32); got != "0 dB" {
		t.Fatalf("FormatGain(32) = %q, want 0 dB", got)
	}
}

func TestCenteredFormats(t *testing.T) {
	if got := FormatPan(64); got != "C" {
		t.Fatalf("FormatPan(64) = %q, want C", got)
	}
	if got := FormatEQ(64); got != "0 dB" {
		t.Fatalf("FormatEQ(64) = %q, want 0 dB", got)
	}
	if got := FormatLimiter(127); got != "0 dB" {
		t.Fatalf("FormatLimiter(127) = %q, want 0 dB", got)
	}
}

func TestDefaultStateIsValid(t *testing.T) {
	s := DefaultState()
	s.Clamp()
	if s.Channels[0].Level != 64 {
		t.Fatalf("default channel level = %d, want 64", s.Channels[0].Level)
	}
	if s.Buses[0].Level != 96 {
		t.Fatalf("default bus level = %d, want 96", s.Buses[0].Level)
	}
	for i := range s.Channels {
		for band, v := range s.Channels[i].EQ {
			if v != 64 {
				t.Fatalf("channel %d eq band %d = %d, want 64", i, band, v)
			}
		}
	}
}

func TestLoadStateReadsLegacyConfigLocation(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	state := DefaultState()
	state.Channels[0].Level = 91
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	legacyDir := filepath.Join(config, "flow8-mixer")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "state.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Channels[0].Level != 91 {
		t.Fatalf("legacy channel level = %d, want 91", loaded.Channels[0].Level)
	}
	path, err := StatePath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(config, "openflow8", "state.json")
	if path != want {
		t.Fatalf("StatePath = %q, want new path %q", path, want)
	}
}

func TestFormatFrequency(t *testing.T) {
	cases := map[int]string{
		0:     "—",
		100:   "100 Hz",
		500:   "500 Hz",
		1500:  "1.5 kHz",
		2000:  "2 kHz",
		12000: "12 kHz",
		16000: "16 kHz",
	}
	for hz, want := range cases {
		if got := FormatFrequency(hz); got != want {
			t.Fatalf("FormatFrequency(%d) = %q, want %q", hz, got, want)
		}
	}
}

func TestEQFrequencyHzToCC(t *testing.T) {
	if got := EQFrequencyHzToCC(20); got != 0 {
		t.Fatalf("20 Hz CC = %d, want 0", got)
	}
	if got := EQFrequencyHzToCC(20000); got != 127 {
		t.Fatalf("20 kHz CC = %d, want 127", got)
	}
	if got := EQFrequencyHzToCC(649); got < 63 || got > 65 {
		t.Fatalf("649 Hz CC = %d, want approximately 64", got)
	}
}
