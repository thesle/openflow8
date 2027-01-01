// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/thesle/openflow8/internal/mixer"
	"github.com/thesle/openflow8/internal/syncer"
)

func TestDisplayNamesPreferCustomNames(t *testing.T) {
	state := mixer.DefaultState()
	state.Channels[0].Name = "Hardware"
	state.Channels[0].CustomName = "Vocal"
	state.Buses[1].CustomName = "Wedges"

	if got := channelDisplayName(0, &state.Channels[0]); got != "Ch 1 · Vocal" {
		t.Fatalf("channelDisplayName = %q, want Ch 1 · Vocal", got)
	}
	if got := busDisplayName(1, &state.Buses[1]); got != "Mon 1 · Wedges" {
		t.Fatalf("busDisplayName = %q, want Mon 1 · Wedges", got)
	}

	a := &App{state: state}
	if got := a.sendDisplayName(0); got != "Wedges" {
		t.Fatalf("sendDisplayName = %q, want Wedges", got)
	}
}

func TestDisplayNamesFallBackToHardwareAndDefaults(t *testing.T) {
	state := mixer.DefaultState()
	state.Channels[0].Name = "Hardware"

	if got := channelDisplayName(0, &state.Channels[0]); got != "Ch 1 · Hardware" {
		t.Fatalf("channelDisplayName = %q, want Ch 1 · Hardware", got)
	}
	if got := busDisplayName(1, &state.Buses[1]); got != "Mon 1" {
		t.Fatalf("busDisplayName = %q, want Mon 1", got)
	}

	a := &App{state: state}
	if got := a.sendDisplayName(0); got != "Mon 1" {
		t.Fatalf("sendDisplayName = %q, want Mon 1", got)
	}
}

func TestStateWithLocalNamesKeepsMetadataAuthoritative(t *testing.T) {
	local := mixer.DefaultState()
	local.Channels[0].CustomName = "Vocal"
	local.Buses[1].CustomName = "Wedges"
	incoming := mixer.DefaultState()
	incoming.Channels[0].CustomName = "Stale"
	incoming.Channels[0].Level = 91
	incoming.Buses[1].CustomName = "Stale bus"

	next := stateWithLocalNames(local, incoming)
	if next.Channels[0].Level != 91 {
		t.Fatalf("channel level = %d, want synchronized value 91", next.Channels[0].Level)
	}
	if next.Channels[0].CustomName != "Vocal" {
		t.Fatalf("channel custom name = %q, want Vocal", next.Channels[0].CustomName)
	}
	if next.Buses[1].CustomName != "Wedges" {
		t.Fatalf("bus custom name = %q, want Wedges", next.Buses[1].CustomName)
	}
}

type wheelHarness struct {
	router  input.Router
	ops     op.Ops
	now     time.Time
	size    image.Point
	point   f32.Point
	control func(layout.Context) layout.Dimensions
}

func newWheelHarness(size image.Point, point f32.Point, control func(layout.Context) layout.Dimensions) *wheelHarness {
	h := &wheelHarness{now: time.Unix(0, 0), size: size, point: point, control: control}
	h.frame()
	h.frame()
	return h
}

