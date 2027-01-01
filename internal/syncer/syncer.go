// SPDX-License-Identifier: GPL-3.0-only

package syncer

import (
	"context"
	"fmt"
	"time"

	flowble "github.com/thesle/openflow8/internal/ble"
	"github.com/thesle/openflow8/internal/midi"
	"github.com/thesle/openflow8/internal/mixer"
)

type Result struct {
	State          *mixer.State
	ParameterCount int
	DumpSize       int
	Raw            []byte
}

// Once listens on the FLOW 8 USB MIDI input, starts a BLE application session,
// triggers the mixer's state dump, and applies the first valid SysEx dump that
// arrives. It is intentionally one-shot: Bluetooth is only the control channel
// used to make the mixer emit state over USB MIDI.
func Once(ctx context.Context, base *mixer.State, midiPath string, progress flowble.Progress) (*Result, error) {
	var client, port int
	if _, err := fmt.Sscanf(midiPath, "seq:%d:%d", &client, &port); err != nil {
		return nil, fmt.Errorf("state sync requires ALSA sequencer MIDI (got %q)", midiPath)
	}

	events := make(chan []byte, 8)
	receiver, err := midi.ListenSeqSysEx(client, port, events)
	if err != nil {
		return nil, fmt.Errorf("open FLOW 8 MIDI input: %w", err)
	}
	defer receiver.Close()

	// Discard any stale or externally triggered dump fragments before arming
	// the listener for this synchronization request.
	for {
		select {
		case <-events:
		default:
			goto drained
		}
	}
drained:

	bleDone := make(chan error, 1)
	go func() {
		bleDone <- flowble.TriggerDump(ctx, progress)
	}()

	deadline := time.NewTimer(20 * time.Second)
	defer deadline.Stop()
	var bleErr error
	bleFinished := false

	for {
		select {
		case msg := <-events:
			if err := mixer.ValidateSysExDump(msg); err != nil {
				continue
			}
			parsed, err := mixer.ApplySysExDump(base, msg)
			if err != nil {
				return nil, err
			}
			return &Result{
				State:          parsed.State,
				ParameterCount: parsed.ParameterCount,
				DumpSize:       parsed.DumpSize,
				Raw:            append([]byte(nil), msg...),
			}, nil
		case err := <-bleDone:
			bleFinished = true
			bleErr = err
			bleDone = nil
			if err != nil {
				return nil, err
			}
		case <-deadline.C:
			if bleFinished && bleErr != nil {
				return nil, bleErr
			}
			return nil, fmt.Errorf("timed out waiting for FLOW 8 SysEx state dump")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
