// SPDX-License-Identifier: GPL-3.0-only

package ble

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

const (
	ServiceUUIDString        = "14839ad4-8d7e-415c-9a42-167340cf2339"
	CharacteristicUUIDString = "0034594a-a8e7-4b1a-a6b1-cd5243059a57"
)

var (
	authPacket          = []byte{0x39, 0x01, 0xFD, 0x06, 0x2B, 0x06, 0x39, 0xF1, 0x7F, 0xE7, 0xB7, 0x27, 0x8B, 0x8F, 0x35, 0x5A, 0x49, 0x5C, 0x2A}
	sessionStartPacket  = []byte{0x37, 0x01, 0x38}
	configRequestPacket = []byte{0x07, 0x01, 0x08}
	dumpTriggerPacket   = []byte{0x4B, 0x01, 0x4C}
)

type Progress func(string)

func logf(fn Progress, format string, args ...any) {
	if fn != nil {
		fn(fmt.Sprintf(format, args...))
	}
}

// Connection is an authenticated FLOW 8 BLE application session. Bluetooth is
// only the control channel: dump requests and notifications travel over BLE,
// while complete mixer state dumps are emitted by the mixer over USB MIDI.
type Connection struct {
	device        bluetooth.Device
	char          bluetooth.DeviceCharacteristic
	notifications chan []byte
	done          chan struct{}

	mu     sync.Mutex
	closed bool
}

func (c *Connection) Notifications() <-chan []byte {
	return c.notifications
}

// WriteControl writes one FLOW 8 control packet on the authenticated BLE
// application session. The control endpoint accepts command packets without a
// GATT response, as it does for the dump trigger.
func (c *Connection) WriteControl(packet []byte) error {
	if len(packet) == 0 {
		return fmt.Errorf("empty BLE control packet")
	}
	if _, err := c.char.WriteWithoutResponse(packet); err != nil {
		return fmt.Errorf("write BLE control packet: %w", err)
	}
	return nil
}

func (c *Connection) TriggerDump() error {
	// A write command is enough for the trigger and avoids the FLOW 8's
	// sometimes unreliable GATT write-response behavior for this packet.
	if _, err := c.char.WriteWithoutResponse(dumpTriggerPacket); err != nil {
		return fmt.Errorf("write dump-trigger packet: %w", err)
	}
	return nil
}

func (c *Connection) RequestConfig() error {
	if _, err := c.char.Write(configRequestPacket); err != nil {
		return fmt.Errorf("write config-request packet: %w", err)
	}
	return nil
}

func (c *Connection) Connected() bool {
	if c == nil {
		return false
	}
	connected, err := c.device.Connected()
	return err == nil && connected
}

func (c *Connection) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.mu.Unlock()

	close(c.done)
	_ = c.char.EnableNotifications(nil)
	err := c.device.Disconnect()
	return err
}

func scanForFlow8(ctx context.Context, adapter *bluetooth.Adapter, serviceUUID bluetooth.UUID, progress Progress) (bluetooth.ScanResult, error) {
	logf(progress, "scanning for FLOW 8 BLE control endpoint")
	hitCh := make(chan bluetooth.ScanResult, 1)
	err := adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		name := result.LocalName()
		upper := strings.ToUpper(name)
		matched := strings.Contains(upper, "FLOW") || result.AdvertisementPayload.HasServiceUUID(serviceUUID)
		if !matched {
			return
		}
		select {
		case hitCh <- result:
			_ = adapter.StopScan()
		default:
		}
	})
	if err != nil {
		return bluetooth.ScanResult{}, fmt.Errorf("start BLE scan: %w", err)
	}

	scanTimer := time.NewTimer(12 * time.Second)
	defer scanTimer.Stop()
	select {
	case hit := <-hitCh:
		_ = adapter.StopScan()
		return hit, nil
	case <-scanTimer.C:
		_ = adapter.StopScan()
		return bluetooth.ScanResult{}, fmt.Errorf("FLOW 8 LE not found during BLE scan; enable MENU → BT PAIRING → PAIR APP on the mixer")
	case <-ctx.Done():
		_ = adapter.StopScan()
		return bluetooth.ScanResult{}, ctx.Err()
	}
}

