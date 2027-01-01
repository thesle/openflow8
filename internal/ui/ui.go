// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/thesle/openflow8/internal/midi"
	"github.com/thesle/openflow8/internal/mixer"
	"github.com/thesle/openflow8/internal/syncer"
)

var (
	bgColor       = color.NRGBA{R: 13, G: 17, B: 23, A: 255}
	panelColor    = color.NRGBA{R: 26, G: 32, B: 44, A: 255}
	panelAltColor = color.NRGBA{R: 32, G: 39, B: 52, A: 255}
	fgColor       = color.NRGBA{R: 230, G: 237, B: 243, A: 255}
	mutedColor    = color.NRGBA{R: 139, G: 148, B: 158, A: 255}
	accentColor   = color.NRGBA{R: 45, G: 156, B: 219, A: 255}
	greenColor    = color.NRGBA{R: 46, G: 160, B: 67, A: 255}
	redColor      = color.NRGBA{R: 218, G: 54, B: 51, A: 255}
	amberColor    = color.NRGBA{R: 210, G: 153, B: 34, A: 255}
)

type sliderBinding struct {
	float        widget.Float
	click        gesture.Click
	knobDrag     gesture.Drag
	knobClick    gesture.Click
	knobStartY   float32
	knobStartVal int
	wheelAccum   float32
	target       *int
	min          int
	max          int
	resetValue   int
	resetEnabled bool
	normForValue func(int) float32
	valueForNorm func(float32) int
	send         func(int)
	changed      func()
	init         bool
}

func newSlider(target *int, min, max int, send func(int), changed func()) sliderBinding {
	return sliderBinding{target: target, min: min, max: max, send: send, changed: changed}
}

func (s sliderBinding) withReset(value int) sliderBinding {
	s.resetValue = value
	s.resetEnabled = true
	return s
}

func (s sliderBinding) withLevelTaper() sliderBinding {
	s.normForValue = func(v int) float32 { return mixer.LevelPosition(v) }
	s.valueForNorm = func(v float32) int { return mixer.LevelCCForPosition(v) }
	return s
}

func (s *sliderBinding) setValue(v int) {
	if v < s.min {
		v = s.min
	}
	if v > s.max {
		v = s.max
	}
	if v == *s.target {
		return
	}
	*s.target = v
	s.float.Value = s.encode(v)
	if s.send != nil {
		s.send(v)
	}
	if s.changed != nil {
		s.changed()
	}
}

func (s *sliderBinding) processResetClicks(gtx layout.Context, click *gesture.Click) {
	if !s.resetEnabled {
		return
	}
	for {
		e, ok := click.Update(gtx.Source)
		if !ok {
			break
		}
		if e.Kind == gesture.KindClick && e.NumClicks >= 2 {
			s.setValue(s.resetValue)
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

const (
	controlWheelScrollRange      = 1_000_000
	controlWheelSmallNotchPixels = 20
	controlWheelLargeEventPixels = 50
)

func (s *sliderBinding) processWheel(gtx layout.Context) {
	steps := 0
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  s,
			Kinds:   pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -controlWheelScrollRange, Max: controlWheelScrollRange},
		})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		s.wheelAccum += controlWheelNotches(e.Scroll.Y)
	}
	steps = int(math.Trunc(float64(s.wheelAccum)))
	if steps != 0 {
		s.wheelAccum -= float32(steps)
		s.setValue(*s.target + steps)
		gtx.Execute(op.InvalidateCmd{})
	}
}

func controlWheelNotches(delta float32) float32 {
	if delta == 0 {
		return 0
	}
	direction := float32(-1)
	if delta < 0 {
		direction = 1
	}
	magnitude := float32(math.Abs(float64(delta)))
	if magnitude >= controlWheelLargeEventPixels {
		return direction
	}
	return direction * magnitude / controlWheelSmallNotchPixels
}

func (s *sliderBinding) addWheelInput(gtx layout.Context, size image.Point) {
	hitArea := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, s)
	pass.Pop()
	hitArea.Pop()
}

func (s *sliderBinding) encode(v int) float32 {
	if s.normForValue != nil {
		return s.normForValue(v)
	}
	if s.max == s.min {
		return 0
	}
	return float32(v-s.min) / float32(s.max-s.min)
}

func (s *sliderBinding) decode(v float32) int {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	if s.valueForNorm != nil {
		return s.valueForNorm(v)
	}
	return s.min + int(v*float32(s.max-s.min)+0.5)
}

func mulAlpha(c color.NRGBA, alpha uint8) color.NRGBA {
	c.A = uint8((uint16(c.A)*uint16(alpha) + 127) / 255)
	return c
}

// layoutRoundedSlider is based on Gio's material slider, but uses a larger
// rounded-rectangle thumb. The long axis of the thumb follows the slider, so
// vertical faders get wide horizontal handles and horizontal controls get tall
// handles without wasting panel space.
func layoutRoundedSlider(gtx layout.Context, float *widget.Float, click *gesture.Click, axis layout.Axis, thumbColor color.NRGBA) layout.Dimensions {
	thumbMainHalf := gtx.Dp(unit.Dp(9))
	trackWidth := gtx.Dp(unit.Dp(2))

	minLength := thumbMainHalf + 3*thumbMainHalf + thumbMainHalf
	touchSizePx := min(gtx.Dp(unit.Dp(48)), axis.Convert(gtx.Constraints.Max).Y)
	sizeMain := max(axis.Convert(gtx.Constraints.Min).X, minLength)
	sizeCross := max(2*thumbMainHalf, touchSizePx)
	size := axis.Convert(image.Pt(sizeMain, sizeCross))

	hitArea := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	if click != nil {
		click.Add(gtx.Ops)
	}
	o := axis.Convert(image.Pt(thumbMainHalf, 0))
	trans := op.Offset(o).Push(gtx.Ops)
	gtx.Constraints.Min = axis.Convert(image.Pt(sizeMain-2*thumbMainHalf, sizeCross))
	dims := float.Layout(gtx, axis, unit.Dp(12))
	gtx.Constraints.Min = gtx.Constraints.Min.Add(axis.Convert(image.Pt(0, sizeCross)))
	thumbPos := thumbMainHalf + int(float.Value*float32(axis.Convert(dims.Size).X))
	trans.Pop()
	hitArea.Pop()

	if !gtx.Enabled() {
		thumbColor = mulAlpha(thumbColor, 110)
	}

	rect := func(minx, miny, maxx, maxy int) image.Rectangle {
		r := image.Rect(minx, miny, maxx, maxy)
		if axis == layout.Vertical {
			r.Max.X, r.Min.X = sizeMain-r.Min.X, sizeMain-r.Max.X
		}
		r.Min = axis.Convert(r.Min)
		r.Max = axis.Convert(r.Max)
		return r
	}

	// Draw track before thumb.
	track := rect(
		thumbMainHalf, sizeCross/2-trackWidth/2,
		thumbPos, sizeCross/2+trackWidth/2,
	)
	paint.FillShape(gtx.Ops, thumbColor, clip.Rect(track).Op())

	// Draw track after thumb.
	track = rect(
		thumbPos, axis.Convert(track.Min).Y,
		sizeMain-thumbMainHalf, axis.Convert(track.Max).Y,
	)
	paint.FillShape(gtx.Ops, mulAlpha(thumbColor, 96), clip.Rect(track).Op())

	thumbCrossHalf := min(gtx.Dp(unit.Dp(14)), max(gtx.Dp(unit.Dp(8)), sizeCross/2-gtx.Dp(unit.Dp(1))))
	center := image.Pt(thumbPos, sizeCross/2)
	thumb := rect(
		center.X-thumbMainHalf, center.Y-thumbCrossHalf,
		center.X+thumbMainHalf, center.Y+thumbCrossHalf,
	)
	corner := min(gtx.Dp(unit.Dp(5)), thumbCrossHalf/2)
	paint.FillShape(gtx.Ops, thumbColor, clip.RRect{
		Rect: thumb,
		NE:   corner,
		SE:   corner,
		SW:   corner,
		NW:   corner,
	}.Op(gtx.Ops))

	return layout.Dimensions{Size: size}
}

func (s *sliderBinding) layout(gtx layout.Context, th *material.Theme, axis layout.Axis) layout.Dimensions {
	if !s.init {
		s.float.Value = s.encode(*s.target)
		s.init = true
	} else if !s.float.Dragging() && s.decode(s.float.Value) != *s.target {
		// State synchronized over BLE changes the model outside the slider's
		// own drag handling. Reflect those external changes in the widget.
		s.float.Value = s.encode(*s.target)
	}
	s.processResetClicks(gtx, &s.click)
	s.processWheel(gtx)
	dims := layoutRoundedSlider(gtx, &s.float, &s.click, axis, accentColor)
	if v := s.decode(s.float.Value); v != *s.target {
		s.setValue(v)
	}
	s.addWheelInput(gtx, dims.Size)
	return dims
}

func drawStrokeLine(ops *op.Ops, col color.NRGBA, from, to f32.Point, width float32) {
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(from)
	path.LineTo(to)
	paint.FillShape(ops, col, clip.Stroke{Path: path.End(), Width: width}.Op())
}

func knobPolar(center f32.Point, radius, angleDeg float32) f32.Point {
	angle := float64(angleDeg) * math.Pi / 180
	return f32.Point{
		X: center.X + float32(math.Sin(angle))*radius,
		Y: center.Y - float32(math.Cos(angle))*radius,
	}
}

