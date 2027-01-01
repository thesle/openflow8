// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const PresetCount = 15

type Preset struct {
	Name    string    `json:"name"`
	SavedAt time.Time `json:"saved_at"`
	State   State     `json:"state"`
}

func (p Preset) Used() bool {
	return !p.SavedAt.IsZero()
}

type PresetStore struct {
	Presets [PresetCount]Preset `json:"presets"`
}

func PresetsPath() (string, error) {
	return configPath("presets.json")
}

func LoadPresets() (*PresetStore, error) {
	store := &PresetStore{}
	data, err := readConfigFile("presets.json")
	if err != nil {
		return store, err
	}
	if err := json.Unmarshal(data, store); err != nil {
		return &PresetStore{}, err
	}
	for i := range store.Presets {
		store.Presets[i].State.Clamp()
	}
	return store, nil
}

func (s *PresetStore) Save() error {
	path, err := PresetsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func cleanPresetName(name string) string {
	name = strings.TrimSpace(name)
	const maxLen = 40
	if utf8.RuneCountInString(name) <= maxLen {
		return name
	}
	runes := []rune(name)
	return string(runes[:maxLen])
}

func (s *PresetStore) Set(slot int, name string, state State, now time.Time) error {
	if slot < 0 || slot >= PresetCount {
		return fmt.Errorf("preset slot %d out of range", slot+1)
	}
	name = cleanPresetName(name)
	if name == "" {
		if s.Presets[slot].Used() {
			name = s.Presets[slot].Name
		} else {
			name = fmt.Sprintf("Preset %d", slot+1)
		}
	}
	state.Clamp()
	s.Presets[slot] = Preset{Name: name, SavedAt: now, State: state}
	return nil
}

func (s *PresetStore) Delete(slot int) error {
	if slot < 0 || slot >= PresetCount {
		return fmt.Errorf("preset slot %d out of range", slot+1)
	}
	s.Presets[slot] = Preset{}
	return nil
}

// ApplyPreset copies the recallable mixer state while preserving state that
// must remain authoritative locally. In particular, +48V phantom power is
// never changed by preset recall: silently switching microphone power would be
// unsafe for connected equipment. Hardware-decoded names are also preserved;
// presets carry only the application's custom display names.
func ApplyPreset(live, preset *State) {
	var hardwareNames [ChannelCount]string
	var phantom [ChannelCount]bool
	var channelEQFrequencies [ChannelCount][4]int
	var busEQFrequencies [BusCount][9]int
	for i := range live.Channels {
		hardwareNames[i] = live.Channels[i].Name
		phantom[i] = live.Channels[i].Phantom
		channelEQFrequencies[i] = live.Channels[i].EQFrequency
	}
	for i := range live.Buses {
		busEQFrequencies[i] = live.Buses[i].EQFrequency
	}
	*live = *preset
	for i := range live.Channels {
		live.Channels[i].Name = hardwareNames[i]
		live.Channels[i].Phantom = phantom[i]
		for band, hz := range live.Channels[i].EQFrequency {
			if hz == 0 {
				live.Channels[i].EQFrequency[band] = channelEQFrequencies[i][band]
			}
		}
	}
	for i := range live.Buses {
		for band, hz := range live.Buses[i].EQFrequency {
			if hz == 0 {
				live.Buses[i].EQFrequency[band] = busEQFrequencies[i][band]
			}
		}
	}
	live.Clamp()
}
