// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPresetStoreRoundTrip(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)

	store := &PresetStore{}
	state := *DefaultState()
	state.Channels[0].Level = 91
	state.Channels[2].EQ[1] = 77
	state.Channels[0].EQFrequency[1] = 440
	state.Buses[0].EQFrequency[2] = 750
	state.Buses[0].Level = 100
	state.FX[1].Preset = 5
	state.PhonesLevel = 88
	savedAt := time.Date(2026, 4, 2, 12, 30, 0, 0, time.UTC)
	if err := store.Set(2, "Rehearsal", state, savedAt); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(config, "openflow8", "presets.json")); err != nil {
		t.Fatalf("presets.json not written: %v", err)
	}
	loaded, err := LoadPresets()
	if err != nil {
		t.Fatal(err)
	}
	preset := loaded.Presets[2]
	if !preset.Used() {
		t.Fatal("preset is not marked used after round trip")
	}
	if preset.Name != "Rehearsal" {
		t.Fatalf("preset name = %q, want Rehearsal", preset.Name)
	}
	if preset.State.Channels[0].Level != 91 || preset.State.Channels[2].EQ[1] != 77 || preset.State.Buses[0].Level != 100 {
		t.Fatalf("preset state did not round trip: %+v", preset.State)
	}
	if preset.State.Channels[0].EQFrequency[1] != 440 || preset.State.Buses[0].EQFrequency[2] != 750 {
		t.Fatalf("preset EQ frequencies did not round trip: %+v", preset.State)
	}
	if preset.State.FX[1].Preset != 5 || preset.State.PhonesLevel != 88 {
		t.Fatalf("preset FX/phones state did not round trip: %+v", preset.State)
	}
}

func TestPresetStoreDeleteRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	store := &PresetStore{}
	now := time.Now()
	if err := store.Set(0, "Keep", *DefaultState(), now); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(1, "Delete me", *DefaultState(), now); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(1); err != nil {
		t.Fatal(err)
	}
	if store.Presets[1].Used() {
		t.Fatal("deleted preset is still marked used in memory")
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPresets()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Presets[0].Used() || loaded.Presets[0].Name != "Keep" {
		t.Fatalf("remaining preset = %+v, want Keep", loaded.Presets[0])
	}
	if loaded.Presets[1].Used() {
		t.Fatalf("deleted preset round-tripped as used: %+v", loaded.Presets[1])
	}
}

func TestPresetStoreNamesEmptyAndOverwrite(t *testing.T) {
	store := &PresetStore{}
	now := time.Now()
	if err := store.Set(0, "", *DefaultState(), now); err != nil {
		t.Fatal(err)
	}
	if got := store.Presets[0].Name; got != "Preset 1" {
		t.Fatalf("empty preset name = %q, want Preset 1", got)
	}
	if err := store.Set(0, "  ", *DefaultState(), now); err != nil {
		t.Fatal(err)
	}
	if got := store.Presets[0].Name; got != "Preset 1" {
		t.Fatalf("blank overwrite name = %q, want existing Preset 1", got)
	}
	if err := store.Set(0, "Live", *DefaultState(), now); err != nil {
		t.Fatal(err)
	}
	if got := store.Presets[0].Name; got != "Live" {
		t.Fatalf("overwrite name = %q, want Live", got)
	}
}

func TestApplyPresetPreservesPhantomAndHardwareNames(t *testing.T) {
	live := DefaultState()
	live.Channels[0].Name = "Hardware Vocal"
	live.Channels[0].Phantom = true
	live.Channels[0].CustomName = "Old custom"
	live.Channels[0].Level = 20

	preset := DefaultState()
	preset.Channels[0].Name = "Stale hardware name"
	preset.Channels[0].Phantom = false
	preset.Channels[0].CustomName = "Vocal"
	preset.Channels[0].Level = 96
	preset.Buses[0].Level = 101

	ApplyPreset(live, preset)
	if !live.Channels[0].Phantom {
		t.Fatal("preset recall changed phantom power state")
	}
	if live.Channels[0].Name != "Hardware Vocal" {
		t.Fatalf("hardware name = %q, want live hardware name", live.Channels[0].Name)
	}
	if live.Channels[0].CustomName != "Vocal" {
		t.Fatalf("custom name = %q, want Vocal", live.Channels[0].CustomName)
	}
	if live.Channels[0].Level != 96 || live.Buses[0].Level != 101 {
		t.Fatalf("recallable levels not applied: %+v", live)
	}
}

func TestApplyPresetPreservesLiveFrequencyWhenLegacyPresetOmitsIt(t *testing.T) {
	live := DefaultState()
	live.Channels[0].EQFrequency[0] = 140
	live.Buses[0].EQFrequency[0] = 70
	preset := DefaultState()
	preset.Channels[0].EQFrequency[0] = 0
	preset.Buses[0].EQFrequency[0] = 0
	preset.Channels[0].EQFrequency[1] = 450

	ApplyPreset(live, preset)
	if got := live.Channels[0].EQFrequency[0]; got != 140 {
		t.Fatalf("legacy channel frequency = %d, want live 140", got)
	}
	if got := live.Buses[0].EQFrequency[0]; got != 70 {
		t.Fatalf("legacy bus frequency = %d, want live 70", got)
	}
	if got := live.Channels[0].EQFrequency[1]; got != 450 {
		t.Fatalf("known channel frequency = %d, want preset 450", got)
	}
}