func (s *sliderBinding) processKnobInput(gtx layout.Context) {
	s.processResetClicks(gtx, &s.knobClick)
	s.processWheel(gtx)
	for {
		e, ok := s.knobDrag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
		if !ok {
			break
		}
		switch e.Kind {
		case pointer.Press:
			s.knobStartY = e.Position.Y
			s.knobStartVal = *s.target
		case pointer.Drag:
			delta := (s.knobStartY - e.Position.Y) / 150 * float32(s.max-s.min)
			s.setValue(s.knobStartVal + int(math.Round(float64(delta))))
		}
	}
}

func (s *sliderBinding) layoutKnob(gtx layout.Context) layout.Dimensions {
	s.processKnobInput(gtx)
	d := min(gtx.Constraints.Min.X, gtx.Constraints.Min.Y)
	if d <= 0 {
		d = gtx.Dp(unit.Dp(50))
	}
	size := image.Pt(d, d)
	center := f32.Point{X: float32(d) / 2, Y: float32(d) / 2}
	outerRadius := float32(d)/2 - 2
	bodyRadius := outerRadius - 5

	body := image.Rect(4, 4, d-4, d-4)
	paint.FillShape(gtx.Ops, color.NRGBA{R: 40, G: 48, B: 62, A: 255}, clip.Ellipse(body).Op(gtx.Ops))

	valueNorm := s.encode(*s.target)
	if valueNorm < 0 {
		valueNorm = 0
	}
	if valueNorm > 1 {
		valueNorm = 1
	}

	for i := 0; i <= 10; i++ {
		tickNorm := float32(i) / 10
		angle := -135 + 270*tickNorm
		col := mulAlpha(mutedColor, 120)
		if tickNorm <= valueNorm {
			col = accentColor
		}
		drawStrokeLine(gtx.Ops, col,
			knobPolar(center, outerRadius-1, angle),
			knobPolar(center, outerRadius+2, angle),
			1.4,
		)
	}

	angle := -135 + 270*valueNorm
	drawStrokeLine(gtx.Ops, fgColor, center, knobPolar(center, bodyRadius-2, angle), 3)
	capRect := image.Rect(d/2-3, d/2-3, d/2+3, d/2+3)
	paint.FillShape(gtx.Ops, accentColor, clip.Ellipse(capRect).Op(gtx.Ops))

	hitArea := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
	s.knobClick.Add(gtx.Ops)
	s.knobDrag.Add(gtx.Ops)
	hitArea.Pop()
	s.addWheelInput(gtx, size)
	return layout.Dimensions{Size: size}
}

type channelWidgets struct {
	level          sliderBinding
	gain           sliderBinding
	balance        sliderBinding
	lowCut         sliderBinding
	compressor     sliderBinding
	eq             [4]sliderBinding
	sends          [4]sliderBinding
	mute           widget.Clickable
	solo           widget.Clickable
	phantom        widget.Clickable
	phantomArmed   bool
	phantomArmedAt time.Time
	nameEdit       widget.Editor
}

type busWidgets struct {
	level    sliderBinding
	phones   sliderBinding
	balance  sliderBinding
	limiter  sliderBinding
	eq       [9]sliderBinding
	nameEdit widget.Editor
}

type fxWidgets struct {
	presetDown widget.Clickable
	presetUp   widget.Clickable
	param1     sliderBinding
	param2     widget.Clickable
}

type recallEvent struct {
	name         string
	sent         int
	total        int
	err          error
	phonesQueued bool
}

type mixerControlCommand struct {
	program    bool
	channel    int
	controller int
	value      int
}

const (
	presetMenuNone = iota
	presetMenuSave
	presetMenuRecall
)

type App struct {
	state *mixer.State
	midi  *midi.Client
	th    *material.Theme

	page      int
	tabClicks [5]widget.Clickable

	reconnectClick widget.Clickable
	saveClick      widget.Clickable
	recallClick    widget.Clickable
	syncClick      widget.Clickable
	bluetoothClick widget.Clickable

	channels [mixer.ChannelCount]channelWidgets
	buses    [mixer.BusCount]busWidgets
	fx       [2]fxWidgets

	mixerList widget.List
	sendsList layout.List
	eqList    layout.List

	fxMuteClick   widget.Clickable
	tapTempoClick widget.Clickable

	presetMenu          int
	presetSaveList      widget.List
	presetRecallList    widget.List
	presetPanelClick    widget.Clickable
	presetScrimClick    widget.Clickable
	presetNameEdit      widget.Editor
	presetSaveClicks    [mixer.PresetCount]widget.Clickable
	presetRecallClick   [mixer.PresetCount]widget.Clickable
	presetDeleteClick   [mixer.PresetCount]widget.Clickable
	presetDeleteArmed   bool
	presetDeleteSlot    int
	presetDeleteArmedAt time.Time
	defaultsClick       widget.Clickable
	defaultsArmed       bool
	defaultsArmedAt     time.Time
	presets             *mixer.PresetStore
	presetError         error

	recallEvents chan recallEvent
	recallMu     sync.Mutex
	recallCancel context.CancelFunc

	midiPath  string
	midiError error
	lastSave  time.Time
	saveError error

	windowMu      sync.RWMutex
	window        *app.Window
	manager       *syncer.Manager
	managerErr    error
	managerEvents chan syncer.Event
	bleState      syncer.BLEState
	bleDetail     string
	syncStatus    string
}

func New(state *mixer.State, client *midi.Client, midiPath string, connectErr error) *App {
	a := &App{
		state:            state,
		midi:             client,
		midiPath:         midiPath,
		midiError:        connectErr,
		bleState:         syncer.BLEDisconnected,
		bleDetail:        "Bluetooth sync not started",
		syncStatus:       "waiting for mixer state",
		managerEvents:    make(chan syncer.Event, 32),
		recallEvents:     make(chan recallEvent, 8),
		sendsList:        layout.List{Axis: layout.Vertical},
		eqList:           layout.List{Axis: layout.Vertical},
		presetSaveList:   widget.List{List: layout.List{Axis: layout.Vertical}},
		presetRecallList: widget.List{List: layout.List{Axis: layout.Vertical}},
	}
	a.th = material.NewTheme()
	a.th.Palette.Bg = bgColor
	a.th.Palette.Fg = fgColor
	a.th.Palette.ContrastBg = accentColor
	a.th.Palette.ContrastFg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	a.mixerList.Axis = layout.Horizontal
	a.th.TextSize = unit.Sp(14)
	a.presetNameEdit.SingleLine = true
	a.presetNameEdit.Submit = true
	a.presetNameEdit.MaxLen = 40
	a.presets, a.presetError = mixer.LoadPresets()
	if os.IsNotExist(a.presetError) {
		a.presetError = nil
	}
	a.startManager()
	a.bindControls()
	return a
}

func (a *App) startManager() {
	if a.manager != nil {
		a.manager.Close()
		a.manager = nil
	}
	a.managerErr = nil
	if a.midi == nil || a.midiPath == "" {
		a.bleState = syncer.BLEDisconnected
		a.bleDetail = "USB MIDI connection required before Bluetooth synchronization can start"
		return
	}
	manager, err := syncer.NewManager(a.state, a.midiPath)
	a.manager = manager
	a.managerErr = err
	if manager == nil {
		a.bleState = syncer.BLEDisconnected
		a.bleDetail = err.Error()
		return
	}
	events := a.managerEvents
	go func(src <-chan syncer.Event, done <-chan struct{}) {
		for {
			select {
			case ev := <-src:
				select {
				case events <- ev:
				default:
				}
				a.invalidate()
			case <-done:
				return
			}
		}
	}(manager.Events(), manager.Done())
}

func (a *App) bindControls() {
	changed := func() { a.controlChanged() }
	for i := 0; i < mixer.ChannelCount; i++ {
		ch := &a.state.Channels[i]
		midiCh := i
		w := &a.channels[i]
		configureNameEditor(&w.nameEdit, ch.CustomName)
		w.level = newSlider(&ch.Level, 0, 127, func(v int) { a.sendCC(midiCh, 7, v) }, changed).withReset(111).withLevelTaper()
		w.gain = newSlider(&ch.Gain, 0, 127, func(v int) { a.sendCC(midiCh, 8, v) }, changed).withReset(32)
		w.balance = newSlider(&ch.Balance, 0, 127, func(v int) { a.sendCC(midiCh, 10, v) }, changed).withReset(64)
		w.lowCut = newSlider(&ch.LowCut, 0, 127, func(v int) { a.sendCC(midiCh, 9, v) }, changed)
		w.compressor = newSlider(&ch.Compressor, 0, 100, func(v int) { a.sendCC(midiCh, 11, v) }, changed)
		for band := 0; band < 4; band++ {
			b := band
			w.eq[band] = newSlider(&ch.EQ[band], 0, 127, func(v int) { a.sendCC(midiCh, 1+b, v) }, changed).withReset(64)
		}
		for send := 0; send < 4; send++ {
			s := send
			w.sends[send] = newSlider(&ch.Sends[send], 0, 127, func(v int) { a.sendCC(midiCh, 14+s, v) }, changed).withReset(111).withLevelTaper()
		}
	}
	for i := 0; i < mixer.BusCount; i++ {
		bus := &a.state.Buses[i]
		midiCh := 7 + i
		w := &a.buses[i]
		configureNameEditor(&w.nameEdit, bus.CustomName)
		w.level = newSlider(&bus.Level, 0, 127, func(v int) { a.sendCC(midiCh, 7, v) }, changed).withReset(111).withLevelTaper()
		if i == 0 {
			w.phones = newSlider(&a.state.PhonesLevel, 0, 127, func(v int) { a.sendPhonesLevel(v) }, changed).withReset(111).withLevelTaper()
		}
		w.balance = newSlider(&bus.Balance, 0, 127, func(v int) { a.sendCC(midiCh, 10, v) }, changed).withReset(64)
		w.limiter = newSlider(&bus.Limiter, 0, 127, func(v int) { a.sendCC(midiCh, 8, v) }, changed)
		for band := 0; band < 9; band++ {
			b := band
			w.eq[band] = newSlider(&bus.EQ[band], 0, 127, func(v int) { a.sendCC(midiCh, 11+b, v) }, changed).withReset(64)
		}
	}
	for i := 0; i < 2; i++ {
		fx := &a.state.FX[i]
		midiCh := 13 + i
		a.fx[i].param1 = newSlider(&fx.Param1, 0, 100, func(v int) { a.sendCC(midiCh, 1, v) }, changed)
	}
}

