// SPDX-License-Identifier: GPL-3.0-only

package syncer

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	flowble "github.com/thesle/openflow8/internal/ble"
	"github.com/thesle/openflow8/internal/midi"
	"github.com/thesle/openflow8/internal/mixer"
)

type EventKind int

const (
	EventBLEStatus EventKind = iota
	EventState
	EventError
	EventSnapshotNames
)

type BLEState string

const (
	BLEOff          BLEState = "off"
	BLEScanning     BLEState = "scanning"
	BLEConnected    BLEState = "connected"
	BLEDisconnected BLEState = "disconnected"
)

type Event struct {
	Kind           EventKind
	BLEState       BLEState
	Message        string
	State          *mixer.State
	ParameterCount int
	DumpSize       int
	SnapshotNames  []string
}

// Manager owns the long-lived synchronization side of the application. It
// keeps an authenticated BLE session open, listens permanently for USB MIDI
// SysEx state dumps, and requests a fresh dump shortly after the mixer reports
// parameter changes over BLE. Bursty fader movements are coalesced so the UI
// follows the hardware in near real time except for a low-rate fallback resync.
type Manager struct {
	ctx    context.Context
	cancel context.CancelFunc

	events       chan Event
	inputEvents  chan []byte
	syncRequests chan struct{}
	enabledCh    chan bool
	retryCh      chan struct{}

	receiver interface{ Close() error }
	inputErr error
	debug    bool

	stateMu sync.Mutex
	state   mixer.State

	connMu sync.Mutex
	conn   *flowble.Connection

	phonesMu      sync.Mutex
	phonesPending bool
	phonesDB      float64

	done chan struct{}
}

func NewManager(base *mixer.State, midiPath string) (*Manager, error) {
	var client, port int
	if _, err := fmt.Sscanf(midiPath, "seq:%d:%d", &client, &port); err != nil {
		return nil, fmt.Errorf("state sync requires ALSA sequencer MIDI (got %q)", midiPath)
	}

	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		ctx:          ctx,
		cancel:       cancel,
		events:       make(chan Event, 32),
		inputEvents:  make(chan []byte, 8),
		syncRequests: make(chan struct{}, 4),
		enabledCh:    make(chan bool, 2),
		retryCh:      make(chan struct{}, 2),
		state:        *base,
		done:         make(chan struct{}),
		debug:        os.Getenv("OPENFLOW8_DEBUG") != "" || os.Getenv("FLOW8_DEBUG") != "",
	}

	receiver, err := midi.ListenSeqSysEx(client, port, m.inputEvents)
	if err != nil {
		m.inputErr = fmt.Errorf("open FLOW 8 MIDI input: %w", err)
	} else {
		m.receiver = receiver
		go m.processInput()
	}
	go m.run()
	return m, m.inputErr
}

func (m *Manager) Events() <-chan Event { return m.events }

func (m *Manager) Done() <-chan struct{} { return m.done }

func (m *Manager) debugf(format string, args ...any) {
	if m.debug {
		log.Printf("syncer: "+format, args...)
	}
}

// SetPhonesLevelDB queues the headphone matrix level for transmission over
// the active BLE session. Only the latest value is kept, so rapid knob/fader
// movement is coalesced into one write about every UI frame tick.
func (m *Manager) SetPhonesLevelDB(db float64) bool {
	m.connMu.Lock()
	connected := m.conn != nil
	m.connMu.Unlock()
	if !connected {
		return false
	}
	m.phonesMu.Lock()
	m.phonesDB = db
	m.phonesPending = true
	m.phonesMu.Unlock()
	return true
}

func (m *Manager) takePendingPhonesLevel() (float64, bool) {
	m.phonesMu.Lock()
	defer m.phonesMu.Unlock()
	if !m.phonesPending {
		return 0, false
	}
	m.phonesPending = false
	return m.phonesDB, true
}

func (m *Manager) RequestSync() {
	select {
	case m.syncRequests <- struct{}{}:
	default:
	}
}

func (m *Manager) SetBluetoothEnabled(enabled bool) {
	select {
	case m.enabledCh <- enabled:
	default:
	}
	if enabled {
		select {
		case m.retryCh <- struct{}{}:
		default:
		}
	}
}