func (h *wheelHarness) frame() {
	h.ops.Reset()
	gtx := layout.Context{
		Ops:         &h.ops,
		Constraints: layout.Exact(h.size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         h.now,
		Source:      h.router.Source(),
	}
	h.control(gtx)
	h.router.Frame(&h.ops)
	h.now = h.now.Add(16 * time.Millisecond)
}

func (h *wheelHarness) wheel(dy float32) {
	// X11 reports one physical wheel notch as a press/release pair with the
	// same scroll delta.
	for range 2 {
		h.router.Queue(pointer.Event{
			Kind:     pointer.Scroll,
			Source:   pointer.Mouse,
			Position: h.point,
			Scroll:   f32.Pt(0, dy),
		})
	}
	h.frame()
}

func newHorizontalWheelHarness(slider *sliderBinding) *wheelHarness {
	return newWheelHarness(image.Pt(120, 80), f32.Pt(60, 20), func(gtx layout.Context) layout.Dimensions {
		return slider.layout(gtx, nil, layout.Horizontal)
	})
}

func newKnobWheelHarness(slider *sliderBinding) *wheelHarness {
	return newWheelHarness(image.Pt(52, 52), f32.Pt(26, 26), func(gtx layout.Context) layout.Dimensions {
		return slider.layoutKnob(gtx)
	})
}

func TestMouseWheelAdjustsHoveredSlider(t *testing.T) {
	value := 64
	sent := 0
	changed := 0
	slider := newSlider(&value, 0, 127, func(v int) { sent++ }, func() { changed++ })
	h := newHorizontalWheelHarness(&slider)

	h.wheel(-10)
	if value != 65 {
		t.Fatalf("wheel up value = %d, want 65", value)
	}
	h.wheel(10)
	if value != 64 {
		t.Fatalf("wheel down value = %d, want 64", value)
	}
	if sent != 2 || changed != 2 {
		t.Fatalf("send/change calls = %d/%d, want 2/2", sent, changed)
	}
}

func TestMouseWheelClampsHoveredSlider(t *testing.T) {
	value := 0
	slider := newSlider(&value, 0, 127, nil, nil)
	h := newHorizontalWheelHarness(&slider)

	h.wheel(10)
	if value != 0 {
		t.Fatalf("wheel down at minimum value = %d, want 0", value)
	}
}

func TestMouseWheelAdjustsHoveredKnob(t *testing.T) {
	value := 32
	slider := newSlider(&value, 0, 127, nil, nil)
	h := newKnobWheelHarness(&slider)

	h.wheel(-10)
	if value != 33 {
		t.Fatalf("wheel up knob value = %d, want 33", value)
	}
	h.wheel(10)
	if value != 32 {
		t.Fatalf("wheel down knob value = %d, want 32", value)
	}
}

func TestControlWheelNotchesNormalizesDiscreteUnits(t *testing.T) {
	if got := controlWheelNotches(-10); got != 0.5 {
		t.Fatalf("half-notch X11 event = %f, want 0.5", got)
	}
	if got := controlWheelNotches(-120); got != 1 {
		t.Fatalf("large wheel-up notch = %f, want 1", got)
	}
	if got := controlWheelNotches(120); got != -1 {
		t.Fatalf("large wheel-down notch = %f, want -1", got)
	}
}

func TestRecallCommandsCoverControllableMixerState(t *testing.T) {
	state := mixer.DefaultState()
	state.Channels[0].Mute = true
	state.Channels[0].Phantom = true
	state.Channels[1].Phantom = true
	commands := recallCommands(state)

	if len(commands) != 200 {
		t.Fatalf("recall command count = %d, want 200", len(commands))
	}
	for _, command := range commands {
		if !command.program && command.channel < 2 && command.controller == 12 {
			t.Fatalf("recall must never send phantom-power CC 12: %+v", command)
		}
	}
	if !commands[0].program || commands[0].channel != 13 || commands[0].value != 1 {
		t.Fatalf("first command = %+v, want FX 1 preset program 1", commands[0])
	}
	if !commands[1].program || commands[1].channel != 14 || commands[1].value != 1 {
		t.Fatalf("second command = %+v, want FX 2 preset program 1", commands[1])
	}

	has := func(program bool, channel, controller, value int) bool {
		for _, command := range commands {
			if command.program == program && command.channel == channel && command.controller == controller && command.value == value {
				return true
			}
		}
		return false
	}
	if !has(false, 0, 7, state.Channels[0].Level) {
		t.Fatal("missing channel 1 level command")
	}
	if !has(false, 0, 8, state.Channels[0].Gain) {
		t.Fatal("missing channel 1 gain command")
	}
	if !has(false, 0, 21, mixer.EQFrequencyHzToCC(state.Channels[0].EQFrequency[0])) {
		t.Fatal("missing channel 1 EQ band 1 frequency command")
	}
	if !has(false, 7, 21, mixer.EQFrequencyHzToCC(state.Buses[0].EQFrequency[0])) {
		t.Fatal("missing Main EQ band 1 frequency command")
	}
	if !has(false, 2, 15, state.Channels[2].Sends[1]) {
		t.Fatal("missing channel 3 Mon 2 send command")
	}
	if !has(false, 7, 7, state.Buses[0].Level) {
		t.Fatal("missing Main output level command")
	}
	if !has(false, 8, 19, state.Buses[1].EQ[8]) {
		t.Fatal("missing Mon 1 16k EQ command")
	}
	if !has(false, 15, 1, 0) {
		t.Fatal("missing FX mute command")
	}
}

func TestRecallCommandsSkipUnknownEQFrequencies(t *testing.T) {
	state := mixer.DefaultState()
	state.Channels[0].EQFrequency[0] = 0
	state.Buses[0].EQFrequency[0] = 0
	commands := recallCommands(state)
	if len(commands) != 198 {
		t.Fatalf("recall command count with unknown frequencies = %d, want 198", len(commands))
	}
	for _, command := range commands {
		if !command.program && command.channel == 0 && command.controller == 21 {
			t.Fatalf("unknown channel EQ frequency was recalled: %+v", command)
		}
		if !command.program && command.channel == 7 && command.controller == 21 {
			t.Fatalf("unknown bus EQ frequency was recalled: %+v", command)
		}
	}
}

func TestFooterStatusTextShowsPairingOnlyWhileBluetoothConnects(t *testing.T) {
	a := &App{syncStatus: "synced 202 parameters · 20:00:00", bleDetail: "connected; realtime mixer sync active"}

	a.bleState = syncer.BLEConnected
	if got := a.footerStatusText(); got != a.syncStatus {
		t.Fatalf("connected footer = %q, want sync status %q", got, a.syncStatus)
	}

	a.bleState = syncer.BLEScanning
	a.bleDetail = "scanning; enable MENU → BT PAIRING → PAIR APP if needed"
	got := a.footerStatusText()
	if !strings.Contains(got, "BLE control pairing: MENU → BT PAIRING → PAIR APP.") {
		t.Fatalf("scanning footer missing pairing instructions: %q", got)
	}
	if strings.Contains(got, "synced 202 parameters") {
		t.Fatalf("scanning footer still shows sync status: %q", got)
	}

	a.bleState = syncer.BLEOff
	if got := a.footerStatusText(); got != a.syncStatus {
		t.Fatalf("disabled footer = %q, want sync status %q", got, a.syncStatus)
	}
}

func TestPresetSlotLabel(t *testing.T) {
	if got := presetSlotLabel(0, mixer.Preset{}); got != "1 · Empty slot" {
		t.Fatalf("empty slot label = %q", got)
	}
	preset := mixer.Preset{Name: "Rehearsal", SavedAt: time.Now()}
	if got := presetSlotLabel(2, preset); got != "3 · Rehearsal" {
		t.Fatalf("used slot label = %q", got)
	}
}

func TestPresetMenuToggleAndSaveClick(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	a := &App{state: state, presets: &mixer.PresetStore{}}
	gtx := layout.Context{}

	a.saveClick.Click()
	a.processPresetControls(gtx)
	if a.presetMenu != presetMenuSave {
		t.Fatalf("preset menu = %d, want save menu", a.presetMenu)
	}

	a.presetNameEdit.SetText("Rehearsal")
	a.presetSaveClicks[1].Click()
	a.processPresetControls(gtx)
	if a.presetMenu != presetMenuNone {
		t.Fatalf("preset menu = %d, want closed after save", a.presetMenu)
	}
	if !a.presets.Presets[1].Used() || a.presets.Presets[1].Name != "Rehearsal" {
		t.Fatalf("saved preset = %+v", a.presets.Presets[1])
	}
}

func TestRecallPresetAppliesStateAndPreservesPhantom(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	live := mixer.DefaultState()
	live.Channels[0].Level = 20
	live.Channels[0].Phantom = true
	live.Channels[0].CustomName = "Live"
	store := &mixer.PresetStore{}
	presetState := *mixer.DefaultState()
	presetState.Channels[0].Level = 96
	presetState.Channels[0].Phantom = false
	presetState.Channels[0].CustomName = "Preset vocal"
	if err := store.Set(0, "Vocal preset", presetState, time.Now()); err != nil {
		t.Fatal(err)
	}
	a := &App{state: live, presets: store, recallEvents: make(chan recallEvent, 1)}
	defer a.cancelRecall()

	a.presetMenu = presetMenuRecall
	a.presetRecallClick[0].Click()
	a.processPresetControls(layout.Context{})

	if live.Channels[0].Level != 96 {
		t.Fatalf("recalled channel level = %d, want 96", live.Channels[0].Level)
	}
	if !live.Channels[0].Phantom {
		t.Fatal("preset recall changed phantom power")
	}
	if live.Channels[0].CustomName != "Preset vocal" {
		t.Fatalf("custom name = %q, want Preset vocal", live.Channels[0].CustomName)
	}
	if a.presetMenu != presetMenuNone {
		t.Fatalf("preset menu = %d, want closed after recall", a.presetMenu)
	}
}

func TestPresetDeleteRequiresConfirmationAndPersists(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	store := &mixer.PresetStore{}
	if err := store.Set(0, "Rehearsal", *state, time.Now()); err != nil {
		t.Fatal(err)
	}
	a := &App{state: state, presets: store, presetMenu: presetMenuRecall}
	gtx := layout.Context{}

	a.presetDeleteClick[0].Click()
	a.processPresetControls(gtx)
	if !store.Presets[0].Used() {
		t.Fatal("first delete click removed the preset without confirmation")
	}
	if !a.presetDeleteArmed || a.presetDeleteSlot != 0 {
		t.Fatalf("delete armed=%v slot=%d, want armed slot 0", a.presetDeleteArmed, a.presetDeleteSlot)
	}

	a.presetDeleteClick[0].Click()
	a.processPresetControls(gtx)
	if store.Presets[0].Used() {
		t.Fatal("confirmed delete did not remove the preset")
	}
	if a.presetMenu != presetMenuRecall {
		t.Fatalf("preset menu = %d, want recall menu to remain open", a.presetMenu)
	}
	loaded, err := mixer.LoadPresets()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Presets[0].Used() {
		t.Fatal("confirmed delete was not persisted")
	}
}

type appInputHarness struct {
	router input.Router
	ops    op.Ops
	now    time.Time
	size   image.Point
	app    *App
}

func newAppInputHarness(app *App, size image.Point) *appInputHarness {
	h := &appInputHarness{app: app, size: size, now: time.Unix(100, 0)}
	h.frame()
	h.frame()
	return h
}

func (h *appInputHarness) frame() {
	h.ops.Reset()
	gtx := layout.Context{
		Ops:         &h.ops,
		Constraints: layout.Exact(h.size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         h.now,
		Source:      h.router.Source(),
	}
	h.app.layout(gtx)
	h.router.Frame(&h.ops)
	h.now = h.now.Add(16 * time.Millisecond)
}

func (h *appInputHarness) click(x, y float32) {
	h.router.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)},
	)
	h.frame()
}