func (a *App) sendCC(channel, controller, value int) {
	if err := a.midi.SendCC(channel, controller, value); err != nil {
		a.midiError = err
		return
	}
	a.midiError = nil
}

func (a *App) sendPhonesLevel(cc int) {
	db := mixer.LevelDB(cc)
	if cc <= 0 {
		db = -144
	}
	if a.manager == nil || !a.manager.SetPhonesLevelDB(db) {
		a.syncStatus = "Phones control requires Bluetooth realtime connection"
	}
}

func (a *App) metadataChanged() {
	a.saveError = a.state.Save()
	a.lastSave = time.Now()
}

func (a *App) controlChanged() {
	// Persisted state makes the one-way MIDI protocol useful across restarts:
	// the UI cannot read the hardware faders over USB, but it can remember the
	// last values this application sent. Throttle writes while dragging.
	if time.Since(a.lastSave) > 350*time.Millisecond {
		a.saveError = a.state.Save()
		a.lastSave = time.Now()
	}
}

func (a *App) invalidate() {
	a.windowMu.RLock()
	w := a.window
	a.windowMu.RUnlock()
	if w != nil {
		w.Invalidate()
	}
}

func stateWithLocalNames(local, incoming *mixer.State) mixer.State {
	next := *incoming
	for i := range next.Channels {
		next.Channels[i].CustomName = local.Channels[i].CustomName
	}
	for i := range next.Buses {
		next.Buses[i].CustomName = local.Buses[i].CustomName
	}
	return next
}

func (a *App) drainManagerEvents() {
	for {
		select {
		case ev := <-a.managerEvents:
			switch ev.Kind {
			case syncer.EventBLEStatus:
				a.bleState = ev.BLEState
				a.bleDetail = ev.Message
			case syncer.EventState:
				if ev.State != nil {
					next := stateWithLocalNames(a.state, ev.State)
					changed := *a.state != next
					*a.state = next
					if changed {
						a.saveError = a.state.Save()
						a.lastSave = time.Now()
					}
					a.syncStatus = fmt.Sprintf("synced %d parameters · %s", ev.ParameterCount, time.Now().Format("15:04:05"))
				}
			case syncer.EventError:
				a.syncStatus = "sync error: " + ev.Message
			}
		default:
			return
		}
	}
}

func (a *App) drainRecallEvents() {
	for {
		select {
		case ev := <-a.recallEvents:
			if ev.err != nil {
				a.midiError = ev.err
				a.syncStatus = fmt.Sprintf("preset %q recall stopped after %d/%d controls: %v", ev.name, ev.sent, ev.total, ev.err)
				continue
			}
			a.midiError = nil
			status := fmt.Sprintf("recalled preset %q · %d controls", ev.name, ev.sent)
			if !ev.phonesQueued {
				status += " · Phones needs BT"
			}
			a.syncStatus = status
		default:
			return
		}
	}
}

func (a *App) cancelRecall() {
	a.recallMu.Lock()
	cancel := a.recallCancel
	a.recallCancel = nil
	a.recallMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func recallCommands(state *mixer.State) []mixerControlCommand {
	commands := make([]mixerControlCommand, 0, 145)
	cc := func(channel, controller, value int) {
		commands = append(commands, mixerControlCommand{channel: channel, controller: controller, value: value})
	}
	program := func(channel, program int) {
		commands = append(commands, mixerControlCommand{program: true, channel: channel, value: program})
	}

	// Load FX algorithms before their parameters: changing a preset can replace
	// the parameter values associated with the previous algorithm.
	for i := range state.FX {
		program(13+i, state.FX[i].Preset+1)
	}

	for i := range state.Channels {
		ch := &state.Channels[i]
		if ch.Mute {
			cc(i, 5, 127)
		}
		for band, hz := range ch.EQFrequency {
			if hz != 0 {
				cc(i, 21+band, mixer.EQFrequencyHzToCC(hz))
			}
		}
		for band, value := range ch.EQ {
			cc(i, 1+band, value)
		}
		if i < 6 {
			cc(i, 8, ch.Gain)
			cc(i, 9, ch.LowCut)
			cc(i, 11, ch.Compressor)
		}
		cc(i, 10, ch.Balance)
		for send, value := range ch.Sends {
			cc(i, 14+send, value)
		}
		cc(i, 7, ch.Level)
		if ch.Solo {
			cc(i, 6, 127)
		} else {
			cc(i, 6, 0)
		}
		if !ch.Mute {
			cc(i, 5, 0)
		}
	}

	for i := range state.Buses {
		bus := &state.Buses[i]
		midiCh := 7 + i
		if i < 3 {
			for band, hz := range bus.EQFrequency {
				if hz != 0 {
					cc(midiCh, 21+band, mixer.EQFrequencyHzToCC(hz))
				}
			}
			for band, value := range bus.EQ {
				cc(midiCh, 11+band, value)
			}
			cc(midiCh, 8, bus.Limiter)
		}
		if i == 0 {
			cc(midiCh, 10, bus.Balance)
		}
		cc(midiCh, 7, bus.Level)
	}

	for i := range state.FX {
		fx := &state.FX[i]
		midiCh := 13 + i
		cc(midiCh, 1, fx.Param1)
		if fx.Param2 != 0 {
			cc(midiCh, 2, 127)
		} else {
			cc(midiCh, 2, 0)
		}
	}
	if state.FXMuted {
		cc(15, 1, 127)
	} else {
		cc(15, 1, 0)
	}
	return commands
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (a *App) startRecall(name string, state mixer.State) {
	a.cancelRecall()
	ctx, cancel := context.WithCancel(context.Background())
	a.recallMu.Lock()
	a.recallCancel = cancel
	a.recallMu.Unlock()

	commands := recallCommands(&state)
	client := a.midi
	manager := a.manager
	a.syncStatus = fmt.Sprintf("recalling preset %q…", name)

	go func() {
		phonesQueued := false
		if manager != nil {
			db := mixer.LevelDB(state.PhonesLevel)
			if state.PhonesLevel <= 0 {
				db = -144
			}
			phonesQueued = manager.SetPhonesLevelDB(db)
		}

		sent := 0
		var sendErr error
		if client == nil {
			sendErr = fmt.Errorf("USB MIDI not connected")
		} else {
			for i, command := range commands {
				select {
				case <-ctx.Done():
					return
				default:
				}
				if command.program {
					sendErr = client.SendProgramChange(command.channel, command.value)
				} else {
					sendErr = client.SendCC(command.channel, command.controller, command.value)
				}
				if sendErr != nil {
					break
				}
				sent++
				if i+1 < len(commands) && !sleepContext(ctx, 3*time.Millisecond) {
					return
				}
			}
		}

		if sendErr == nil && manager != nil {
			// Let the mixer finish applying the burst before asking for a fresh
			// authoritative state dump.
			if !sleepContext(ctx, 350*time.Millisecond) {
				return
			}
			manager.RequestSync()
		}
		select {
		case a.recallEvents <- recallEvent{name: name, sent: sent, total: len(commands), err: sendErr, phonesQueued: phonesQueued}:
		default:
		}
	}()
}

func (a *App) closePresetMenu() {
	a.presetMenu = presetMenuNone
	a.defaultsArmed = false
	a.presetDeleteArmed = false
}

func (a *App) togglePresetMenu(menu int) {
	if a.presetMenu == menu {
		a.closePresetMenu()
		return
	}
	a.presetMenu = menu
	a.defaultsArmed = false
	a.presetDeleteArmed = false
}

func (a *App) savePreset(slot int) {
	if a.presets == nil {
		a.presets = &mixer.PresetStore{}
	}
	if err := a.presets.Set(slot, a.presetNameEdit.Text(), *a.state, time.Now()); err != nil {
		a.presetError = err
		return
	}
	if err := a.presets.Save(); err != nil {
		a.presetError = err
		a.syncStatus = "preset save failed: " + err.Error()
		return
	}
	a.presetError = nil
	name := a.presets.Presets[slot].Name
	a.presetNameEdit.SetText("")
	a.syncStatus = fmt.Sprintf("saved preset %q in slot %d", name, slot+1)
	a.closePresetMenu()
}

func (a *App) deletePreset(slot int) {
	if a.presets == nil || slot < 0 || slot >= mixer.PresetCount || !a.presets.Presets[slot].Used() {
		return
	}
	old := a.presets.Presets[slot]
	if err := a.presets.Delete(slot); err != nil {
		a.presetError = err
		return
	}
	if err := a.presets.Save(); err != nil {
		a.presets.Presets[slot] = old
		a.presetError = err
		a.syncStatus = "preset delete failed: " + err.Error()
		return
	}
	a.presetError = nil
	a.syncStatus = fmt.Sprintf("deleted preset %q from slot %d", old.Name, slot+1)
}

func (a *App) confirmDeletePreset(gtx layout.Context, slot int) {
	if !a.presetDeleteArmed || a.presetDeleteSlot != slot {
		a.presetDeleteArmed = true
		a.presetDeleteSlot = slot
		a.presetDeleteArmedAt = gtx.Now
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(2 * time.Second)})
		return
	}
	a.presetDeleteArmed = false
	a.deletePreset(slot)
}

