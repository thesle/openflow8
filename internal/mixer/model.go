// SPDX-License-Identifier: GPL-3.0-only

package mixer

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	ChannelCount  = 7
	BusCount      = 5
	SnapshotCount = 15
)

var ChannelNames = [ChannelCount]string{"Ch 1", "Ch 2", "Ch 3", "Ch 4", "Ch 5/6", "Ch 7/8", "USB/BT"}
var BusNames = [BusCount]string{"Main", "Mon 1", "Mon 2", "FX 1", "FX 2"}
var EQBandNames = [4]string{"Low", "Low Mid", "Hi Mid", "High"}
var SendNames = [4]string{"Mon 1", "Mon 2", "FX 1", "FX 2"}
var NineBandNames = [9]string{"62", "125", "250", "500", "1k", "2k", "4k", "8k", "16k"}
var DefaultChannelEQFrequencies = [4]int{100, 500, 2000, 12000}
var DefaultBusEQFrequencies = [9]int{63, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

type Channel struct {
	Name        string `json:"name,omitempty"`
	CustomName  string `json:"custom_name,omitempty"`
	Level       int    `json:"level"`
	Gain        int    `json:"gain"`
	Balance     int    `json:"balance"`
	LowCut      int    `json:"low_cut"`
	Compressor  int    `json:"compressor"`
	Mute        bool   `json:"mute"`
	Solo        bool   `json:"solo"`
	Phantom     bool   `json:"phantom"`
	EQ          [4]int `json:"eq"`
	EQFrequency [4]int `json:"eq_frequency,omitempty"`
	Sends       [4]int `json:"sends"`
}

type Bus struct {
	CustomName  string `json:"custom_name,omitempty"`
	Level       int    `json:"level"`
	Balance     int    `json:"balance"`
	Limiter     int    `json:"limiter"`
	EQ          [9]int `json:"eq"`
	EQFrequency [9]int `json:"eq_frequency,omitempty"`
}

type FXSlot struct {
	Preset int `json:"preset"`
	Param1 int `json:"param1"`
	Param2 int `json:"param2"`
}

type State struct {
	Channels    [ChannelCount]Channel `json:"channels"`
	Buses       [BusCount]Bus         `json:"buses"`
	FX          [2]FXSlot             `json:"fx"`
	FXMuted     bool                  `json:"fx_muted"`
	PhonesLevel int                   `json:"phones_level"`
}

func DefaultState() *State {
	s := &State{PhonesLevel: 96}
	for i := range s.Channels {
		s.Channels[i] = Channel{
			Level:   64,
			Gain:    32,
			Balance: 64,
			LowCut:  0,
		}
		for band := range s.Channels[i].EQ {
			s.Channels[i].EQ[band] = 64
			s.Channels[i].EQFrequency[band] = DefaultChannelEQFrequencies[band]
		}
	}
	for i := range s.Buses {
		s.Buses[i] = Bus{Level: 96, Balance: 64, Limiter: 127}
		for band := range s.Buses[i].EQ {
			s.Buses[i].EQ[band] = 64
			s.Buses[i].EQFrequency[band] = DefaultBusEQFrequencies[band]
		}
	}
	for i := range s.FX {
		s.FX[i] = FXSlot{Preset: 0, Param1: 50, Param2: 0}
	}
	return s
}

func configPath(filename string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "openflow8", filename), nil
}

func legacyConfigPath(filename string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "flow8-mixer", filename), nil
}

func readConfigFile(filename string) ([]byte, error) {
	path, err := configPath(filename)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if !os.IsNotExist(err) {
		return data, err
	}
	legacy, legacyErr := legacyConfigPath(filename)
	if legacyErr != nil {
		return nil, err
	}
	return os.ReadFile(legacy)
}

func StatePath() (string, error) {
	return configPath("state.json")
}

func LoadState() (*State, error) {
	data, err := readConfigFile("state.json")
	if err != nil {
		return DefaultState(), err
	}
	s := DefaultState()
	if err := json.Unmarshal(data, s); err != nil {
		return DefaultState(), err
	}
	s.Clamp()
	return s, nil
}