func TestRecallDefaultsMenuItemReceivesClick(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	app := New(state, nil, "", nil)
	store := &mixer.PresetStore{}
	if err := store.Set(0, "Rehearsal", *state, time.Now()); err != nil {
		t.Fatal(err)
	}
	app.presets = store
	app.presetMenu = presetMenuRecall
	h := newAppInputHarness(app, image.Pt(1360, 780))

	// With one stored preset visible, the Defaults row is at approximately
	// (998,155)-(1341,184) in a 1360×780 window with unit metric. Clicking it
	// once must only arm the confirmation; it must not send a reset or close.
	h.click(1100, 170)
	if !app.defaultsArmed {
		t.Fatal("Defaults click did not arm the confirmation")
	}
	if app.presetMenu != presetMenuRecall {
		t.Fatalf("preset menu = %d, want recall menu to remain open", app.presetMenu)
	}
}

func TestRecallMenuTrashIconReceivesClick(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	app := New(state, nil, "", nil)
	store := &mixer.PresetStore{}
	if err := store.Set(0, "Rehearsal", *state, time.Now()); err != nil {
		t.Fatal(err)
	}
	app.presets = store
	app.presetMenu = presetMenuRecall
	h := newAppInputHarness(app, image.Pt(1360, 780))

	h.click(1320, 115)
	if !app.presetDeleteArmed || app.presetDeleteSlot != 0 {
		t.Fatalf("delete armed=%v slot=%d, want armed slot 0", app.presetDeleteArmed, app.presetDeleteSlot)
	}
	if !store.Presets[0].Used() {
		t.Fatal("trash-icon click deleted the preset without confirmation")
	}
}