func connectDevice(ctx context.Context, adapter *bluetooth.Adapter, hit bluetooth.ScanResult) (bluetooth.Device, error) {
	connectDone := make(chan struct {
		device bluetooth.Device
		err    error
	}, 1)
	go func() {
		device, err := adapter.Connect(hit.Address, bluetooth.ConnectionParams{})
		connectDone <- struct {
			device bluetooth.Device
			err    error
		}{device: device, err: err}
	}()

	connectTimer := time.NewTimer(15 * time.Second)
	defer connectTimer.Stop()
	select {
	case result := <-connectDone:
		return result.device, result.err
	case <-connectTimer.C:
		return bluetooth.Device{}, fmt.Errorf("BLE connection timed out")
	case <-ctx.Done():
		return bluetooth.Device{}, ctx.Err()
	}
}

// Connect scans for the FLOW 8 control endpoint, connects, authenticates an
// application session, starts notifications, and returns the open connection.
func Connect(ctx context.Context, progress Progress) (*Connection, error) {
	serviceUUID, err := bluetooth.ParseUUID(ServiceUUIDString)
	if err != nil {
		return nil, err
	}
	charUUID, err := bluetooth.ParseUUID(CharacteristicUUIDString)
	if err != nil {
		return nil, err
	}

	adapter := bluetooth.DefaultAdapter
	if err := adapter.Enable(); err != nil {
		return nil, fmt.Errorf("enable Bluetooth adapter: %w", err)
	}

	hit, err := scanForFlow8(ctx, adapter, serviceUUID, progress)
	if err != nil {
		return nil, err
	}

	name := hit.LocalName()
	if name == "" {
		name = hit.Address.String()
	}
	logf(progress, "connecting to %s", name)
	device, err := connectDevice(ctx, adapter, hit)
	if err != nil {
		return nil, fmt.Errorf("connect to FLOW 8 BLE endpoint: %w", err)
	}
	connected := false
	defer func() {
		if !connected {
			_ = device.Disconnect()
		}
	}()

	logf(progress, "discovering FLOW 8 control service")
	services, err := device.DiscoverServices([]bluetooth.UUID{serviceUUID})
	if err != nil || len(services) == 0 {
		return nil, fmt.Errorf("discover FLOW 8 BLE service: %w", err)
	}
	chars, err := services[0].DiscoverCharacteristics([]bluetooth.UUID{charUUID})
	if err != nil || len(chars) == 0 {
		return nil, fmt.Errorf("discover FLOW 8 BLE characteristic: %w", err)
	}
	char := chars[0]

	logf(progress, "authenticating FLOW 8 application session")
	if _, err := char.Write(authPacket); err != nil {
		return nil, fmt.Errorf("write auth packet: %w", err)
	}
	select {
	case <-time.After(300 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if _, err := char.Write(sessionStartPacket); err != nil {
		return nil, fmt.Errorf("write session-start packet: %w", err)
	}
	select {
	case <-time.After(500 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	conn := &Connection{
		device:        device,
		char:          char,
		notifications: make(chan []byte, 64),
		done:          make(chan struct{}),
	}
	if err := conn.char.EnableNotifications(func(value []byte) {
		copyValue := append([]byte(nil), value...)
		select {
		case <-conn.done:
			return
		default:
		}
		select {
		case conn.notifications <- copyValue:
		case <-conn.done:
		default:
		}
	}); err != nil {
		_ = device.Disconnect()
		return nil, fmt.Errorf("enable FLOW 8 BLE notifications: %w", err)
	}

	// Requesting configuration mirrors the known-good handshake and causes the
	// mixer to report snapshot metadata as a notification. The response is left
	// in the notification stream for consumers that care about it.
	_ = conn.RequestConfig()
	connected = true
	logf(progress, "FLOW 8 BLE session connected")
	return conn, nil
}

// TriggerDump is the one-shot compatibility path used by the CLI. Interactive
// use should prefer Connect so the BLE session remains open.
func TriggerDump(ctx context.Context, progress Progress) error {
	conn, err := Connect(ctx, progress)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Give the mixer a short moment to finish session initialization before
	// triggering the dump. This mirrors the timing of the reference client.
	select {
	case <-time.After(700 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := conn.TriggerDump(); err != nil {
		return err
	}
	logf(progress, "dump trigger accepted")
	return nil
}