func (a *App) syncNameEditors() {
	for i := range a.channels {
		a.channels[i].nameEdit.SetText(a.state.Channels[i].CustomName)
	}
	for i := range a.buses {
		a.buses[i].nameEdit.SetText(a.state.Buses[i].CustomName)
	}
}

func (a *App) recallPreset(slot int) {
	if a.presets == nil || slot < 0 || slot >= mixer.PresetCount || !a.presets.Presets[slot].Used() {
		return
	}
	preset := a.presets.Presets[slot]
	next := preset.State
	mixer.ApplyPreset(a.state, &next)
	a.syncNameEditors()
	a.saveError = a.state.Save()
	a.lastSave = time.Now()
	recallState := *a.state
	a.closePresetMenu()
	a.startRecall(preset.Name, recallState)
}

func (a *App) recallDefaults(gtx layout.Context) {
	if !a.defaultsArmed {
		a.defaultsArmed = true
		a.defaultsArmedAt = gtx.Now
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(2 * time.Second)})
		return
	}
	a.defaultsArmed = false
	a.sendProgram(15, 16)
	a.closePresetMenu()
	a.syncStatus = "mixer defaults recall sent…"
	if a.manager != nil {
		manager := a.manager
		go func() {
			time.Sleep(500 * time.Millisecond)
			manager.RequestSync()
		}()
	}
}

func (a *App) processPresetControls(gtx layout.Context) {
	if a.saveClick.Clicked(gtx) {
		a.togglePresetMenu(presetMenuSave)
	}
	if a.recallClick.Clicked(gtx) {
		a.togglePresetMenu(presetMenuRecall)
	}
	if a.presetMenu == presetMenuNone {
		return
	}

	// Consume clicks on the menu surface itself. The panel exists only to keep
	// those clicks from reaching the dismissal scrim underneath it.
	_ = a.presetPanelClick.Clicked(gtx)
	if a.defaultsArmed && gtx.Now.Sub(a.defaultsArmedAt) > 2*time.Second {
		a.defaultsArmed = false
	}
	if a.presetDeleteArmed && gtx.Now.Sub(a.presetDeleteArmedAt) > 2*time.Second {
		a.presetDeleteArmed = false
	}

	// Menu items have priority over the dismissal scrim. Depending on the hit
	// ordering of overlapping areas, a click near the edge of a row can otherwise
	// close the menu before the row action is considered.
	switch a.presetMenu {
	case presetMenuSave:
		for slot := range a.presetSaveClicks {
			if a.presetSaveClicks[slot].Clicked(gtx) {
				a.savePreset(slot)
				return
			}
		}
	case presetMenuRecall:
		for slot := range a.presetDeleteClick {
			if a.presetDeleteClick[slot].Clicked(gtx) {
				a.confirmDeletePreset(gtx, slot)
				return
			}
		}
		for slot := range a.presetRecallClick {
			if a.presetRecallClick[slot].Clicked(gtx) {
				a.recallPreset(slot)
				return
			}
		}
		if a.defaultsClick.Clicked(gtx) {
			a.recallDefaults(gtx)
			return
		}
	}
	if a.presetScrimClick.Clicked(gtx) {
		a.closePresetMenu()
	}
}

func (a *App) reconnect() {
	if a.midi != nil {
		_ = a.midi.Close()
	}
	client, path, err := midi.ConnectFlow8()
	a.midi = client
	a.midiPath = path
	a.midiError = err
	a.startManager()
}

func Run(w *app.Window, a *App) error {
	a.windowMu.Lock()
	a.window = w
	a.windowMu.Unlock()
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			a.cancelRecall()
			if a.manager != nil {
				a.manager.Close()
			}
			if err := a.state.Save(); err != nil {
				return err
			}
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) layout(gtx layout.Context) layout.Dimensions {
	a.drainManagerEvents()
	a.drainRecallEvents()
	// Handle global header clicks before drawing this frame.
	for i := range a.tabClicks {
		if a.tabClicks[i].Clicked(gtx) {
			a.page = i
		}
	}
	if a.reconnectClick.Clicked(gtx) {
		a.reconnect()
	}
	if a.syncClick.Clicked(gtx) {
		if a.manager != nil {
			a.manager.RequestSync()
			a.syncStatus = "mixer sync requested…"
		} else {
			a.syncStatus = "sync unavailable without USB MIDI input"
		}
	}
	if a.bluetoothClick.Clicked(gtx) && a.manager != nil {
		if a.bleState == syncer.BLEConnected {
			a.manager.SetBluetoothEnabled(false)
			a.bleState = syncer.BLEOff
			a.bleDetail = "Bluetooth sync off"
		} else {
			a.manager.SetBluetoothEnabled(true)
			a.bleState = syncer.BLEScanning
			a.bleDetail = "Bluetooth sync requested"
		}
	}
	a.processPresetControls(gtx)

	paint.Fill(gtx.Ops, bgColor)
	main := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.layoutHeader(gtx) }),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					switch a.page {
					case 1:
						return a.layoutSends(gtx)
					case 2:
						return a.layoutEQ(gtx)
					case 3:
						return a.layoutFX(gtx)
					case 4:
						return a.layoutAbout(gtx)
					default:
						return a.layoutMixer(gtx)
					}
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.layoutFooter(gtx) }),
		)
	}
	if a.presetMenu == presetMenuNone {
		return main(gtx)
	}
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(main),
		layout.Expanded(a.layoutPresetScrim),
		layout.Expanded(a.layoutPresetMenuOverlay),
	)
}

const (
	presetMenuRowHeight = 30
	presetMenuRowStride = 34
)

func presetSlotLabel(slot int, preset mixer.Preset) string {
	if !preset.Used() {
		return fmt.Sprintf("%d · Empty slot", slot+1)
	}
	return fmt.Sprintf("%d · %s", slot+1, truncateName(preset.Name, 25))
}

func presetMenuItem(gtx layout.Context, th *material.Theme, click *widget.Clickable, text string, width int, bg, fg color.NRGBA) layout.Dimensions {
	height := gtx.Dp(unit.Dp(presetMenuRowHeight))
	return exact(gtx, width, height, func(gtx layout.Context) layout.Dimensions {
		return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if click.Hovered() {
				bg = color.NRGBA{R: min(bg.R+14, 255), G: min(bg.G+14, 255), B: min(bg.B+14, 255), A: bg.A}
			}
			size := image.Pt(width, height)
			radius := gtx.Dp(unit.Dp(5))
			paint.FillShape(gtx.Ops, bg, clip.RRect{
				Rect: image.Rectangle{Max: size},
				NE:   radius, SE: radius, SW: radius, NW: radius,
			}.Op(gtx.Ops))
			_ = layout.Inset{Left: unit.Dp(10), Right: unit.Dp(8), Top: unit.Dp(6), Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, th, text, 12, fg)
			})
			// Clickable hit areas are sized from the dimensions returned by the
			// content, not merely from the constraints. Return the complete row so
			// the full menu item—not only the text glyph bounds—is clickable.
			return layout.Dimensions{Size: size}
		})
	})
}

func presetMenuRow(gtx layout.Context, th *material.Theme, click *widget.Clickable, text string, width int, bg, fg color.NRGBA) layout.Dimensions {
	return exact(gtx, width, gtx.Dp(unit.Dp(presetMenuRowStride)), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return presetMenuItem(gtx, th, click, text, width, bg, fg)
		})
	})
}

func trashIcon(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	d := gtx.Dp(unit.Dp(18))
	scale := float32(d) / 18
	line := func(x1, y1, x2, y2 float32) {
		drawStrokeLine(gtx.Ops, col,
			f32.Pt(x1*scale, y1*scale),
			f32.Pt(x2*scale, y2*scale),
			max(1, scale*1.35),
		)
	}
	line(7, 3, 11, 3)
	line(4, 5, 14, 5)
	line(5.5, 6, 5.5, 15)
	line(12.5, 6, 12.5, 15)
	line(5.5, 15, 12.5, 15)
	line(8, 7.5, 8, 13)
	line(10, 7.5, 10, 13)
	return layout.Dimensions{Size: image.Pt(d, d)}
}

func presetDeleteMenuItem(gtx layout.Context, th *material.Theme, click *widget.Clickable, width int, armed bool) layout.Dimensions {
	height := gtx.Dp(unit.Dp(presetMenuRowHeight))
	return exact(gtx, width, height, func(gtx layout.Context) layout.Dimensions {
		return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			bg := color.NRGBA{R: 69, G: 38, B: 45, A: 255}
			fg := color.NRGBA{R: 245, G: 150, B: 155, A: 255}
			if armed {
				bg = redColor
				fg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			}
			if click.Hovered() {
				bg = color.NRGBA{R: min(bg.R+14, 255), G: min(bg.G+14, 255), B: min(bg.B+14, 255), A: bg.A}
			}
			size := image.Pt(width, height)
			radius := gtx.Dp(unit.Dp(5))
			paint.FillShape(gtx.Ops, bg, clip.RRect{
				Rect: image.Rectangle{Max: size},
				NE:   radius, SE: radius, SW: radius, NW: radius,
			}.Op(gtx.Ops))
			if armed {
				_ = layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return label(gtx, th, "SURE?", 9, fg)
				})
			} else {
				_ = layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return trashIcon(gtx, fg)
				})
			}
			return layout.Dimensions{Size: size}
		})
	})
}

