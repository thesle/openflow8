# OpenFlow8

**Unofficial open-source desktop control app for the Behringer FLOW 8 digital
mixer on Linux (Windows & macOS planned). Control faders, EQ, and routing over
USB MIDI, with Bluetooth LE state synchronization, without requiring the
Android/iOS app.**

> **This is an independent, community-developed project and is not affiliated
> with, endorsed by, or supported by Behringer or Music Tribe.**

OpenFlow8 is written in Go using the [Gio](https://gioui.org/) immediate-mode
UI toolkit. It uses the native Linux ALSA sequencer for MIDI and BlueZ/D-Bus
for Bluetooth LE. No MIDI daemon, Electron runtime, or mobile-app emulator is
required.

## Project status

Linux is the supported platform today. The codebase is structured so Windows
and macOS support can be added later, but the MIDI implementation is currently
Linux/ALSA-specific. Bluetooth synchronization also depends on working BlueZ
access.

The FLOW 8 control protocol is reverse engineered rather than officially
published in full. OpenFlow8 is tested against real hardware, but undocumented
behavior may change with mixer firmware. See [PROTOCOL.md](PROTOCOL.md) for the
current protocol documentation, provenance, limitations, and safety notes.

## Features

- Input channel strips for Ch 1-4, Ch 5/6, Ch 7/8, and USB/BT
  - level, gain, pan/balance, compressor, low cut, mute, and solo
  - locally editable display names
  - deliberately confirmed +48V phantom controls on Ch 1 and Ch 2
- Output strips for Main, Monitor 1, Monitor 2, FX 1, and FX 2
  - output levels, Main balance, limiters where supported
  - color-coded Main/Monitor/FX sections
  - Phones output level knob above the Main fader, written over Bluetooth LE
- Sends matrix for Mon 1, Mon 2, FX 1, and FX 2
- 4-band input EQ and 9-band Main/Mon EQ
  - synchronized parametric frequency labels
  - EQ gain editing
- FX preset, parameter, FX mute, and tap-tempo controls
- Near-realtime mixer-state synchronization
  - persistent BLE control session
  - parameter-change notifications are debounced
  - full SysEx state is fetched over USB MIDI after changes
  - automatic Bluetooth reconnect
- App-local preset system
  - 15 named preset slots
  - quick Save/Recall dropdowns in the header
  - preset deletion with a confirmation step
  - confirmed Defaults reset pinned at the bottom of Recall
  - +48V phantom power is never recalled automatically
- Control ergonomics
  - dB scales on faders and gain controls
  - draggable rotary gain/Phones knobs
  - mouse-wheel adjustment for the control under the pointer
  - double-click reset: levels and gain to 0 dB, pan/EQ to center
  - console-style nonlinear fader taper with finer control around unity gain
  - fader throw scales with window height for fine adjustment
  - horizontal scrolling when strips do not fit
- Persistent state in `~/.config/openflow8/state.json` and presets in
  `~/.config/openflow8/presets.json`
  - older `~/.config/flow8-mixer/` files are still read as a migration
    fallback; new writes use the OpenFlow8 directory

## Download and run the AppImage

Download `OpenFlow8-x86_64.AppImage` from the
[GitHub releases page](https://github.com/thesle/openflow8/releases), then:

```sh
chmod +x OpenFlow8-x86_64.AppImage
./OpenFlow8-x86_64.AppImage
```

The AppImage is built for x86_64 Linux. Like most graphical AppImages, it still
expects a normal desktop Linux environment with the system graphics, X11 or
Wayland, ALSA, and Bluetooth libraries. The reference build is produced on a
system with glibc 2.39, so older distributions may need a source build instead.

If the host has no working FUSE setup, AppImages can normally still be started
with:

```sh
./OpenFlow8-x86_64.AppImage --appimage-extract-and-run
```

## Hardware setup

1. Connect the FLOW 8 to the computer with USB and power it on.
2. Start OpenFlow8. USB MIDI should appear as green in the bottom-right status
   area.
3. For realtime synchronization, enable **MENU → BT PAIRING → PAIR APP** on the
   mixer. This is different from **PAIR AUDIO**.
4. Wait for **BT realtime** in the bottom-right status area. The bottom-left
   line shows pairing instructions only while a Bluetooth connection attempt
   is in progress.

Only one BLE application central can control the mixer at a time. If the phone
app is connected, disconnect it first. The header **Connect BT / Disconnect
BT** button can retry or release the Bluetooth session. **Sync now** manually
requests a full mixer state dump.

USB MIDI remains useful without Bluetooth: OpenFlow8 can still send controls,
but it cannot discover changes made elsewhere until a BLE-triggered state sync
is available.

## Build from source

Go 1.27 or later is required by `go.mod`. Native development headers are needed
for ALSA and the Gio Linux backends.

Debian/Ubuntu/Linux Mint:

```sh
sudo apt install golang-go libasound2-dev libegl1-mesa-dev libwayland-dev \
  libxkbcommon-dev libxkbcommon-x11-dev libx11-xcb-dev libxcursor-dev \
  libxfixes-dev
```

Fedora:

```sh
sudo dnf install golang alsa-lib-devel mesa-libEGL-devel wayland-devel \
  libxkbcommon-devel libxkbcommon-x11-devel libX11-xcb-devel libXcursor-devel \
  libXfixes-devel
```

Then:

```sh
git clone https://github.com/thesle/openflow8.git
cd openflow8
make build
./build/bin/openflow8
```

Useful targets:

```sh
make test      # run unit and UI input-routing tests
make install   # install binary, desktop file, and icons under ~/.local
make appimage  # create build/dist/OpenFlow8-x86_64.AppImage
make licenses  # regenerate THIRD_PARTY_LICENSES.md
```

`make install` uses `PREFIX ?= $(HOME)/.local`, so no root privileges are
needed by default. Desktop environments may need a restart or menu refresh
before the new launcher appears.

## Command-line hardware checks

Print the detected ALSA sequencer device:

```sh
./build/bin/openflow8 -print-device
```

Send one moderate Main output level:

```sh
./build/bin/openflow8 -send-main-level 82
```

Test one BLE-triggered state synchronization:

```sh
./build/bin/openflow8 -sync-once
```

Save the raw dump while doing so:

```sh
./build/bin/openflow8 -sync-once -dump-file /tmp/flow8-dump.bin
```

Test the Bluetooth-only headphone-level write at a moderate value:

```sh
./build/bin/openflow8 -send-phones-level 96
```

**These commands change real hardware state.** Be careful with connected
speakers, headphones, microphones, and phantom-powered equipment.

A MIDI device can be selected explicitly:

```sh
./build/bin/openflow8 -device seq:32:0
# or
OPENFLOW8_MIDI_DEVICE=seq:32:0 ./build/bin/openflow8
```

`FLOW8_MIDI_DEVICE` is still accepted as a backward-compatible fallback.
`OPENFLOW8_DEBUG=1` enables verbose synchronization logging; `FLOW8_DEBUG` is
also accepted for compatibility.

## Presets and safety behavior

OpenFlow8 presets are **application-local mixer presets**, not FLOW 8 hardware
snapshots. Hardware snapshot save/delete operations are not exposed by the
documented USB MIDI implementation, so OpenFlow8 does not pretend that its
preset slots live on the mixer.

**Save ▾** stores the currently synchronized state in one of 15 slots. **Recall
▾** replays the preset as a paced sequence of USB MIDI CC/Program Change
messages, with the Phones level sent over BLE when a session is connected.
Recall covers the controls represented by the application: levels, gain,
pan/balance, mute/solo, low cut, compressor, sends, EQ gain/frequency, FX
preset/parameters, FX mute, and Phones level. Hidden mixer settings that the
application neither displays nor knows how to write are not recreated.

For safety:

- +48V phantom power is never recalled from a preset;
- toggling phantom power in the UI requires a second confirming press;
- deleting a preset requires confirming **SURE?**;
- the Defaults reset requires confirming **Confirm DEFAULTS** because it resets
  live mixer state.

## Protocol documentation

[PROTOCOL.md](PROTOCOL.md) documents:

- the MIDI channel/CC/Program Change map;
- conversion formulas and measured nonlinear tables;
- the BLE GATT service, authentication handshake, packet checksum, control
  packet types, and Phones-over-BLE write;
- the 3068-byte SysEx dump framing, 7-bit packing, matrix layout, parameter
  offsets, EQ frequency storage, names, FX state, and known global settings;
- limitations and fields that remain unknown or intentionally unimplemented.

Community protocol sources include
[abelroes/flow-8-midi](https://github.com/abelroes/flow-8-midi) and
[LetsKetchup/flow8-web-remote](https://github.com/LetsKetchup/flow8-web-remote),
both GPL-3.0-licensed reverse-engineering projects, plus independent hardware
testing performed for OpenFlow8.

## Reproducible packaging

The AppImage build is scripted in `scripts/build-appimage.sh`:

- linuxdeploy, appimagetool, and the type2 AppImage runtime are downloaded from
  fixed release tags;
- their SHA-256 digests are pinned in the script;
- Go dependencies are pinned by `go.mod`/`go.sum`;
- the binary is built with `-trimpath`, `-buildvcs=false`, and no linker build
  ID;
- file timestamps are normalized using the latest commit timestamp as
  `SOURCE_DATE_EPOCH`.

To reproduce the artifact on an x86_64 Linux machine:

```sh
make appimage
sha256sum build/dist/OpenFlow8-x86_64.AppImage
```

Because GUI applications dynamically use the host graphics stack, Linux
distribution and library versions can still affect the input binary. For fully
bit-for-bit public releases, build in a pinned CI or container image. The
current reference build is a normal x86_64 Ubuntu/glibc 2.39 environment.

## License and trademark notice

OpenFlow8 is licensed under the GNU General Public License version 3 only
(`GPL-3.0-only`). See [LICENSE](LICENSE), [NOTICE](NOTICE), and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

GPLv3 is used deliberately: the project is community reverse-engineering work
and its protocol documentation builds upon GPL-licensed community research. The
application contains no Behringer or Music Tribe source code or firmware.

**This is an independent, community-developed project and is not affiliated
with, endorsed by, or supported by Behringer or Music Tribe.** “Behringer”,
“FLOW 8”, and “Music Tribe” are trademarks of their respective owners and are
used here only descriptively to identify compatible hardware.

The application icon is an original generic potentiometer graphic and does not
use manufacturer branding.
