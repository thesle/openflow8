// SPDX-License-Identifier: GPL-3.0-only

package midi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDevicePath(t *testing.T) {
	tests := map[string]string{
		"hw:4,0,0":          "/dev/snd/midiC4D0",
		"hw:2,1,0":          "/dev/snd/midiC2D1",
		"/dev/snd/midiC4D0": "/dev/snd/midiC4D0",
	}
	for input, want := range tests {
		got, err := devicePath(input)
		if err != nil {
			t.Fatalf("devicePath(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("devicePath(%q) = %q, want %q", input, got, want)
		}
	}
	if _, err := devicePath("bogus"); err == nil {
		t.Fatal("devicePath(bogus) succeeded, want error")
	}
}

func TestSendCCWritesRawMIDIMessage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "midi")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SendCC(7, 7, 85); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xB7, 0x07, 0x55}
	if string(data) != string(want) {
		t.Fatalf("written bytes = % X, want % X", data, want)
	}
}

func TestSendProgramChangeWritesRawMIDIMessage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "midi")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SendProgramChange(15, 16); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xCF, 0x10}
	if string(data) != string(want) {
		t.Fatalf("written bytes = % X, want % X", data, want)
	}
}

func TestParseSeqClients(t *testing.T) {
	data := `Client info
  cur  clients : 2
Client   0 : "System" [Kernel Legacy]
  Port   0 : "Timer" (Rwe-) [In/Out]
Client  32 : "FLOW 8" [Kernel Legacy]
  Port   0 : "FLOW 8 MIDI 1" (RWeX) [In/Out]
`
	got, ok := parseSeqClients(data)
	if !ok {
		t.Fatal("parseSeqClients did not find FLOW 8")
	}
	if got != "seq:32:0" {
		t.Fatalf("parseSeqClients = %q, want seq:32:0", got)
	}
}