func presetRecallMenuRow(gtx layout.Context, th *material.Theme, recallClick, deleteClick *widget.Clickable, text string, width int, deleteArmed bool) layout.Dimensions {
	return exact(gtx, width, gtx.Dp(unit.Dp(presetMenuRowStride)), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			deleteWidth := gtx.Dp(unit.Dp(48))
			gap := gtx.Dp(unit.Dp(4))
			recallWidth := width - deleteWidth - gap
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return presetMenuItem(gtx, th, recallClick, text, recallWidth, color.NRGBA{R: 43, G: 52, B: 67, A: 255}, fgColor)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return presetDeleteMenuItem(gtx, th, deleteClick, deleteWidth, deleteArmed)
				}),
			)
		})
	})
}

func layoutPresetNameEditor(gtx layout.Context, th *material.Theme, ed *widget.Editor, width int) layout.Dimensions {
	height := gtx.Dp(unit.Dp(30))
	return exact(gtx, width, height, func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(width, height)
		radius := gtx.Dp(unit.Dp(5))
		paint.FillShape(gtx.Ops, color.NRGBA{R: 38, G: 46, B: 60, A: 255}, clip.RRect{
			Rect: image.Rectangle{Max: size},
			NE:   radius, SE: radius, SW: radius, NW: radius,
		}.Op(gtx.Ops))
		return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8), Top: unit.Dp(6), Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			editor := material.Editor(th, ed, "Preset name (optional)")
			editor.TextSize = unit.Sp(11)
			editor.Color = fgColor
			editor.HintColor = mulAlpha(mutedColor, 150)
			return editor.Layout(gtx)
		})
	})
}

func presetMenuWidth(gtx layout.Context) int {
	width := gtx.Constraints.Min.X
	if width <= 0 {
		width = gtx.Constraints.Max.X
	}
	if width <= 0 {
		width = gtx.Dp(unit.Dp(320))
	}
	return width
}

func presetMenuDivider(gtx layout.Context, width int) layout.Dimensions {
	height := gtx.Dp(unit.Dp(1))
	paint.FillShape(gtx.Ops, mulAlpha(mutedColor, 90), clip.Rect(image.Rect(0, 0, width, height)).Op())
	return layout.Dimensions{Size: image.Pt(width, height)}
}

func (a *App) layoutPresetScrim(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, color.NRGBA{A: 92})
	// Keep the header interactive while a menu is open. In particular, clicking
	// Recall while Save is open should switch menus rather than being treated
	// as an outside-click dismissal. The mixer surface below the header remains
	// covered, so menu use cannot accidentally move a control underneath.
	return layout.Inset{Top: unit.Dp(50)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return a.presetScrimClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Min}
		})
	})
}

func (a *App) layoutPresetMenuOverlay(gtx layout.Context) layout.Dimensions {
	width := gtx.Dp(unit.Dp(360))
	if maxWidth := gtx.Constraints.Max.X - gtx.Dp(unit.Dp(20)); width > maxWidth {
		width = maxWidth
	}
	if width < gtx.Dp(unit.Dp(180)) {
		width = gtx.Constraints.Max.X - gtx.Dp(unit.Dp(20))
	}
	return layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(50), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
				return a.presetPanelClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return card(gtx, panelAltColor, func(gtx layout.Context) layout.Dimensions {
						return a.layoutPresetMenu(gtx)
					})
				})
			})
		})
	})
}

func (a *App) layoutPresetMenu(gtx layout.Context) layout.Dimensions {
	if a.presetMenu == presetMenuSave {
		return a.layoutSavePresetMenu(gtx)
	}
	return a.layoutRecallPresetMenu(gtx)
}

func (a *App) layoutSavePresetMenu(gtx layout.Context) layout.Dimensions {
	width := presetMenuWidth(gtx)
	listHeight := min(gtx.Dp(unit.Dp(presetMenuRowStride*mixer.PresetCount)), max(gtx.Dp(unit.Dp(102)), gtx.Constraints.Max.Y-gtx.Dp(unit.Dp(145))))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, a.th, "Save mixer preset", 15, fgColor) }),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "Store the currently synced mixer state in an app-local slot.", 10, mutedColor)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutPresetNameEditor(gtx, a.th, &a.presetNameEdit, width)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "Choose a slot to save or overwrite:", 10, mutedColor)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return exact(gtx, width, listHeight, func(gtx layout.Context) layout.Dimensions {
				list := material.List(a.th, &a.presetSaveList)
				list.Track.Color = color.NRGBA{R: 25, G: 31, B: 41, A: 255}
				list.Indicator.Color = mulAlpha(accentColor, 170)
				list.Indicator.HoverColor = accentColor
				return list.Layout(gtx, mixer.PresetCount, func(gtx layout.Context, slot int) layout.Dimensions {
					preset := mixer.Preset{}
					if a.presets != nil {
						preset = a.presets.Presets[slot]
					}
					fg := fgColor
					bg := color.NRGBA{R: 43, G: 52, B: 67, A: 255}
					if !preset.Used() {
						fg = mutedColor
						bg = color.NRGBA{R: 35, G: 42, B: 55, A: 255}
					}
					return presetMenuRow(gtx, a.th, &a.presetSaveClicks[slot], presetSlotLabel(slot, preset), width, bg, fg)
				})
			})
		}),
	)
}

func (a *App) layoutRecallPresetMenu(gtx layout.Context) layout.Dimensions {
	width := presetMenuWidth(gtx)
	used := make([]int, 0, mixer.PresetCount)
	if a.presets != nil {
		for slot := range a.presets.Presets {
			if a.presets.Presets[slot].Used() {
				used = append(used, slot)
			}
		}
	}
	rowsHeight := len(used) * gtx.Dp(unit.Dp(presetMenuRowStride))
	maxRowsHeight := max(gtx.Dp(unit.Dp(68)), gtx.Constraints.Max.Y-gtx.Dp(unit.Dp(170)))
	if rowsHeight > maxRowsHeight {
		rowsHeight = maxRowsHeight
	}

	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "Recall mixer preset", 15, fgColor)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "Replay an app-local preset to the mixer. +48V is never recalled.", 10, mutedColor)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
	}
	if len(used) == 0 {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "No app-local presets saved yet.", 11, mutedColor)
		}))
	} else {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return exact(gtx, width, rowsHeight, func(gtx layout.Context) layout.Dimensions {
				list := material.List(a.th, &a.presetRecallList)
				list.Track.Color = color.NRGBA{R: 25, G: 31, B: 41, A: 255}
				list.Indicator.Color = mulAlpha(accentColor, 170)
				list.Indicator.HoverColor = accentColor
				return list.Layout(gtx, len(used), func(gtx layout.Context, index int) layout.Dimensions {
					slot := used[index]
					preset := a.presets.Presets[slot]
					return presetRecallMenuRow(gtx, a.th, &a.presetRecallClick[slot], &a.presetDeleteClick[slot], presetSlotLabel(slot, preset), width, a.presetDeleteArmed && a.presetDeleteSlot == slot)
				})
			})
		}))
	}
	children = append(children,
		layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return presetMenuDivider(gtx, width) }),
		layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			labelText := "Defaults"
			bg := color.NRGBA{R: 83, G: 39, B: 45, A: 255}
			if a.defaultsArmed {
				labelText = "Confirm DEFAULTS"
				bg = redColor
			}
			return presetMenuItem(gtx, a.th, &a.defaultsClick, labelText, width, bg, fgColor)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, a.th, "Defaults sends the mixer reset program change and requires confirmation.", 9, mutedColor)
		}),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (a *App) layoutHeader(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		actionButton := func(gtx layout.Context, click *widget.Clickable, text string) layout.Dimensions {
			btn := material.Button(a.th, click, text)
			btn.Inset = layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(9), Right: unit.Dp(9)}
			return btn.Layout(gtx)
		}
		bluetoothLabel := "Connect BT"
		if a.bleState == syncer.BLEConnected {
			bluetoothLabel = "Disconnect BT"
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(a.th, unit.Sp(20), "OpenFlow8")
				lbl.Color = fgColor
				return lbl.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tabButton(gtx, 0, "Mixer") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tabButton(gtx, 1, "Sends") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tabButton(gtx, 2, "EQ") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tabButton(gtx, 3, "FX") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tabButton(gtx, 4, "About") }),
			layout.Flexed(1, layout.Spacer{}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return actionButton(gtx, &a.bluetoothClick, bluetoothLabel)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return actionButton(gtx, &a.syncClick, "Sync now") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return actionButton(gtx, &a.reconnectClick, "Reconnect MIDI")
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return actionButton(gtx, &a.saveClick, "Save ▾") }),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return actionButton(gtx, &a.recallClick, "Recall ▾") }),
		)
	})
}

func (a *App) tabButton(gtx layout.Context, page int, label string) layout.Dimensions {
	btn := material.Button(a.th, &a.tabClicks[page], label)
	btn.Inset = layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}
	if a.page != page {
		btn.Background = panelAltColor
		btn.Color = mutedColor
	}
	return btn.Layout(gtx)
}

func (a *App) footerStatusText() string {
	text := a.syncStatus
	if a.bleState == syncer.BLEScanning || a.bleState == syncer.BLEDisconnected {
		text = "BLE control pairing: MENU → BT PAIRING → PAIR APP. USB MIDI carries control and state dumps."
		if a.bleDetail != "" {
			text += "  BT: " + a.bleDetail
		}
	}
	if a.managerErr != nil {
		text += "  Sync input: " + a.managerErr.Error()
	}
	if a.saveError != nil {
		text += "  Save error: " + a.saveError.Error()
	}
	if a.presetError != nil {
		text += "  Preset error: " + a.presetError.Error()
	}
	return text
}

