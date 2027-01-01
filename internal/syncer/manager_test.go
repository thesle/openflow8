// SPDX-License-Identifier: GPL-3.0-only

package syncer

import "testing"

func TestParseSnapshotNames(t *testing.T) {
	packet := []byte{0x27, 0x01,
		3, 'P', 'C', '1',
		0,
		4, 'L', 'i', 'v', 'e',
		0,
	}
	packet = append(packet, 0)
	got := parseSnapshotNames(packet)
	if len(got) != 4 {
		t.Fatalf("got %d names, want 4: %#v", len(got), got)
	}
	want := []string{"PC1", "", "Live", ""}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("name %d = %q, want %q (all %#v)", i, got[i], want[i], got)
		}
	}
}

func TestParseSnapshotNamesRejectsWrongType(t *testing.T) {
	if got := parseSnapshotNames([]byte{0x26, 0x01, 0, 0}); got != nil {
		t.Fatalf("got %#v, want nil", got)
	}
}
