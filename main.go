// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"gioui.org/app"

	flowble "github.com/thesle/openflow8/internal/ble"
	"github.com/thesle/openflow8/internal/midi"
	"github.com/thesle/openflow8/internal/mixer"
	"github.com/thesle/openflow8/internal/syncer"
	"github.com/thesle/openflow8/internal/ui"
)

func main() {
	device := flag.String("device", "", "MIDI device override (seq:client,port, /dev/snd/midiCxDy or hw:card,device)")
	printDevice := flag.Bool("print-device", false, "print the detected FLOW 8 MIDI device and exit")
	mainLevel := flag.Int("send-main-level", -1, "send one Main bus level (0-127) and exit; useful as a hardware smoke test")
	phonesLevel := flag.Int("send-phones-level", -1, "send one headphone output level (0-127) over BLE and exit")
	syncOnce := flag.Bool("sync-once", false, "use BLE to trigger and read one FLOW 8 state dump, then exit")
	dumpFile := flag.String("dump-file", "", "with -sync-once, write the captured raw SysEx dump to this file")
	flag.Parse()

	if *device != "" {
		_ = os.Setenv("OPENFLOW8_MIDI_DEVICE", *device)
	}
	if *printDevice {
		path, err := midi.FindFlow8()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(path)
		return
	}
	if *mainLevel >= 0 {
		if *mainLevel > 127 {
			log.Fatal("send-main-level must be in the range 0-127")
		}
		client, path, err := midi.ConnectFlow8()
		if err != nil {
			log.Fatal(err)
		}
		defer client.Close()
		if err := client.SendCC(7, 7, *mainLevel); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("sent Main level CC value %d to %s\n", *mainLevel, path)
		return
	}

	if *phonesLevel >= 0 {
		if *phonesLevel > 127 {
			log.Fatal("send-phones-level must be in the range 0-127")
		}
		db := mixer.LevelDB(*phonesLevel)
		if *phonesLevel == 0 {
			db = -144
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		conn, err := flowble.Connect(ctx, func(msg string) { log.Printf("ble: %s", msg) })
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		if err := conn.WriteControl(flowble.LevelPacket(9, 9, db)); err != nil {
			_ = conn.Close()
			log.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
		_ = conn.Close()
		fmt.Printf("sent Phones level CC value %d (%.1f dB) over BLE\n", *phonesLevel, db)
		return
	}

	if *syncOnce {
		client, path, err := midi.ConnectFlow8()
		if err != nil {
			log.Fatal(err)
		}
		defer client.Close()
		state, _ := mixer.LoadState()
		result, err := syncer.Once(context.Background(), state, path, func(msg string) {
			log.Printf("ble: %s", msg)
		})
		if err != nil {
			log.Fatal(err)
		}
		if *dumpFile != "" {
			if err := os.WriteFile(*dumpFile, result.Raw, 0o600); err != nil {
				log.Fatal(err)
			}
		}
		fmt.Printf("synced %d parameters from %d-byte dump; Main=%s Phones=%s Mon1=%s Mon2=%s FX1=%s FX2=%s\n",
			result.ParameterCount, result.DumpSize,
			mixer.FormatLevel(result.State.Buses[0].Level),
			mixer.FormatLevel(result.State.PhonesLevel),
			mixer.FormatLevel(result.State.Buses[1].Level),
			mixer.FormatLevel(result.State.Buses[2].Level),
			mixer.FormatLevel(result.State.Buses[3].Level),
			mixer.FormatLevel(result.State.Buses[4].Level),
		)
		return
	}

	state, stateErr := mixer.LoadState()
	if stateErr != nil && !os.IsNotExist(stateErr) {
		log.Printf("openflow8: using default state: %v", stateErr)
	}
	client, path, midiErr := midi.ConnectFlow8()
	if midiErr != nil {
		log.Printf("openflow8: MIDI connection unavailable: %v", midiErr)
	}

	appState := ui.New(state, client, path, midiErr)
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("OpenFlow8"),
			app.Size(1360, 780),
		)
		if err := ui.Run(w, appState); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
