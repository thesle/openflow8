// SPDX-License-Identifier: GPL-3.0-only

package midi

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

type backend interface {
	path() string
	close() error
	sendCC(channel, controller, value int) error
	sendProgramChange(channel, program int) error
	sendNoteOn(channel, note, velocity int) error
}

type Client struct {
	mu      sync.Mutex
	backend backend
	err     error
}

func FindFlow8() (string, error) {
	override := strings.TrimSpace(os.Getenv("OPENFLOW8_MIDI_DEVICE"))
	if override == "" {
		override = strings.TrimSpace(os.Getenv("FLOW8_MIDI_DEVICE"))
	}
	if override != "" {
		if strings.HasPrefix(override, "seq:") {
			return override, nil
		}
		return devicePath(override)
	}

	if data, err := os.ReadFile("/proc/asound/seq/clients"); err == nil {
		if target, ok := parseSeqClients(string(data)); ok {
			return target, nil
		}
	}

	// Fallback for unusually minimal systems where the sequencer client list is
	// unavailable but the raw MIDI device exists.
	if data, err := os.ReadFile("/proc/asound/cards"); err == nil {
		lines := strings.Split(string(data), "\n")
		cardRe := regexp.MustCompile(`^\s*(\d+)\s+\[`)
		for i, line := range lines {
			m := cardRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			desc := line
			if i+1 < len(lines) {
				desc += " " + lines[i+1]
			}
			if strings.Contains(strings.ToUpper(desc), "FLOW 8") {
				card, _ := strconv.Atoi(m[1])
				path := fmt.Sprintf("/dev/snd/midiC%dD0", card)
				if _, err := os.Stat(path); err == nil {
					return path, nil
				}
			}
		}
	}

	// Last-resort raw-device fallback using the standard ALSA userland tools.
	if out, err := exec.Command("amidi", "-l").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			upper := strings.ToUpper(line)
			if !strings.Contains(upper, "FLOW 8") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 && strings.HasPrefix(fields[1], "hw:") {
				return devicePath(fields[1])
			}
		}
	}

	return "", fmt.Errorf("FLOW 8 MIDI device not found")
}

func parseSeqClients(data string) (string, bool) {
	clientRe := regexp.MustCompile(`^Client\s+(\d+)\s+:\s+"([^"]+)"`)
	portRe := regexp.MustCompile(`^Port\s+(\d+)\s+:`)
	flowClient := -1
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if m := clientRe.FindStringSubmatch(line); m != nil {
			client, _ := strconv.Atoi(m[1])
			if strings.Contains(strings.ToUpper(m[2]), "FLOW 8") {
				flowClient = client
			} else {
				flowClient = -1
			}
			continue
		}
		if flowClient >= 0 {
			if m := portRe.FindStringSubmatch(line); m != nil {
				port, _ := strconv.Atoi(m[1])
				return fmt.Sprintf("seq:%d:%d", flowClient, port), true
			}
		}
	}
	return "", false
}

func devicePath(spec string) (string, error) {
	if strings.HasPrefix(spec, "seq:") {
		return spec, nil
	}
	if strings.HasPrefix(spec, "/dev/") {
		return spec, nil
	}
	if strings.HasPrefix(spec, "hw:") {
		parts := strings.Split(strings.TrimPrefix(spec, "hw:"), ",")
		if len(parts) >= 2 {
			card, cardErr := strconv.Atoi(parts[0])
			dev, devErr := strconv.Atoi(parts[1])
			if cardErr == nil && devErr == nil {
				return fmt.Sprintf("/dev/snd/midiC%dD%d", card, dev), nil
			}
		}
	}
	return "", fmt.Errorf("unsupported MIDI device specifier %q (use seq:client,port, /dev/snd/midiCxDy or hw:card,device)", spec)
}

func Connect(path string) (*Client, error) {
	if strings.HasPrefix(path, "seq:") {
		var client, port int
		if _, err := fmt.Sscanf(path, "seq:%d:%d", &client, &port); err != nil {
			return nil, fmt.Errorf("invalid sequencer address %q", path)
		}
		b, err := connectSeq(client, port)
		if err != nil {
			return nil, err
		}
		return &Client{backend: b}, nil
	}
	return connectRaw(path)
}

func ConnectFlow8() (*Client, string, error) {
	path, err := FindFlow8()
	if err != nil {
		return nil, "", err
	}
	c, err := Connect(path)
	if err != nil {
		return nil, path, err
	}
	return c, path, nil
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.backend == nil {
		return nil
	}
	err := c.backend.close()
	c.backend = nil
	return err
}

func (c *Client) Path() string {
	if c == nil {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.backend == nil {
		return ""
	}
	return c.backend.path()
}

func (c *Client) Err() error {
	if c == nil {
		return fmt.Errorf("not connected")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func clamp7(v int) int {
	if v < 0 {
		return 0
	}
	if v > 127 {
		return 127
	}
	return v
}

func (c *Client) sendWith(fn func(backend) error) error {
	if c == nil {
		return fmt.Errorf("not connected")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.backend == nil {
		c.err = fmt.Errorf("not connected")
		return c.err
	}
	err := fn(c.backend)
	c.err = err
	return err
}

func (c *Client) SendCC(channel, controller, value int) error {
	channel &= 0x0f
	controller = clamp7(controller)
	value = clamp7(value)
	return c.sendWith(func(b backend) error { return b.sendCC(channel, controller, value) })
}

func (c *Client) SendProgramChange(channel, program int) error {
	channel &= 0x0f
	program = clamp7(program)
	return c.sendWith(func(b backend) error { return b.sendProgramChange(channel, program) })
}

func (c *Client) SendNoteOn(channel, note, velocity int) error {
	channel &= 0x0f
	note = clamp7(note)
	velocity = clamp7(velocity)
	return c.sendWith(func(b backend) error { return b.sendNoteOn(channel, note, velocity) })
}

type rawBackend struct {
	file *os.File
	p    string
}

func connectRaw(path string) (*Client, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	return &Client{backend: &rawBackend{file: f, p: path}}, nil
}

func (r *rawBackend) path() string { return r.p }
func (r *rawBackend) close() error { return r.file.Close() }
func (r *rawBackend) write(msg []byte) error {
	_, err := r.file.Write(msg)
	return err
}
func (r *rawBackend) sendCC(channel, controller, value int) error {
	return r.write([]byte{0xB0 | byte(channel), byte(controller), byte(value)})
}
func (r *rawBackend) sendProgramChange(channel, program int) error {
	return r.write([]byte{0xC0 | byte(channel), byte(program)})
}
func (r *rawBackend) sendNoteOn(channel, note, velocity int) error {
	return r.write([]byte{0x90 | byte(channel), byte(note), byte(velocity)})
}