func (m *Manager) Close() {
	m.cancel()
	if m.receiver != nil {
		_ = m.receiver.Close()
	}
	m.connMu.Lock()
	conn := m.conn
	m.connMu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	select {
	case <-m.done:
	case <-time.After(2 * time.Second):
	}
}

func (m *Manager) emit(ev Event) bool {
	select {
	case m.events <- ev:
		return true
	case <-m.ctx.Done():
		return false
	default:
		// Status messages are advisory; never let a busy UI block the BLE or
		// MIDI worker. State events are frequent enough that dropping an older
		// one is harmless because the next dump contains complete state.
		select {
		case <-m.events:
		default:
		}
		select {
		case m.events <- ev:
			return true
		default:
			return false
		}
	}
}

func (m *Manager) emitBLE(state BLEState, format string, args ...any) {
	m.emit(Event{Kind: EventBLEStatus, BLEState: state, Message: fmt.Sprintf(format, args...)})
}

func (m *Manager) processInput() {
	for {
		select {
		case msg := <-m.inputEvents:
			m.debugf("MIDI SysEx message len=%d", len(msg))
			if err := mixer.ValidateSysExDump(msg); err != nil {
				m.debugf("discard invalid SysEx: %v", err)
				continue
			}
			m.stateMu.Lock()
			base := m.state
			parsed, err := mixer.ApplySysExDump(&base, msg)
			if err == nil {
				m.state = *parsed.State
				m.debugf("applied SysEx dump: %d parameters", parsed.ParameterCount)
			}
			m.stateMu.Unlock()
			if err != nil {
				m.emit(Event{Kind: EventError, Message: err.Error()})
				continue
			}
			m.emit(Event{
				Kind:           EventState,
				State:          parsed.State,
				ParameterCount: parsed.ParameterCount,
				DumpSize:       parsed.DumpSize,
			})
		case <-m.ctx.Done():
			return
		}
	}
}

func (m *Manager) setConn(conn *flowble.Connection) {
	m.connMu.Lock()
	m.conn = conn
	m.connMu.Unlock()
}

func (m *Manager) run() {
	defer close(m.done)
	enabled := true

	for {
		if m.ctx.Err() != nil {
			return
		}
		if !enabled {
			m.emitBLE(BLEOff, "Bluetooth sync off")
			select {
			case enabled = <-m.enabledCh:
				continue
			case <-m.ctx.Done():
				return
			}
		}

		if m.inputErr != nil {
			m.emitBLE(BLEDisconnected, "MIDI input unavailable: %v", m.inputErr)
		} else {
			m.emitBLE(BLEScanning, "scanning; enable MENU → BT PAIRING → PAIR APP if needed")
		}
		conn, err := flowble.Connect(m.ctx, func(msg string) {
			// The underlying handshake can produce several messages in quick
			// succession. Keep the detailed text for the footer but use stable
			// high-level states for the header indicator.
			state := BLEScanning
			if strings.Contains(msg, "session connected") {
				state = BLEConnected
			}
			m.emitBLE(state, "%s", msg)
		})
		if err != nil {
			if m.ctx.Err() != nil {
				return
			}
			m.emitBLE(BLEDisconnected, "%v", err)
			if !m.waitRetry(&enabled, 12*time.Second) {
				return
			}
			continue
		}

		select {
		case enabled = <-m.enabledCh:
		default:
		}
		if !enabled {
			_ = conn.Close()
			continue
		}

		m.setConn(conn)
		m.emitBLE(BLEConnected, "connected; realtime mixer sync active")
		lost := m.sessionLoop(conn, &enabled)
		m.setConn(nil)
		_ = conn.Close()
		if m.ctx.Err() != nil {
			return
		}
		if !lost {
			continue
		}
		m.emitBLE(BLEDisconnected, "Bluetooth disconnected; reconnecting")
		if !m.waitRetry(&enabled, 3*time.Second) {
			return
		}
	}
}

