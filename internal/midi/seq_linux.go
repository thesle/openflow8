// SPDX-License-Identifier: GPL-3.0-only

package midi

/*
#cgo linux LDFLAGS: -l:libasound.so.2
#include <stdlib.h>
#include <string.h>

typedef struct _snd_seq snd_seq_t;

typedef unsigned char snd_seq_event_type_t;

struct snd_seq_addr {
	unsigned char client;
	unsigned char port;
};

struct snd_seq_ev_note {
	unsigned char channel;
	unsigned char note;
	unsigned char velocity;
	unsigned char off_velocity;
	unsigned int duration;
};

struct snd_seq_ev_ctrl {
	unsigned char channel;
	unsigned char unused1, unused2, unused3;
	unsigned int param;
	signed int value;
};

struct snd_seq_ev_raw8 {
	unsigned char d[12];
};

struct snd_seq_ev_raw32 {
	unsigned int d[3];
};

struct snd_seq_ev_ext {
	unsigned int len;
	void *ptr;
} __attribute__((packed));

struct snd_seq_result {
	int event;
	int result;
};


struct snd_seq_connect {
	struct snd_seq_addr sender;
	struct snd_seq_addr dest;
};

struct snd_seq_real_time {
	unsigned int tv_sec;
	unsigned int tv_nsec;
};

typedef unsigned int snd_seq_tick_time_t;

union snd_seq_timestamp {
	snd_seq_tick_time_t tick;
	struct snd_seq_real_time time;
};

struct snd_seq_queue_skew {
	unsigned int value;
	unsigned int base;
};

struct snd_seq_ev_queue_control {
	unsigned char queue;
	unsigned char pad[3];
	union {
		signed int value;
		union snd_seq_timestamp time;
		unsigned int position;
		struct snd_seq_queue_skew skew;
		unsigned int d32[2];
		unsigned char d8[8];
	} param;
};

struct snd_seq_ev_quote {
	struct snd_seq_addr origin;
	unsigned short value;
	struct snd_seq_event *event;
} __attribute__((packed));

union snd_seq_event_data {
	struct snd_seq_ev_note note;
	struct snd_seq_ev_ctrl control;
	struct snd_seq_ev_raw8 raw8;
	struct snd_seq_ev_raw32 raw32;
	struct snd_seq_ev_ext ext;
	struct snd_seq_ev_queue_control queue;
	union snd_seq_timestamp time;
	struct snd_seq_addr addr;
	struct snd_seq_connect connect;
	struct snd_seq_result result;
	struct snd_seq_ev_quote quote;
};

struct snd_seq_event {
	snd_seq_event_type_t type;
	unsigned char flags;
	char tag;
	unsigned char queue;
	union snd_seq_timestamp time;
	struct snd_seq_addr source;
	struct snd_seq_addr dest;
	union snd_seq_event_data data;
};

_Static_assert(sizeof(struct snd_seq_event) == 28, "unexpected ALSA sequencer event ABI");

extern int snd_seq_open(snd_seq_t **seqp, const char *name, int streams, int mode);
extern int snd_seq_close(snd_seq_t *seq);
extern int snd_seq_set_client_name(snd_seq_t *seq, const char *name);
extern int snd_seq_create_simple_port(snd_seq_t *seq, const char *name, unsigned int caps, unsigned int type);
extern int snd_seq_connect_to(snd_seq_t *seq, int sender, int dest_client, int dest_port);
extern int snd_seq_connect_from(snd_seq_t *seq, int receiver, int src_client, int src_port);
extern int snd_seq_event_input(snd_seq_t *seq, struct snd_seq_event **ev);
extern int snd_seq_event_output(snd_seq_t *seq, struct snd_seq_event *ev);
extern int snd_seq_drain_output(snd_seq_t *seq);
extern int snd_seq_free_event(struct snd_seq_event *ev);
extern const char *snd_strerror(int errnum);

#define FLOW8_SND_SEQ_OPEN_OUTPUT 1
#define FLOW8_SND_SEQ_OPEN_INPUT 2
#define FLOW8_SND_SEQ_NONBLOCK 1
#define FLOW8_SND_SEQ_EVENT_NOTEON 6
#define FLOW8_SND_SEQ_EVENT_CONTROLLER 10
#define FLOW8_SND_SEQ_EVENT_PGMCHANGE 11
#define FLOW8_SND_SEQ_EVENT_SYSEX 130
#define FLOW8_SND_SEQ_QUEUE_DIRECT 253
#define FLOW8_SND_SEQ_ADDRESS_SUBSCRIBERS 254
#define FLOW8_SND_SEQ_PORT_CAP_READ (1<<0)
#define FLOW8_SND_SEQ_PORT_CAP_WRITE (1<<1)
#define FLOW8_SND_SEQ_PORT_CAP_SUBS_READ (1<<5)
#define FLOW8_SND_SEQ_PORT_CAP_SUBS_WRITE (1<<6)
#define FLOW8_SND_SEQ_PORT_TYPE_MIDI_GENERIC (1<<1)
#define FLOW8_SND_SEQ_PORT_TYPE_APPLICATION (1<<20)

static int flow8_seq_open(snd_seq_t **out, int *port_out, const char *client_name, int dest_client, int dest_port) {
	snd_seq_t *seq = NULL;
	int err = snd_seq_open(&seq, "default", FLOW8_SND_SEQ_OPEN_OUTPUT, 0);
	if (err < 0) {
		return err;
	}
	snd_seq_set_client_name(seq, client_name);
	int port = snd_seq_create_simple_port(seq, "output",
		FLOW8_SND_SEQ_PORT_CAP_READ | FLOW8_SND_SEQ_PORT_CAP_SUBS_READ,
		FLOW8_SND_SEQ_PORT_TYPE_MIDI_GENERIC | FLOW8_SND_SEQ_PORT_TYPE_APPLICATION);
	if (port < 0) {
		snd_seq_close(seq);
		return port;
	}
	err = snd_seq_connect_to(seq, port, dest_client, dest_port);
	if (err < 0) {
		snd_seq_close(seq);
		return err;
	}
	*out = seq;
	*port_out = port;
	return 0;
}

static int flow8_seq_send(snd_seq_t *seq, int port, int type, int channel, int p1, int p2) {
	struct snd_seq_event ev;
	memset(&ev, 0, sizeof(ev));
	ev.type = (snd_seq_event_type_t)type;
	ev.queue = FLOW8_SND_SEQ_QUEUE_DIRECT;
	ev.source.port = (unsigned char)port;
	ev.dest.client = FLOW8_SND_SEQ_ADDRESS_SUBSCRIBERS;
	ev.dest.port = FLOW8_SND_SEQ_ADDRESS_SUBSCRIBERS;

	if (type == FLOW8_SND_SEQ_EVENT_CONTROLLER) {
		ev.data.control.channel = (unsigned char)channel;
		ev.data.control.param = (unsigned int)p1;
		ev.data.control.value = (signed int)p2;
	} else if (type == FLOW8_SND_SEQ_EVENT_PGMCHANGE) {
		ev.data.control.channel = (unsigned char)channel;
		ev.data.control.value = (signed int)p2;
	} else if (type == FLOW8_SND_SEQ_EVENT_NOTEON) {
		ev.data.note.channel = (unsigned char)channel;
		ev.data.note.note = (unsigned char)p1;
		ev.data.note.velocity = (unsigned char)p2;
	} else {
		return -22;
	}

	int err = snd_seq_event_output(seq, &ev);
	if (err < 0) {
		return err;
	}
	return snd_seq_drain_output(seq);
}


static int flow8_seq_open_input(snd_seq_t **out, int *port_out, const char *client_name, int src_client, int src_port) {
	snd_seq_t *seq = NULL;
	int err = snd_seq_open(&seq, "default", FLOW8_SND_SEQ_OPEN_INPUT, FLOW8_SND_SEQ_NONBLOCK);
	if (err < 0) {
		return err;
	}
	snd_seq_set_client_name(seq, client_name);
	int port = snd_seq_create_simple_port(seq, "input",
		FLOW8_SND_SEQ_PORT_CAP_WRITE | FLOW8_SND_SEQ_PORT_CAP_SUBS_WRITE,
		FLOW8_SND_SEQ_PORT_TYPE_MIDI_GENERIC | FLOW8_SND_SEQ_PORT_TYPE_APPLICATION);
	if (port < 0) {
		snd_seq_close(seq);
		return port;
	}
	err = snd_seq_connect_from(seq, port, src_client, src_port);
	if (err < 0) {
		snd_seq_close(seq);
		return err;
	}
	*out = seq;
	*port_out = port;
	return 0;
}

// Returns a positive byte count for a SysEx event, zero for a discarded
// non-SysEx event, or a negative ALSA error such as -EAGAIN.
static int flow8_seq_read_event(snd_seq_t *seq, unsigned char *buf, int cap) {
	struct snd_seq_event *ev = NULL;
	int err = snd_seq_event_input(seq, &ev);
	if (err < 0) {
		return err;
	}
	if (ev == NULL) {
		return 0;
	}
	int n = 0;
	if (ev->type == FLOW8_SND_SEQ_EVENT_SYSEX && ev->data.ext.ptr != NULL && (int)ev->data.ext.len <= cap) {
		memcpy(buf, ev->data.ext.ptr, ev->data.ext.len);
		n = (int)ev->data.ext.len;
	}
	snd_seq_free_event(ev);
	return n;
}

static const char *flow8_seq_error(int err) {
	return snd_strerror(err);
}
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"
)

type seqBackend struct {
	seq  *C.snd_seq_t
	port C.int
	p    string
}

func seqError(err C.int) error {
	if err >= 0 {
		return nil
	}
	msg := C.GoString(C.flow8_seq_error(err))
	return fmt.Errorf("ALSA sequencer error %d: %s", int(err), msg)
}

func connectSeq(destClient, destPort int) (backend, error) {
	name := C.CString("OpenFlow8")
	defer C.free(unsafe.Pointer(name))
	var seq *C.snd_seq_t
	var port C.int
	rc := C.flow8_seq_open(&seq, &port, name, C.int(destClient), C.int(destPort))
	if rc < 0 {
		return nil, seqError(rc)
	}
	return &seqBackend{seq: seq, port: port, p: fmt.Sprintf("seq:%d:%d", destClient, destPort)}, nil
}

func (s *seqBackend) path() string { return s.p }
func (s *seqBackend) close() error {
	if s.seq == nil {
		return nil
	}
	rc := C.snd_seq_close(s.seq)
	s.seq = nil
	return seqError(rc)
}
func (s *seqBackend) sendCC(channel, controller, value int) error {
	return seqError(C.flow8_seq_send(s.seq, s.port, C.FLOW8_SND_SEQ_EVENT_CONTROLLER, C.int(channel), C.int(controller), C.int(value)))
}
func (s *seqBackend) sendProgramChange(channel, program int) error {
	return seqError(C.flow8_seq_send(s.seq, s.port, C.FLOW8_SND_SEQ_EVENT_PGMCHANGE, C.int(channel), 0, C.int(program)))
}
func (s *seqBackend) sendNoteOn(channel, note, velocity int) error {
	return seqError(C.flow8_seq_send(s.seq, s.port, C.FLOW8_SND_SEQ_EVENT_NOTEON, C.int(channel), C.int(note), C.int(velocity)))
}

type seqReceiver struct {
	seq  *C.snd_seq_t
	port C.int
	p    string
	stop chan struct{}
	done chan struct{}
}

func ListenSeqSysEx(destClient, destPort int, events chan<- []byte) (*seqReceiver, error) {
	name := C.CString("OpenFlow8 Input")
	defer C.free(unsafe.Pointer(name))
	var seq *C.snd_seq_t
	var port C.int
	rc := C.flow8_seq_open_input(&seq, &port, name, C.int(destClient), C.int(destPort))
	if rc < 0 {
		return nil, seqError(rc)
	}
	r := &seqReceiver{
		seq:  seq,
		port: port,
		p:    fmt.Sprintf("seq:%d:%d", destClient, destPort),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go r.loop(events)
	return r, nil
}

func (r *seqReceiver) loop(events chan<- []byte) {
	defer close(r.done)
	buf := make([]byte, 8192)
	var sysex []byte
	for {
		select {
		case <-r.stop:
			return
		default:
		}

		n := C.flow8_seq_read_event(r.seq, (*C.uchar)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
		if n > 0 {
			chunk := buf[:int(n)]
			// The ALSA sequencer splits long USB SysEx transfers into smaller
			// events (256 bytes with the FLOW 8). Reassemble them by SysEx framing.
			if chunk[0] == 0xF0 {
				sysex = append(sysex[:0], chunk...)
			} else if len(sysex) != 0 {
				sysex = append(sysex, chunk...)
			}
			if len(sysex) != 0 && sysex[len(sysex)-1] == 0xF7 {
				msg := append([]byte(nil), sysex...)
				sysex = sysex[:0]
				select {
				case events <- msg:
				default:
				}
			}
			continue
		}
		if n == 0 {
			continue
		}
		// -EAGAIN means there is currently no input. All other errors are
		// transiently treated the same way so USB reconnects do not kill the UI.
		select {
		case <-r.stop:
			return
		case <-time.After(15 * time.Millisecond):
		}
	}
}

func (r *seqReceiver) Close() error {
	if r == nil || r.seq == nil {
		return nil
	}
	close(r.stop)
	<-r.done
	rc := C.snd_seq_close(r.seq)
	r.seq = nil
	return seqError(rc)
}