func TestSaveMenuSlotReceivesClickAcrossFullRow(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	app := New(state, nil, "", nil)
	app.presetMenu = presetMenuSave
	h := newAppInputHarness(app, image.Pt(1360, 780))

	// The first slot occupies approximately y=163-192 in this window. Clicking
	// near the row's right edge exercises the full-row hit area rather than only
	// the label glyph bounds.
	h.click(1300, 177)
	if !app.presets.Presets[0].Used() {
		t.Fatal("clicking the first save slot did not save a preset")
	}
	if app.presetMenu != presetMenuNone {
		t.Fatalf("preset menu = %d, want closed after save", app.presetMenu)
	}
}

func TestSaveMenuSecondSlotReceivesClick(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	app := New(state, nil, "", nil)
	app.presetMenu = presetMenuSave
	h := newAppInputHarness(app, image.Pt(1360, 780))

	h.click(1100, 212)
	if !app.presets.Presets[1].Used() {
		t.Fatal("clicking the second save slot did not save a preset")
	}
	if app.presets.Presets[0].Used() {
		t.Fatal("second-row click saved the first slot")
	}
}

func TestSaveMenuSecondSlotReceivesClickAfterHover(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	state := mixer.DefaultState()
	app := New(state, nil, "", nil)
	app.presetMenu = presetMenuSave
	h := newAppInputHarness(app, image.Pt(1360, 780))

	h.router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(1100, 212)})
	h.frame()
	h.click(1100, 212)
	if !app.presets.Presets[1].Used() {
		t.Fatal("clicking the second save slot after hover did not save a preset")
	}
}