// waitRetry waits for a reconnect backoff. It returns false when the manager
// is shutting down. Enabling Bluetooth or pressing Connect interrupts the
// backoff immediately.
func (m *Manager) waitRetry(enabled *bool, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	for {
		select {
		case *enabled = <-m.enabledCh:
			if *enabled {
				return true
			}
		case <-m.retryCh:
			return true
		case <-timer.C:
			return true
		case <-m.ctx.Done():
			return false
		}
	}
}

// sessionLoop returns true when the BLE device disconnected unexpectedly and
// false when the user disabled Bluetooth or the manager is shutting down.
func (m *Manager) sessionLoop(conn *flowble.Connection, enabled *bool) bool {
	notifications := conn.Notifications()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	now := time.Now()
	pendingDump := now.Add(700 * time.Millisecond)
	periodicDump := now.Add(30 * time.Second)
	var lastTrigger time.Time

	triggerDue := func(due time.Time) {
		if pendingDump.IsZero() || due.Before(pendingDump) {
			pendingDump = due
		}
	}

	for {
		select {
		case n := <-notifications:
			if len(n) == 0 {
				continue
			}
			m.debugf("BLE notification len=%d hex=% x", len(n), n)
			// Parameter notifications use small packet types. Level-like controls
			// have been observed as 0x06, while channel-processing controls such
			// as low-cut use 0x04; the reverse-engineered protocol documentation is
			// incomplete here, so accept the small control-notification range rather
			// than only the one type currently documented. Session, identity, dump,
			// metering, query, and snapshot packets all use much larger type bytes.
			if n[0] >= 0x03 && n[0] <= 0x06 {
				// Values arrive in bursts while a control is moving, so request the
				// complete state only after the burst settles. This keeps latency
				// below about half a second in typical use without issuing a dump
				// for every intermediate value.
				pendingDump = time.Now().Add(350 * time.Millisecond)
				m.debugf("parameter change notification type=0x%02x; dump due in 350ms", n[0])
				continue
			}
			if n[0] == 0x27 {
				if names := parseSnapshotNames(n); len(names) != 0 {
					m.emit(Event{Kind: EventSnapshotNames, SnapshotNames: names})
				}
			}
		case <-m.syncRequests:
			triggerDue(time.Now())
		case en := <-m.enabledCh:
			*enabled = en
			if !*enabled {
				return false
			}
		case <-ticker.C:
			now := time.Now()
			if !conn.Connected() {
				return true
			}
			if db, ok := m.takePendingPhonesLevel(); ok {
				packet := flowble.LevelPacket(9, 9, db)
				m.debugf("writing phones level %.1f dB packet % x", db, packet)
				if err := conn.WriteControl(packet); err != nil {
					m.emit(Event{Kind: EventError, Message: "BLE phones-level write failed: " + err.Error()})
					return true
				}
				triggerDue(now.Add(250 * time.Millisecond))
			}
			if now.After(periodicDump) {
				triggerDue(now)
			}
			if pendingDump.IsZero() || now.Before(pendingDump) {
				continue
			}
			if since := now.Sub(lastTrigger); since < 1100*time.Millisecond {
				pendingDump = lastTrigger.Add(1100 * time.Millisecond)
				continue
			}
			m.debugf("triggering state dump")
			if err := conn.TriggerDump(); err != nil {
				m.emit(Event{Kind: EventError, Message: "BLE dump trigger failed: " + err.Error()})
				return true
			}
			lastTrigger = now
			pendingDump = time.Time{}
			periodicDump = now.Add(30 * time.Second)
		case <-m.ctx.Done():
			return false
		}
	}
}

func parseSnapshotNames(data []byte) []string {
	if len(data) < 3 || data[0] != 0x27 {
		return nil
	}
	payload := data[2 : len(data)-1]
	names := make([]string, 0, mixer.SnapshotCount)
	for pos := 0; pos < len(payload) && len(names) < mixer.SnapshotCount; {
		length := int(payload[pos])
		pos++
		name := ""
		if length != 0 {
			if pos+length > len(payload) {
				break
			}
			if utf8.Valid(payload[pos : pos+length]) {
				name = strings.TrimSpace(string(payload[pos : pos+length]))
			}
			pos += length
		}
		names = append(names, name)
	}
	return names
}
