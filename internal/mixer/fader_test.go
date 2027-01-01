// SPDX-License-Identifier: GPL-3.0-only

package mixer

import "testing"

func TestLevelTaperRoundTrip(t *testing.T) {
	for cc := 0; cc <= 127; cc++ {
		position := LevelPosition(cc)
		if got := LevelCCForPosition(position); got != cc {
			t.Fatalf("LevelCCForPosition(LevelPosition(%d)) = %d", cc, got)
		}
	}
}

func TestLevelTaperIsConsoleShaped(t *testing.T) {
	zero := LevelPosition(111)
	minusTen := LevelPosition(95)
	if zero < 0.72 || zero > 0.78 {
		t.Fatalf("0 dB position = %f, want roughly three quarters of throw", zero)
	}
	if minusTen < 0.47 || minusTen > 0.53 {
		t.Fatalf("-10 dB position = %f, want roughly half of throw", minusTen)
	}
	if minusTen >= zero {
		t.Fatalf("-10 dB position %f is not below 0 dB position %f", minusTen, zero)
	}
}

func TestFaderIndexForDBEndpoints(t *testing.T) {
	if got := FaderIndexForDB(-200); got != 0 {
		t.Fatalf("low fader index = %d, want 0", got)
	}
	if got := FaderIndexForDB(20); got != 255 {
		t.Fatalf("high fader index = %d, want 255", got)
	}
}