func (a *App) layoutFooter(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(a.th, unit.Sp(11), a.footerStatusText())
				lbl.Color = mutedColor
				lbl.MaxLines = 1
				return lbl.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				status := "● USB offline"
				statusColor := redColor
				if a.midiError == nil && a.midi != nil {
					status = "● USB MIDI"
					statusColor = greenColor
				}
				lbl := material.Label(a.th, unit.Sp(12), status)
				lbl.Color = statusColor
				return lbl.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				status := "● BT offline"
				statusColor := redColor
				switch a.bleState {
				case syncer.BLEConnected:
					status = "● BT realtime"
					statusColor = greenColor
				case syncer.BLEScanning:
					status = "● BT scanning"
					statusColor = amberColor
				case syncer.BLEOff:
					status = "● BT off"
					statusColor = mutedColor
				}
				lbl := material.Label(a.th, unit.Sp(12), status)
				lbl.Color = statusColor
				return lbl.Layout(gtx)
			}),
		)
	})
}

func truncateName(name string, maxRunes int) string {
	runes := []rune(name)
	if len(runes) <= maxRunes {
		return name
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}

func effectiveChannelName(ch *mixer.Channel) string {
	if ch.CustomName != "" {
		return ch.CustomName
	}
	return ch.Name
}

func channelDisplayName(idx int, ch *mixer.Channel) string {
	name := effectiveChannelName(ch)
	if name == "" {
		return mixer.ChannelNames[idx]
	}
	return mixer.ChannelNames[idx] + " · " + truncateName(name, 14)
}

func busDisplayName(idx int, bus *mixer.Bus) string {
	if bus.CustomName == "" {
		return mixer.BusNames[idx]
	}
	return mixer.BusNames[idx] + " · " + truncateName(bus.CustomName, 14)
}

func (a *App) sendDisplayName(send int) string {
	busIdx := send + 1
	if busIdx < len(a.state.Buses) && a.state.Buses[busIdx].CustomName != "" {
		return truncateName(a.state.Buses[busIdx].CustomName, 16)
	}
	return mixer.SendNames[send]
}

func configureNameEditor(ed *widget.Editor, value string) {
	ed.SingleLine = true
	ed.Submit = true
	ed.MaxLen = 18
	ed.SetText(value)
}

func layoutNameEditor(gtx layout.Context, th *material.Theme, ed *widget.Editor, target *string, hint string, width int, changed func()) layout.Dimensions {
	height := gtx.Dp(unit.Dp(24))
	return exact(gtx, width, height, func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(width, height)
		radius := gtx.Dp(unit.Dp(4))
		paint.FillShape(gtx.Ops, color.NRGBA{R: 38, G: 46, B: 60, A: 255}, clip.RRect{
			Rect: image.Rectangle{Max: size},
			NE:   radius, SE: radius, SW: radius, NW: radius,
		}.Op(gtx.Ops))
		dims := layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6), Top: unit.Dp(4), Bottom: unit.Dp(3)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			editor := material.Editor(th, ed, hint)
			editor.TextSize = unit.Sp(10)
			editor.Color = fgColor
			editor.HintColor = mulAlpha(mutedColor, 150)
			return editor.Layout(gtx)
		})
		if ed.Text() != *target {
			*target = ed.Text()
			if changed != nil {
				changed()
			}
		}
		return dims
	})
}

func fixedHeight(gtx layout.Context, height unit.Dp, w layout.Widget) layout.Dimensions {
	px := gtx.Dp(height)
	dims := w(gtx)
	if dims.Size.Y < px {
		dims.Size.Y = px
	}
	return dims
}

func blankRow(height unit.Dp) layout.Widget {
	return layout.Spacer{Height: height}.Layout
}

func busPanelColor(idx int) color.NRGBA {
	switch idx {
	case 0:
		return color.NRGBA{R: 48, G: 31, B: 37, A: 255}
	case 1, 2:
		return color.NRGBA{R: 50, G: 38, B: 27, A: 255}
	default:
		return color.NRGBA{R: 42, G: 32, B: 57, A: 255}
	}
}

func layoutAboutMark(gtx layout.Context) layout.Dimensions {
	d := gtx.Dp(unit.Dp(96))
	size := image.Pt(d, d)
	center := f32.Point{X: float32(d) / 2, Y: float32(d) / 2}
	outerRadius := float32(d)/2 - 4
	bodyRadius := outerRadius - 10
	paint.FillShape(gtx.Ops, panelAltColor, clip.Ellipse(image.Rect(2, 2, d-2, d-2)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, color.NRGBA{R: 40, G: 48, B: 62, A: 255}, clip.Ellipse(image.Rect(11, 11, d-11, d-11)).Op(gtx.Ops))
	for i := 0; i < 12; i++ {
		angle := -135 + float32(i)*270/11
		col := mulAlpha(mutedColor, 135)
		if i == 8 {
			col = accentColor
		}
		drawStrokeLine(gtx.Ops, col,
			knobPolar(center, outerRadius-1, angle),
			knobPolar(center, outerRadius+3, angle),
			1.8,
		)
	}
	drawStrokeLine(gtx.Ops, fgColor, center, knobPolar(center, bodyRadius, 65), 5)
	capRect := image.Rect(d/2-6, d/2-6, d/2+6, d/2+6)
	paint.FillShape(gtx.Ops, accentColor, clip.Ellipse(capRect).Op(gtx.Ops))
	return layout.Dimensions{Size: size}
}

func (a *App) layoutAbout(gtx layout.Context) layout.Dimensions {
	width := min(gtx.Dp(unit.Dp(760)), gtx.Constraints.Max.X)
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
			return card(gtx, panelColor, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(layoutAboutMark),
					layout.Rigid(layout.Spacer{Width: unit.Dp(18)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, a.th, "OpenFlow8", 24, fgColor) }),
							layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "Unofficial open-source desktop control app for the Behringer FLOW 8 digital mixer on Linux.", 13, fgColor)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "This is an independent, community-developed project and is not affiliated with, endorsed by, or supported by Behringer or Music Tribe.", 12, amberColor)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "License: GNU General Public License v3.0 only (GPL-3.0-only).", 11, mutedColor)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "Copyright (C) 2026 Conrad Smith and OpenFlow8 contributors.", 11, mutedColor)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "Source: https://github.com/thesle/openflow8", 11, mutedColor)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, a.th, "Protocol information is community reverse engineering and may change with mixer firmware.", 11, mutedColor)
							}),
						)
					}),
				)
			})
		})
	})
}

func (a *App) layoutMixer(gtx layout.Context) layout.Dimensions {
	count := mixer.ChannelCount + mixer.BusCount
	list := material.List(a.th, &a.mixerList)
	list.AnchorStrategy = material.Occupy
	list.Track.Color = color.NRGBA{R: 25, G: 31, B: 41, A: 255}
	list.Indicator.Color = mulAlpha(accentColor, 170)
	list.Indicator.HoverColor = accentColor
	return list.Layout(gtx, count, func(gtx layout.Context, index int) layout.Dimensions {
		if index < mixer.ChannelCount {
			return a.layoutChannelStrip(gtx, index)
		}
		return a.layoutBusStrip(gtx, index-mixer.ChannelCount)
	})
}

func (a *App) layoutChannelStrip(gtx layout.Context, idx int) layout.Dimensions {
	ch := &a.state.Channels[idx]
	w := &a.channels[idx]
	if w.mute.Clicked(gtx) {
		ch.Mute = !ch.Mute
		if ch.Mute {
			a.sendCC(idx, 5, 127)
		} else {
			a.sendCC(idx, 5, 0)
		}
		a.controlChanged()
	}
	if w.solo.Clicked(gtx) {
		ch.Solo = !ch.Solo
		if ch.Solo {
			a.sendCC(idx, 6, 127)
		} else {
			a.sendCC(idx, 6, 0)
		}
		a.controlChanged()
	}
	if idx < 2 {
		if w.phantomArmed && gtx.Now.Sub(w.phantomArmedAt) > 1500*time.Millisecond {
			w.phantomArmed = false
		}
		if w.phantom.Clicked(gtx) {
			if w.phantomArmed {
				ch.Phantom = !ch.Phantom
				if ch.Phantom {
					a.sendCC(idx, 12, 127)
				} else {
					a.sendCC(idx, 12, 0)
				}
				a.controlChanged()
				if a.manager != nil {
					a.manager.RequestSync()
				}
				w.phantomArmed = false
			} else {
				w.phantomArmed = true
				w.phantomArmedAt = gtx.Now
				gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(1500 * time.Millisecond)})
			}
			gtx.Execute(op.InvalidateCmd{})
			a.invalidate()
		}
	}

	width := gtx.Dp(unit.Dp(122))
	return layout.Inset{Right: unit.Dp(5)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
			return card(gtx, panelColor, func(gtx layout.Context) layout.Dimensions {
				children := []layout.FlexChild{
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 18, func(gtx layout.Context) layout.Dimensions {
							return label(gtx, a.th, mixer.ChannelNames[idx], 13, fgColor)
						})
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						hint := ch.Name
						if hint == "" {
							hint = "custom name"
						}
						return layoutNameEditor(gtx, a.th, &w.nameEdit, &ch.CustomName, hint, width-gtx.Dp(18), a.metadataChanged)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 24, func(gtx layout.Context) layout.Dimensions {
							row := []layout.FlexChild{
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return smallToggle(gtx, a.th, &w.mute, "M", ch.Mute, redColor)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return smallToggle(gtx, a.th, &w.solo, "S", ch.Solo, greenColor)
								}),
							}
							if idx < 2 {
								phantomText := "48V"
								if w.phantomArmed {
									phantomText = "SURE?"
								}
								row = append(row,
									layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return smallToggle(gtx, a.th, &w.phantom, phantomText, ch.Phantom || w.phantomArmed, amberColor)
									}),
								)
							}
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, row...)
						})
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
				}

				if idx == 6 {
					children = append(children, layout.Rigid(blankRow(84)))
				} else {
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 84, func(gtx layout.Context) layout.Dimensions {
							return labeledGainKnob(gtx, a.th, &w.gain, "Gain", mixer.FormatGain(ch.Gain), width-gtx.Dp(18))
						})
					}))
				}

				children = append(children,
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return labeledVSlider(gtx, a.th, &w.level, "Level", mixer.FormatLevel(ch.Level), width)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 42, func(gtx layout.Context) layout.Dimensions {
							return labeledHSlider(gtx, a.th, &w.balance, "Pan/Bal", mixer.FormatPan(ch.Balance), width-gtx.Dp(18))
						})
					}),
				)

				if idx == 6 {
					children = append(children,
						layout.Rigid(blankRow(42)),
						layout.Rigid(blankRow(42)),
					)
				} else {
					children = append(children,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return fixedHeight(gtx, 42, func(gtx layout.Context) layout.Dimensions {
								return labeledHSlider(gtx, a.th, &w.compressor, "Comp", mixer.FormatPercent(ch.Compressor), width-gtx.Dp(18))
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return fixedHeight(gtx, 42, func(gtx layout.Context) layout.Dimensions {
								return labeledHSlider(gtx, a.th, &w.lowCut, "Low cut", mixer.FormatLowCut(ch.LowCut), width-gtx.Dp(18))
							})
						}),
					)
				}
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, children...)
			})
		})
	})
}

