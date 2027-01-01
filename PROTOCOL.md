# FLOW 8 control protocol notes

This file documents the USB MIDI, Bluetooth Low Energy (BLE), and SysEx state
formats used by OpenFlow8. It is independent community reverse-engineering
documentation, not manufacturer documentation.

The information combines:

- the GPL-3.0-licensed [abelroes/flow-8-midi](https://github.com/abelroes/flow-8-midi) protocol work;
- the GPL-3.0-licensed [LetsKetchup/flow8-web-remote](https://github.com/LetsKetchup/flow8-web-remote) implementation chart and measured frequency tables;
- packet captures and hardware tests performed while developing OpenFlow8.

Firmware updates can change undocumented behavior. Values marked as confirmed
were observed against a real FLOW 8, but the firmware version matrix is not yet
documented. Treat all writes as live mixer operations.

## 1. Transport model

The FLOW 8 uses two different transports at once:

- **USB MIDI** accepts conventional MIDI Control Change, Program Change, and
  Note On messages. It is write-only for practical control purposes: the mixer
  does not answer state requests over MIDI alone.
- **Bluetooth LE** authenticates an application control session. BLE can write
  controls that MIDI cannot reach, receive small parameter-change
  notifications, and request a complete state dump.
- The requested state dump is emitted as a large **SysEx message over USB
  MIDI**. Reliable synchronization therefore needs both USB MIDI input and the
  BLE control session.

OpenFlow8 sends normal channel/bus control over USB MIDI even while BLE is
connected. BLE is currently used for synchronization, headphone level, and
controls for which no USB MIDI mapping is known.

## 2. MIDI channel map

MIDI channels below use the conventional human numbering 1-16. In a MIDI
status byte, the low nibble is `channel - 1`.

| MIDI channel | Target |
|---:|---|
| 1 | Ch 1 |
| 2 | Ch 2 |
| 3 | Ch 3 |
| 4 | Ch 4 |
| 5 | Ch 5/6 |
| 6 | Ch 7/8 |
| 7 | USB/BT playback |
| 8 | MAIN bus |
| 9 | MON 1 bus |
| 10 | MON 2 bus |
| 11 | FX 1 bus/return |
| 12 | FX 2 bus/return |
| 13 | unused |
| 14 | FX 1 slot |
| 15 | FX 2 slot |
| 16 | global snapshots, FX mute, tap tempo |

The older manufacturer documentation placed the FX slots on channels 13 and
14. Hardware testing documented by `flow8-web-remote` found FX 1 on channel 14
and FX 2 on channel 15; channel 13 has no effect.

## 3. Input-channel MIDI CCs

These apply on MIDI channels 1-7, subject to the hardware capabilities of the
selected input. USB/BT has no low cut, for example.

| CC | Function | Values |
|---:|---|---|
| 1 | EQ band 1 (Low) gain | approximately ±15 dB; 64 = 0 dB |
| 2 | EQ band 2 (Low Mid) gain | approximately ±15 dB; 64 = 0 dB |
| 3 | EQ band 3 (Hi Mid) gain | approximately ±15 dB; 64 = 0 dB |
| 4 | EQ band 4 (High) gain | approximately ±15 dB; 64 = 0 dB |
| 5 | Mute | 0 = unmuted, 127 = muted |
| 6 | Solo | 0 = off, 127 = on |
| 7 | Channel level to MAIN | level scale below; 0 = off |
| 8 | Input gain | -20 to +60 dB |
| 9 | Low-cut frequency | measured nonlinear 20-600 Hz table |
| 10 | Pan/balance | 0 = left, 64 = center, 127 = right |
| 11 | Compressor | 0-100 percent |
| 12 | +48V phantom power | 0 = off, 127 = on |
| 14 | Send level to MON 1 | level scale below |
| 15 | Send level to MON 2 | level scale below |
| 16 | Send level to FX 1 | level scale below |
| 17 | Send level to FX 2 | level scale below |
| 21 | EQ band 1 frequency | logarithmic 20 Hz-20 kHz |
| 22 | EQ band 2 frequency | logarithmic 20 Hz-20 kHz |
| 23 | EQ band 3 frequency | logarithmic 20 Hz-20 kHz |
| 24 | EQ band 4 frequency | logarithmic 20 Hz-20 kHz |
| 31 | EQ band 1 Q | linear Q scale; 0 selects low shelf |
| 32 | EQ band 2 Q | linear Q scale |
| 33 | EQ band 3 Q | linear Q scale |
| 34 | EQ band 4 Q | linear Q scale; 0 selects high shelf |

CC 21-24 and CC 31-34 are absent from the older manufacturer MIDI table but
were tested by the community. OpenFlow8 currently writes the frequency CCs
when recalling presets and displays synchronized frequencies; it does not yet
expose Q/width in its user interface.

Phantom power is documented by the manufacturer for channels 1 and 2. The
newer community chart suspects channels 3 and 4 may also respond, but marks
that as untested. OpenFlow8 intentionally exposes the control only on channels
1 and 2 and never recalls phantom power from presets.

## 4. Output-bus MIDI CCs

These apply on MIDI channels 8-12 (MAIN, MON 1, MON 2, FX 1, FX 2).

| CC | Function | Applies to | Values |
|---:|---|---|---|
| 7 | Output/master level | all buses | level scale below |
| 8 | Limiter threshold | MAIN, MON 1, MON 2 | -30 to 0 dB |
| 10 | Balance | all buses according to newer tests | 0 = left, 64 = center, 127 = right |
| 11-19 | 9-band EQ gain, bands 1-9 | MAIN, MON 1, MON 2 | ±15 dB; 64 = 0 dB |
| 21-29 | 9-band EQ frequency, bands 1-9 | MAIN, MON 1, MON 2 | logarithmic 20 Hz-20 kHz |
| 31-39 | 9-band EQ Q, bands 1-9 | MAIN, MON 1, MON 2 | linear Q scale |

Community testing found that CC 10 also changes monitor/FX balance and that
the EQ frequency/Q ranges work, although they were absent from older
manufacturer documentation. On FX buses the EQ writes can change dump state
but reportedly have no audible effect on the returns. Bus mute and solo do not
respond to CC 5/6 over USB MIDI.

OpenFlow8 currently displays Main balance only; it does not yet expose monitor
or FX return balance, bus EQ Q, delay, or bus mute/solo.

## 5. FX and global MIDI messages

### FX slots: channels 14 and 15

| Message | Function | Values |
|---|---|---|
| Program Change | FX algorithm/preset | value 1-16 selects the same-numbered preset |
| CC 1 | FX parameter 1 | 0-100 |
| CC 2 | FX parameter 2/variant | 0 = value A, 127 = value B |
| CC 3 | FX parameter 3 | 0-100; meaning varies/unknown and is not exposed by the FLOW app |

The community-tested preset names are:

| Preset | FX 1 | FX 2 |
|---:|---|---|
| 1 | AMBIENCE: DECAY, INSTRUMENT / VOCAL | DELAY 1/1: FEEDBACK, DULL / BRIGHT |
| 2 | PERC-REV1: DECAY, DULL / BRIGHT | DELAY 1/2: FEEDBACK, DULL / BRIGHT |
| 3 | PERC-REV2: DECAY, DULL / BRIGHT | DELAY 1/3: FEEDBACK, DULL / BRIGHT |
| 4 | GUIT-REV1: DECAY, LESS BASS / MORE BASS | DELAY 2/1: FEEDBACK, DULL / BRIGHT |
| 5 | GUIT-REV2: DECAY, LESS BASS / MORE BASS | ECHO 1/1: FILTER, SOFT / STRONG |
| 6 | CHAMBER: DECAY, PRE-D OFF / PRE-D ON | ECHO 1/2: FILTER, SOFT / STRONG |
| 7 | ROOM: DECAY, INSTRUMENT / VOCAL | ECHO 1/3: FILTER, SOFT / STRONG |
| 8 | CONCERT: DECAY, INSTRUMENT / VOCAL | ECHO 2/1: FILTER, SOFT / STRONG |
| 9 | CHURCH: DECAY, INSTRUMENT / VOCAL | WIDE ECHO: FILTER, WIDE / NARROW |
| 10 | CATHEDRAL: DECAY, SMALL / LARGE | PING PONG: FILTER, WIDE / NARROW |
| 11 | TEMPLE: DECAY, PRE-D OFF / PRE-D ON | PING P 1/3: FILTER, WIDE / NARROW |
| 12 | STADIUM: DECAY, PRE-D OFF / PRE-D ON | PING P R>L: FILTER, WIDE / NARROW |
| 13 | FLANGER: MOD SPEED, MONO / STEREO | FLANGER: MOD SPEED, MONO / STEREO |
| 14 | SOFT CHOR: DENSITY, TREM OFF / TREM ON | SOFT CHOR: DENSITY, TREM OFF / TREM ON |
| 15 | WARM CHOR: DENSITY, TREM OFF / TREM ON | WARM CHOR: DENSITY, TREM OFF / TREM ON |
| 16 | DEEP CHOR: DENSITY, TREM OFF / TREM ON | DEEP CHOR: DENSITY, TREM OFF / TREM ON |

OpenFlow8 currently labels FX algorithms only as presets 1-16 and does not yet
write CC 3 or FX routing.

### Global channel 16

| Message | Function |
|---|---|
| CC 1 = 127 / 0 | mute / unmute both FX sends |
| Program Change 1-15 | load hardware snapshot 1-15 |
| Program Change 16 | load snapshot 16/reset defaults |
| Note On note 0 | tap tempo |

The reset Program Change is destructive to the live mixer configuration.
OpenFlow8 does not normally use hardware snapshot recall; its preset system is
application-local. The **Defaults** menu action sends the reset only after an
explicit second confirmation.

## 6. MIDI value conversion

Let `v` be the MIDI value 0-127.

| Parameter | MIDI value to physical value | Physical value to MIDI value |
|---|---|---|
| Level / send / output fader | `v=0`: off; otherwise `dB = -70 + (v-1)*80/126` | `v=0` at or below the off threshold; otherwise `round((dB+70)*126/80)+1` |
| Input gain | `dB = v*80/127 - 20` | `round((dB+20)*127/80)` |
| EQ gain | approximately `dB = (v-64)*15/63` | approximately `round(64+dB*63/15)` |
| Limiter | `dB = v*30/127 - 30` | `round((dB+30)*127/30)` |
| Pan/balance | approximately `pan=(v-64)/63` | approximately `round(64+pan*63)` |
| Compressor | percent 0-100 | same integer |
| EQ frequency | approximately `Hz=20*1000^(v/127)` | `round(127*ln(Hz/20)/ln(1000))` |
| EQ Q | `Q=v*19.7/127` | `round(Q*127/19.7)` |
| Low cut | measured nonlinear 20-600 Hz table | nearest table entry |

OpenFlow8 stores the exact measured low-cut table in
`internal/mixer/lowcut.go`. The idealized curve is approximately
`floor(20*30^(v/127))`, with measured rounding differences; for example
CC 64 = 111 Hz and CC 127 = 600 Hz.

### Fader taper versus MIDI values

The USB MIDI fader value is linear in dB over the range above. Separately, the
FLOW 8 internally uses a 256-step console-style fader table in dB. BLE level
commands use indexes into that table. The table is stored in
`internal/mixer/fader.go`.

OpenFlow8 uses that table only for pointer travel and BLE level encoding. It
still sends the documented linear-in-dB USB MIDI CC values for normal fader
control. This is not strictly a logarithmic control: dB is already a logarithmic
unit. The useful property is console-style travel, with deep attenuation
compressed and finer control near unity gain.

## 7. BLE GATT endpoint

Enable **MENU → BT PAIRING → PAIR APP** on the mixer. `PAIR AUDIO` is a
separate Bluetooth audio mode and is not the control channel.

- Advertised name normally begins with `FLOW`; the tested endpoint appeared as
  `FLOW 8 LE`.
- Service UUID: `14839ad4-8d7e-415c-9a42-167340cf2339`
- Characteristic UUID: `0034594a-a8e7-4b1a-a6b1-cd5243059a57`
- The characteristic accepts GATT writes and emits notifications. The endpoint
  has been observed to accept control packets with `WriteWithoutResponse`.

### Session handshake

OpenFlow8 uses this sequence:

1. Write authentication packet:

   ```text
   39 01 FD 06 2B 06 39 F1 7F E7 B7 27 8B 8F 35 5A 49 5C 2A
   ```

2. Wait roughly 300 ms.
3. Write session/mixer-state start packet:

   ```text
   37 01 38
   ```

4. Enable notifications.
5. Optionally request snapshot/config metadata:

   ```text
   07 01 08
   ```

6. Request a USB MIDI SysEx state dump:

   ```text
   4B 01 4C
   ```

The fixed authentication bytes were recovered from community captures. Whether
they are identical across all FLOW 8 units/firmware versions is not fully
established.

### BLE packet framing

Control packets use:

```text
[type, 0x01, payload..., checksum]
```

The checksum is the sum of all preceding packet bytes modulo 256. For example,
the dump trigger is `4B 01 4C` because `(0x4B + 0x01) mod 256 = 0x4C`.

### BLE control packet types

The following table reflects the community implementation documentation. Not
all of these are used by OpenFlow8.

| Type | Function | Payload notes |
|---:|---|---|
| `00` | Pan/balance | ID, encoded pan |
| `01` | Solo | ID, 0/1 |
| `02` | Input gain | ID, gain code |
| `03` | Main/Mon 9-band EQ band | ID, band, frequency u16 big-endian, Q code, gain code |
| `04` | Low cut | ID, enable, frequency u16 big-endian |
| `05` | Channel label | ID, icon u16 big-endian, length, text |
| `06` | Matrix level | source ID, destination ID, 0-255 fader-table index |
| `08` | Mute | ID, 0/1 |
| `09` | Input parametric EQ band | ID, band, frequency u16 big-endian, Q code, gain code |
| `10` | Phase invert | ID, 0/1 |
| `11` | FX parameters/routing | FX ID, P1, P2, P3, routing bitmask |
| `13` | Compressor | ID, 0-255-ish normalized value |
| `14` | Limiter | ID, encoded limiter value |
| `15` | Phantom power | ID, 0/1; never automate without explicit user confirmation |
| `20` | Load snapshot | slot |
| `21` | Meter request | meter channel-selection payload |
| `25` | Global setting | setting ID, `01`, value |
| `31` | FX preset | FX ID, zero-based preset |
| `32` | Rename snapshot | slot, name |
| `40` | FX tempo | BPM u16 big-endian |
| `41` | Hardware output selection display | output ID |
| `49` | Reserved input flag | ID, 0/1; audible meaning unknown |
| `4A` | Output delay | bus ID, samples u32 big-endian |

Notification packet types observed by OpenFlow8 mirror some of these small
control types. In particular:

- `06` has been observed for level movements;
- `04` has been observed for low-cut changes;
- other small types in the `03`-`06` range are treated as parameter-change
  indications;
- `27` carries snapshot-name/config metadata;
- `36` is documented as an authentication acknowledgement.

OpenFlow8 does not yet directly decode most notification values. It uses them
as inexpensive change events, debounces bursts for about 350 ms, then requests
an authoritative SysEx state dump. This avoids sending one large dump request
for every intermediate fader movement.

### Internal channel IDs

The BLE and unpacked SysEx matrix use these logical IDs:

| ID | Channel/bus |
|---:|---|
| 0 | Ch 1 |
| 1 | Ch 2 |
| 2 | Ch 3 |
| 3 | Ch 4 |
| 4 | Ch 5/6 |
| 5 | Ch 7/8 |
| 6 | USB/BT |
| 9 | Phones |
| 10 | MON 1 |
| 11 | MON 2 |
| 12 | FX 1 |
| 13 | FX 2 |
| 15 | MAIN |

### Phones level over BLE

Phones output volume has no known USB MIDI CC. It is represented in the SysEx
level matrix at source/destination `[9][9]` and can be written as a BLE matrix
level packet:

```text
06 01 09 09 index checksum
```

`index` is the nearest entry in the 256-step fader table in
`internal/mixer/fader.go`. OpenFlow8 coalesces rapid Phones-knob movement and
sends the value through the authenticated BLE session.

## 8. SysEx state dump

A full dump observed on current test hardware is 3068 bytes:

```text
F0 00 20 32 21 ... F7
```

- `00 20 32` is the Behringer MIDI manufacturer ID used in the dump.
- `21` is the model byte accepted by OpenFlow8's parser.
- The mixer does not answer a MIDI-only SysEx request. The dump is requested
  through BLE packet `4B 01 4C` or from the official application, then arrives
  over USB MIDI.
- Linux ALSA sequencer input may fragment the dump into smaller events; a
  client must reassemble it using `F0`/`F7` framing.

### 7-bit packing

After the five-byte header, the payload is packed into 7-byte groups:

```text
mask, data0, data1, data2, data3, data4, data5
```

Each data byte is transmitted with bit 7 clear. Bit `i` of the mask restores
the high bit of `data_i`. Unpacking the 3068-byte dump produces 2622 payload
bytes. OpenFlow8's implementation is `unpackSysExPayload` in
`internal/mixer/sysex.go`.

Some older parser tables use offsets in the original packed stream. The layout
below uses the cleaner logical offsets in the **unpacked** payload.
`internal/mixer/sysex_tables.go` retains machine-readable packed offsets for
compatibility with the original `abelroes/flow-8-midi` layout.

### Unpacked scalar/matrix layout

All multi-byte numeric values in the unpacked stream are little-endian unless
noted otherwise. Floats are IEEE-754 binary32.

| Offset | Size | Meaning |
|---:|---:|---|
| 0 | 24 | Header; starts with ASCII `FLOW`, remaining bytes not fully understood |
| 24 | 1024 | 16×16 level matrix, float32 dB |
| 1048 | 16 | Mute flags, one byte per logical ID |
| 1064 | 16 | Solo flags, one byte per logical ID |
| 1080 | 16 | Reserved/input flags; audible meaning unknown |
| 1096 | 64 | Pan/balance float32 values, four bytes per logical ID |
| 1164 | 26 bytes × 16 | Name/icon records |
| 1580 | 56 bytes × 7 | Input-channel processing blocks |
| 1972 | 100 bytes × 6 | Bus processing blocks |
| 2568 | remaining | FX and global settings area |

The level-matrix entry address is:

```text
24 + 4 * (16*sourceID + destinationID)
```

Important entries:

- input fader: source input ID `0-6`, destination `15` (MAIN);
- input monitor/FX send: source input ID, destination `10`-`13`;
- bus master fader: source and destination both `15`, `10`, `11`, `12`, or
  `13` for MAIN, MON 1, MON 2, FX 1, FX 2 respectively;
- phones fader: source `9`, destination `9`.

### Names and icons

For logical ID `id`, the record starts at:

```text
1164 + 26*id
```

Community documentation describes up to 21 text bytes, terminated at the first
byte outside printable ASCII, followed by residual buffer bytes. The two bytes
immediately before the name text appear to be an icon ID. OpenFlow8 currently
reads hardware names for reference but treats user-edited names as local
application metadata and does not write names back to the mixer.

### Input processing blocks

For input IDs `0-6`:

```text
g = 1580 + 56*id
```

| Offset | Type | Meaning |
|---:|---|---|
| `g-4` | u8 | low-cut enable |
| `g-3` | u8 | phase invert |
| `g-2` | u8 | phantom power |
| `g+0` | float32 | input gain in dB |
| `g+4` | float32 | compressor amount 0-1 |
| `g+8` | u16 | low-cut frequency in Hz |
| `g+12 + 4*band` | float32 | 4-band EQ gain in dB, band = 0-3 |
| `g+28 + 2*band` | u16 | 4-band EQ frequency in Hz |
| `g+36 + 4*band` | float32 | 4-band EQ Q |

Factory parametric frequencies are commonly 100 Hz, 500 Hz, 2 kHz, and 12 kHz.
OpenFlow8 currently parses gain, compressor, low-cut frequency, EQ
gain/frequency, phantom power, pan, mute, and solo, but does not expose low-cut
enable, phase invert, or Q.

### Bus processing blocks

For bus IDs `10`-`15` (MON 1, MON 2, FX 1, FX 2, unused/reserved 14, MAIN):

```text
b = 1972 + 100*(id - 10)
```

The blocks for MON 1, MON 2, and MAIN are the useful ones:

| Offset | Type | Meaning |
|---:|---|---|
| `b-4` | float32 | limiter threshold in dB |
| `b + 4*band` | float32 | 9-band EQ gain in dB, band = 0-8 |
| `b+36 + 2*band` | u16 | 9-band EQ frequency in Hz |
| `b+56 + 4*band` | float32 | 9-band EQ Q |
| `b+92` | u16 | delay in samples at 48 kHz |
| `b+94` | u16 | upper delay bytes / normally zero |

Factory bus EQ frequencies are 63, 125, 250, 500, 1000, 2000, 4000, 8000, and
16000 Hz. OpenFlow8 parses limiter, EQ gain, and EQ frequency for MAIN/MON,
but does not yet expose bus Q or delay.

### FX and global settings area

For FX slot `k` (`0` = FX 1, `1` = FX 2):

```text
o = 2578 + 7*k
```

| Offset | Type | Meaning |
|---:|---|---|
| 2576 | u16 | FX tempo in BPM |
| `o+0` | u8 | FX parameter 1, normally 0-100 |
| `o+1` | u8 | FX parameter 2/variant |
| `o+2` | u8 | FX parameter 3 |
| `o+3` | u8 | FX preset, one-based 1-16 |
| `o+4` | u8 | FX routed to MAIN |
| `o+5` | u8 | FX routed to MON 1 |
| `o+6` | u8 | FX routed to MON 2 |

Selected global bytes identified by community testing:

| Offset | Meaning |
|---:|---|
| 2568 | BT/USB switching setting |
| 2569 | USB/BT playback destination: phones only versus main mix |
| 2593 | monitor source selection |
| 2601 | USB mode: recording versus streaming |
| 2603 | Ch 5/6 USB/local routing |
| 2604 | Ch 7/8 USB/local routing |
| 2605 | monitor stereo link |
| 2606 | headphone source: monitor versus main |
| 2607 | headphone monitor tap point |
| 2608 | Main pad |
| 2609 | Monitor pad |
| 2611 | monitor send tap point |

OpenFlow8 does not expose these global routing/settings bytes yet.

## 9. Snapshot metadata

BLE config packet `07 01 08` can produce notification type `27`, which carries
length-prefixed snapshot names. OpenFlow8 has a small parser for those names,
but hardware snapshot management is intentionally not part of its normal preset
system:

- hardware snapshots can be loaded by Program Change 1-15 on MIDI channel 16;
- reset is Program Change 16;
- no reliable documented USB MIDI mechanism exists for saving/deleting
  hardware snapshots;
- BLE snapshot commands are only partly reverse-engineered.

OpenFlow8 therefore saves application-local mixer presets in the user's
configuration directory and replays individual controls instead of pretending
those presets are hardware snapshots.

## 10. Known gaps and safety rules

Not yet implemented or not fully understood:

- audio metering/RTA and BLE meter request decoding;
- direct decoding of most BLE parameter-notification values;
- input low-cut enable and phase invert in the OpenFlow8 UI;
- EQ Q/width editing;
- output delay;
- monitor/FX return balance in the OpenFlow8 UI;
- bus mute/solo;
- FX routing, tempo in BPM, and parameter 3;
- global USB routing, pads, monitor source, and headphone source controls;
- hardware snapshot save/delete;
- exact behavior across all firmware revisions.

Safety rules used by OpenFlow8:

- **+48V phantom power is never recalled from a preset** and requires a second
  confirming click in the UI.
- The global reset Program Change is never sent without a second explicit
  confirmation.
- Hardware smoke tests should use moderate output/headphone levels because MIDI
  and BLE writes affect the real mixer immediately.

## 11. Source references in this repository

- `internal/midi/` — ALSA sequencer/raw MIDI output and input reassembly.
- `internal/ble/ble.go` — BLE scan, authentication, session lifecycle,
  notifications, and dump trigger.
- `internal/ble/control.go` — BLE packet checksums and matrix-level encoding.
- `internal/syncer/manager.go` — persistent session, notification debounce,
  periodic fallback sync, and reconnect logic.
- `internal/mixer/sysex.go` — SysEx validation, unpacking, matrix decoding,
  and state extraction.
- `internal/mixer/sysex_tables.go` — legacy packed-layout tables derived from
  the original community reverse engineering.
- `internal/mixer/fader.go` — 256-step internal fader taper.
- `internal/mixer/lowcut.go` — measured low-cut frequency table.
