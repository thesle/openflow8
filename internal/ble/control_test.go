// SPDX-License-Identifier: GPL-3.0-only

package ble

import "testing"

func TestLevelPacketEncodesPhonesMatrixCommand(t *testing.T) {
	packet := LevelPacket(9, 9, -10)
	want := []byte{0x06, 0x01, 0x09, 0x09, 0x80, 0x99}
	if len(packet) != len(want) {
		t.Fatalf("packet length = %d, want %d", len(packet), len(want))
	}
	for i := range want {
		if packet[i] != want[i] {
			t.Fatalf("packet[%d] = 0x%02x, want 0x%02x (packet % x)", i, packet[i], want[i], packet)
		}
	}
}

func TestLevelPacketClampsToFaderTableEndpoints(t *testing.T) {
	low := LevelPacket(9, 9, -200)
	if low[4] != 0 {
		t.Fatalf("low endpoint index = %d, want 0", low[4])
	}
	high := LevelPacket(9, 9, 20)
	if high[4] != 255 {
		t.Fatalf("high endpoint index = %d, want 255", high[4])
	}
}