func (s *State) Save() error {
	path, err := StatePath()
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

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *State) Clamp() {
	for i := range s.Channels {
		c := &s.Channels[i]
		c.Level = clampInt(c.Level, 0, 127)
		c.Gain = clampInt(c.Gain, 0, 127)
		c.Balance = clampInt(c.Balance, 0, 127)
		c.LowCut = clampInt(c.LowCut, 0, 127)
		c.Compressor = clampInt(c.Compressor, 0, 100)
		for j := range c.EQ {
			c.EQ[j] = clampInt(c.EQ[j], 0, 127)
		}
		for j := range c.EQFrequency {
			if c.EQFrequency[j] != 0 {
				c.EQFrequency[j] = clampInt(c.EQFrequency[j], 20, 20000)
			}
		}
		for j := range c.Sends {
			c.Sends[j] = clampInt(c.Sends[j], 0, 127)
		}
	}
	for i := range s.Buses {
		b := &s.Buses[i]
		b.Level = clampInt(b.Level, 0, 127)
		b.Balance = clampInt(b.Balance, 0, 127)
		b.Limiter = clampInt(b.Limiter, 0, 127)
		for j := range b.EQ {
			b.EQ[j] = clampInt(b.EQ[j], 0, 127)
		}
		for j := range b.EQFrequency {
			if b.EQFrequency[j] != 0 {
				b.EQFrequency[j] = clampInt(b.EQFrequency[j], 20, 20000)
			}
		}
	}
	for i := range s.FX {
		s.FX[i].Preset = clampInt(s.FX[i].Preset, 0, 15)
		s.FX[i].Param1 = clampInt(s.FX[i].Param1, 0, 100)
		s.FX[i].Param2 = clampInt(s.FX[i].Param2, 0, 1)
	}
	s.PhonesLevel = clampInt(s.PhonesLevel, 0, 127)
}

func LevelDB(cc int) float64 {
	if cc <= 0 {
		return math.Inf(-1)
	}
	return -70 + float64(cc-1)*80/126
}

func FormatLevel(cc int) string {
	if cc <= 0 {
		return "OFF"
	}
	db := LevelDB(cc)
	if db > -0.3 && db < 0.3 {
		return "0 dB"
	}
	return fmt.Sprintf("%.1f dB", db)
}

func FormatGain(cc int) string {
	db := -20 + float64(cc)*80/127
	if db > -0.3 && db < 0.3 {
		return "0 dB"
	}
	return fmt.Sprintf("%.1f dB", db)
}

func FormatFrequency(hz int) string {
	if hz <= 0 {
		return "—"
	}
	if hz < 1000 {
		return fmt.Sprintf("%d Hz", hz)
	}
	khz := math.Round(float64(hz)/100) / 10
	return fmt.Sprintf("%g kHz", khz)
}

func EQFrequencyHzToCC(hz int) int {
	if hz <= 0 {
		return 0
	}
	clamped := clampInt(hz, 20, 20000)
	return clampInt(int(math.Round(127*math.Log(float64(clamped)/20)/math.Log(1000))), 0, 127)
}

func FormatEQ(cc int) string {
	db := -15 + float64(cc)*30/127
	if db > -0.3 && db < 0.3 {
		return "0 dB"
	}
	return fmt.Sprintf("%+.1f dB", db)
}

func FormatPan(cc int) string {
	if cc == 64 {
		return "C"
	}
	if cc < 64 {
		return fmt.Sprintf("L%d", 64-cc)
	}
	return fmt.Sprintf("R%d", cc-64)
}

func FormatLowCut(cc int) string {
	return fmt.Sprintf("%d Hz", LowCutHz(cc))
}

func FormatPercent(cc int) string {
	return fmt.Sprintf("%d%%", clampInt(cc, 0, 100))
}

func FormatLimiter(cc int) string {
	db := -30 + float64(cc)*30/127
	if db > -0.3 && db < 0.3 {
		return "0 dB"
	}
	return fmt.Sprintf("%.1f dB", db)
}
