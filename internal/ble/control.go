// SPDX-License-Identifier: GPL-3.0-only

package ble

import "github.com/thesle/openflow8/internal/mixer"

func packetChecksum(data []byte) byte {
	sum := 0
	for _, b := range data {
		sum += int(b)
	}
	return byte(sum)
}

func controlPacket(packetType byte, payload ...byte) []byte {
	packet := append([]byte{packetType, 0x01}, payload...)
	return append(packet, packetChecksum(packet))
}

// LevelPacket encodes the FLOW 8 matrix-level BLE command. Source and
// destination use the mixer's internal channel IDs; 9/9 is headphone level.
func LevelPacket(source, destination int, db float64) []byte {
	return controlPacket(0x06, byte(source), byte(destination), byte(mixer.FaderIndexForDB(db)))
}