func (a *App) layoutBusStrip(gtx layout.Context, idx int) layout.Dimensions {
	bus := &a.state.Buses[idx]
	w := &a.buses[idx]
	width := gtx.Dp(unit.Dp(126))
	return layout.Inset{Right: unit.Dp(5)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
			return card(gtx, busPanelColor(idx), func(gtx layout.Context) layout.Dimensions {
				children := []layout.FlexChild{
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 18, func(gtx layout.Context) layout.Dimensions {
							return label(gtx, a.th, mixer.BusNames[idx], 14, fgColor)
						})
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if idx == 0 {
							return layout.Spacer{Height: unit.Dp(24)}.Layout(gtx)
						}
						return layoutNameEditor(gtx, a.th, &w.nameEdit, &bus.CustomName, "custom name", width-gtx.Dp(18), a.metadataChanged)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
					layout.Rigid(blankRow(24)),
					layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if idx != 0 {
							return blankRow(84)(gtx)
						}
						return fixedHeight(gtx, 84, func(gtx layout.Context) layout.Dimensions {
							return labeledPhonesKnob(gtx, a.th, &w.phones, "Phones", mixer.FormatLevel(a.state.PhonesLevel), width-gtx.Dp(18))
						})
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return labeledVSlider(gtx, a.th, &w.level, "Output", mixer.FormatLevel(bus.Level), width)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
				}

				if idx == 0 {
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 42, func(gtx layout.Context) layout.Dimensions {
							return labeledHSlider(gtx, a.th, &w.balance, "Balance", mixer.FormatPan(bus.Balance), width-gtx.Dp(18))
						})
					}))
				} else {
					children = append(children, layout.Rigid(blankRow(42)))
				}

				if idx < 3 {
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return fixedHeight(gtx, 42, func(gtx layout.Context) layout.Dimensions {
							return labeledHSlider(gtx, a.th, &w.limiter, "Limiter", mixer.FormatLimiter(bus.Limiter), width-gtx.Dp(18))
						})
					}))
				} else {
					children = append(children, layout.Rigid(blankRow(42)))
				}
				children = append(children, layout.Rigid(blankRow(42)))
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, children...)
			})
		})
	})
}

func (a *App) layoutSends(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, a.th, "Channel sends", 18, fgColor)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return a.sendsList.Layout(gtx, mixer.ChannelCount, func(gtx layout.Context, index int) layout.Dimensions {
				return a.layoutSendRow(gtx, index)
			})
		}),
	)
}

func (a *App) layoutSendRow(gtx layout.Context, idx int) layout.Dimensions {
	ch := &a.state.Channels[idx]
	return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return card(gtx, panelColor, func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return fixedWidth(gtx, gtx.Dp(unit.Dp(86)), func(gtx layout.Context) layout.Dimensions {
						return label(gtx, a.th, channelDisplayName(idx, ch), 13, fgColor)
					})
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			}
			for send := 0; send < 4; send++ {
				s := send
				children = append(children,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return sendCell(gtx, a.th, &a.channels[idx].sends[s], a.sendDisplayName(s), mixer.FormatLevel(ch.Sends[s]))
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				)
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func sendCell(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string) layout.Dimensions {
	width := gtx.Dp(unit.Dp(150))
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 11, mutedColor) }),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 11, fgColor) }),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, width, gtx.Dp(unit.Dp(26)), func(gtx layout.Context) layout.Dimensions {
					return s.layout(gtx, th, layout.Horizontal)
				})
			}),
		)
	})
}

func channelEQCell(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value, frequency string) layout.Dimensions {
	width := gtx.Dp(unit.Dp(150))
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 11, mutedColor) }),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 11, fgColor) }),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, width, gtx.Dp(unit.Dp(24)), func(gtx layout.Context) layout.Dimensions {
					return s.layout(gtx, th, layout.Horizontal)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, frequency, 10, mutedColor) }),
		)
	})
}

func eqFrequencyLabel(hz int, fallback string) string {
	if hz == 0 {
		return fallback
	}
	return mixer.FormatFrequency(hz)
}

func (a *App) layoutEQ(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, a.th, "EQ", 18, fgColor)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			rows := mixer.ChannelCount + 3
			return a.eqList.Layout(gtx, rows, func(gtx layout.Context, index int) layout.Dimensions {
				if index < mixer.ChannelCount {
					return a.layoutChannelEQRow(gtx, index)
				}
				return a.layoutBusEQRow(gtx, index-mixer.ChannelCount)
			})
		}),
	)
}

func (a *App) layoutChannelEQRow(gtx layout.Context, idx int) layout.Dimensions {
	ch := &a.state.Channels[idx]
	return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return card(gtx, panelColor, func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return fixedWidth(gtx, gtx.Dp(unit.Dp(86)), func(gtx layout.Context) layout.Dimensions {
						return label(gtx, a.th, channelDisplayName(idx, ch), 13, fgColor)
					})
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			}
			for band := 0; band < 4; band++ {
				b := band
				children = append(children,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return channelEQCell(gtx, a.th, &a.channels[idx].eq[b], mixer.EQBandNames[b], mixer.FormatEQ(ch.EQ[b]), eqFrequencyLabel(ch.EQFrequency[b], "—"))
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				)
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func (a *App) layoutBusEQRow(gtx layout.Context, idx int) layout.Dimensions {
	bus := &a.state.Buses[idx]
	return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return card(gtx, busPanelColor(idx), func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return fixedWidth(gtx, gtx.Dp(unit.Dp(86)), func(gtx layout.Context) layout.Dimensions {
						return label(gtx, a.th, busDisplayName(idx, bus)+" EQ", 13, fgColor)
					})
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			}
			for band := 0; band < 9; band++ {
				b := band
				children = append(children,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return compactEQCell(gtx, a.th, &a.buses[idx].eq[b], eqFrequencyLabel(bus.EQFrequency[b], mixer.NineBandNames[b]+" Hz"), mixer.FormatEQ(bus.EQ[b]))
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
				)
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func compactEQCell(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string) layout.Dimensions {
	width := gtx.Dp(unit.Dp(82))
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 10, mutedColor) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, width, gtx.Dp(unit.Dp(24)), func(gtx layout.Context) layout.Dimensions {
					return s.layout(gtx, th, layout.Horizontal)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 10, fgColor) }),
		)
	})
}

func (a *App) layoutFX(gtx layout.Context) layout.Dimensions {
	for slot := 0; slot < 2; slot++ {
		s := slot
		fx := &a.state.FX[s]
		w := &a.fx[s]
		if w.presetDown.Clicked(gtx) && fx.Preset > 0 {
			fx.Preset--
			a.sendProgram(13+s, fx.Preset+1)
			a.controlChanged()
		}
		if w.presetUp.Clicked(gtx) && fx.Preset < 15 {
			fx.Preset++
			a.sendProgram(13+s, fx.Preset+1)
			a.controlChanged()
		}
		if w.param2.Clicked(gtx) {
			if fx.Param2 == 0 {
				fx.Param2 = 1
				a.sendCC(13+s, 2, 127)
			} else {
				fx.Param2 = 0
				a.sendCC(13+s, 2, 0)
			}
			a.controlChanged()
		}
	}
	if a.fxMuteClick.Clicked(gtx) {
		a.state.FXMuted = !a.state.FXMuted
		if a.state.FXMuted {
			a.sendCC(15, 1, 127)
		} else {
			a.sendCC(15, 1, 0)
		}
		a.controlChanged()
	}
	if a.tapTempoClick.Clicked(gtx) {
		_ = a.midi.SendNoteOn(15, 0, 127)
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, a.th, "FX slots", 18, fgColor)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.layoutFXSlot(gtx, 0) }),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.layoutFXSlot(gtx, 1) }),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return card(gtx, panelColor, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return smallToggle(gtx, a.th, &a.fxMuteClick, "Mute both FX sends", a.state.FXMuted, redColor)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return material.Button(a.th, &a.tapTempoClick, "Tap tempo").Layout(gtx)
					}),
				)
			})
		}),
	)
}

func (a *App) layoutFXSlot(gtx layout.Context, slot int) layout.Dimensions {
	fx := &a.state.FX[slot]
	w := &a.fx[slot]
	width := gtx.Dp(unit.Dp(350))
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return card(gtx, busPanelColor(slot+3), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, a.th, busDisplayName(slot+3, &a.state.Buses[slot+3]), 16, fgColor)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Button(a.th, &w.presetDown, "−").Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return label(gtx, a.th, fmt.Sprintf("Preset %d", fx.Preset+1), 18, fgColor)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return material.Button(a.th, &w.presetUp, "+").Layout(gtx) }),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return labeledHSlider(gtx, a.th, &w.param1, "Parameter 1", mixer.FormatPercent(fx.Param1), width-gtx.Dp(30))
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, a.th, "Parameter 2", 12, mutedColor) }),
						layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return smallToggle(gtx, a.th, &w.param2, map[bool]string{true: "Value B", false: "Value A"}[fx.Param2 != 0], fx.Param2 != 0, accentColor)
						}),
					)
				}),
			)
		})
	})
}

func (a *App) sendProgram(channel, program int) {
	if err := a.midi.SendProgramChange(channel, program); err != nil {
		a.midiError = err
	} else {
		a.midiError = nil
	}
}

func layoutGainScale(gtx layout.Context, th *material.Theme, width int) layout.Dimensions {
	height := gtx.Dp(unit.Dp(13))
	size := image.Pt(width, height)
	for _, db := range []float64{-20, 0, 20, 40, 60} {
		norm := (db + 20) / 80
		x := int(norm*float64(width-1) + 0.5)
		paint.FillShape(gtx.Ops, mutedColor, clip.Rect(image.Rect(x, 0, x+1, gtx.Dp(unit.Dp(4)))).Op())
	}
	for _, tick := range []struct {
		db   float64
		text string
	}{
		{-20, "-20"},
		{0, "0"},
		{60, "+60"},
	} {
		norm := (tick.db + 20) / 80
		x := int(norm*float64(width-1)+0.5) - gtx.Dp(unit.Dp(7))
		if x < 0 {
			x = 0
		}
		if x > width-gtx.Dp(unit.Dp(18)) {
			x = width - gtx.Dp(unit.Dp(18))
		}
		trans := op.Offset(image.Pt(x, gtx.Dp(unit.Dp(4)))).Push(gtx.Ops)
		lbl := material.Label(th, unit.Sp(7), tick.text)
		lbl.Color = mutedColor
		lbl.Layout(gtx)
		trans.Pop()
	}
	return layout.Dimensions{Size: size}
}

func layoutPhonesScale(gtx layout.Context, th *material.Theme, width int) layout.Dimensions {
	height := gtx.Dp(unit.Dp(13))
	size := image.Pt(width, height)
	for _, db := range []float64{-70, -40, -10, 0, 10} {
		norm := mixer.FaderPositionForDB(db)
		x := int(norm*float64(width-1) + 0.5)
		tickColor := mutedColor
		tickWidth := 1
		if db == 0 {
			tickColor = accentColor
			tickWidth = 2
		}
		paint.FillShape(gtx.Ops, tickColor, clip.Rect(image.Rect(x, 0, x+tickWidth, gtx.Dp(unit.Dp(4)))).Op())
	}
	for _, tick := range []struct {
		db   float64
		text string
	}{
		{-70, "-70"},
		{10, "+10"},
	} {
		norm := (tick.db + 70) / 80
		x := int(norm*float64(width-1)+0.5) - gtx.Dp(unit.Dp(7))
		if x < 0 {
			x = 0
		}
		if x > width-gtx.Dp(unit.Dp(18)) {
			x = width - gtx.Dp(unit.Dp(18))
		}
		trans := op.Offset(image.Pt(x, gtx.Dp(unit.Dp(4)))).Push(gtx.Ops)
		lbl := material.Label(th, unit.Sp(7), tick.text)
		lbl.Color = mutedColor
		lbl.Layout(gtx)
		trans.Pop()
	}
	return layout.Dimensions{Size: size}
}

func labeledKnob(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string, width int, scale func(layout.Context, *material.Theme, int) layout.Dimensions) layout.Dimensions {
	knobSize := gtx.Dp(unit.Dp(52))
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 10, mutedColor) }),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 10, fgColor) }),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, knobSize, knobSize, func(gtx layout.Context) layout.Dimensions {
					return s.layoutKnob(gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, width, gtx.Dp(unit.Dp(13)), func(gtx layout.Context) layout.Dimensions {
					return scale(gtx, th, width)
				})
			}),
		)
	})
}

func labeledGainKnob(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string, width int) layout.Dimensions {
	return labeledKnob(gtx, th, s, name, value, width, layoutGainScale)
}

func labeledPhonesKnob(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string, width int) layout.Dimensions {
	return labeledKnob(gtx, th, s, name, value, width, layoutPhonesScale)
}

func layoutLevelScale(gtx layout.Context, th *material.Theme, height int) layout.Dimensions {
	width := gtx.Dp(unit.Dp(29))
	size := image.Pt(width, height)
	margin := gtx.Dp(unit.Dp(9))
	travel := height - 2*margin
	if travel <= 0 {
		return layout.Dimensions{Size: size}
	}
	marks := []float64{10, 0, -10, -20, -30, -40, -50, -60, -70}
	lastTickY := -1000
	lastLabelY := -1000
	minTickSpacing := gtx.Dp(unit.Dp(7))
	minLabelSpacing := gtx.Dp(unit.Dp(13))
	showLabels := travel >= gtx.Dp(unit.Dp(100))
	for _, db := range marks {
		norm := mixer.FaderPositionForDB(db)
		y := margin + int((1-norm)*float64(travel)+0.5)
		required := db == 10 || db == 0 || db == -70
		if !required && y-lastTickY < minTickSpacing {
			continue
		}
		lastTickY = y
		tickWidth := gtx.Dp(unit.Dp(5))
		tickHeight := 1
		tickColor := mutedColor
		if db == 0 {
			tickWidth = gtx.Dp(unit.Dp(8))
			tickHeight = 2
			tickColor = accentColor
		}
		paint.FillShape(gtx.Ops, tickColor, clip.Rect(image.Rect(0, y, tickWidth, y+tickHeight)).Op())
		if !showLabels || (!required && y-lastLabelY < minLabelSpacing) {
			continue
		}
		lastLabelY = y
		textY := y - gtx.Dp(unit.Dp(5))
		if textY < 0 {
			textY = 0
		}
		if textY > height-gtx.Dp(unit.Dp(10)) {
			textY = height - gtx.Dp(unit.Dp(10))
		}
		scaleText := fmt.Sprintf("%.0f", db)
		if db == 10 {
			scaleText = "+10"
		}
		trans := op.Offset(image.Pt(gtx.Dp(unit.Dp(10)), textY)).Push(gtx.Ops)
		lbl := material.Label(th, unit.Sp(8), scaleText)
		lbl.Color = mutedColor
		if db == 0 {
			lbl.Color = accentColor
		}
		lbl.Layout(gtx)
		trans.Pop()
	}
	return layout.Dimensions{Size: size}
}

func labeledVSlider(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string, width int) layout.Dimensions {
	scaleWidth := gtx.Dp(unit.Dp(29))
	sliderWidth := width - scaleWidth - gtx.Dp(unit.Dp(2))
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 11, mutedColor) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			height := gtx.Constraints.Max.Y
			if height < 1 {
				height = 1
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return exact(gtx, scaleWidth, height, func(gtx layout.Context) layout.Dimensions {
						return layoutLevelScale(gtx, th, height)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return exact(gtx, sliderWidth, height, func(gtx layout.Context) layout.Dimensions {
						return s.layout(gtx, th, layout.Vertical)
					})
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 11, fgColor) }),
	)
}

func labeledHSlider(gtx layout.Context, th *material.Theme, s *sliderBinding, name, value string, width int) layout.Dimensions {
	return fixedWidth(gtx, width, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, name, 10, mutedColor) }),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, th, value, 10, fgColor) }),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return exact(gtx, width, gtx.Dp(unit.Dp(22)), func(gtx layout.Context) layout.Dimensions {
					return s.layout(gtx, th, layout.Horizontal)
				})
			}),
		)
	})
}

func smallToggle(gtx layout.Context, th *material.Theme, click *widget.Clickable, text string, active bool, activeColor color.NRGBA) layout.Dimensions {
	btn := material.Button(th, click, text)
	btn.CornerRadius = unit.Dp(4)
	btn.TextSize = unit.Sp(11)
	btn.Inset = layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(6)}
	if active {
		btn.Background = activeColor
		btn.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	} else {
		btn.Background = color.NRGBA{R: 48, G: 56, B: 68, A: 255}
		btn.Color = mutedColor
	}
	return btn.Layout(gtx)
}

func label(gtx layout.Context, th *material.Theme, txt string, size unit.Sp, col color.NRGBA) layout.Dimensions {
	lbl := material.Label(th, size, txt)
	lbl.Color = col
	return lbl.Layout(gtx)
}

func fixedWidth(gtx layout.Context, width int, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.X = width
	gtx.Constraints.Max.X = width
	return w(gtx)
}

func exact(gtx layout.Context, width, height int, w layout.Widget) layout.Dimensions {
	gtx.Constraints = layout.Exact(image.Pt(width, height))
	return w(gtx)
}

func card(gtx layout.Context, bg color.NRGBA, content layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			r := gtx.Dp(unit.Dp(7))
			paint.FillShape(gtx.Ops, bg, clip.RRect{
				Rect: image.Rectangle{Max: size},
				SE:   r, SW: r, NW: r, NE: r,
			}.Op(gtx.Ops))
			return layout.Dimensions{Size: size}
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(8)).Layout(gtx, content)
		},
	)
}
