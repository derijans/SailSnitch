// SPDX-License-Identifier: GPL-3.0-or-later

package ruleduration

import (
	"testing"
	"time"
)

func TestTimedReadsGoDurations(t *testing.T) {
	for duration, want := range map[string]time.Duration{"30s": 30 * time.Second, "15m": 15 * time.Minute, "1h30m": 90 * time.Minute} {
		if lifetime, timed := Timed(duration); !timed || lifetime != want {
			t.Errorf("Timed(%q) = %v, %v; want %v, true", duration, lifetime, timed, want)
		}
	}
}

func TestTimedRejectsOtherDurations(t *testing.T) {
	for _, duration := range []string{"once", "until restart", "always", "", "0s", "-5m", "5 minutes"} {
		if _, timed := Timed(duration); timed {
			t.Errorf("Timed(%q) reported a timed duration", duration)
		}
	}
}

func TestChoicesStayWithinBounds(t *testing.T) {
	for _, duration := range []string{"1s", "30s", "5m", "24h"} {
		if !IsChoice(duration) {
			t.Errorf("IsChoice(%q) = false, want true", duration)
		}
	}
	for _, duration := range []string{"500ms", "24h1s", "8760h", "always"} {
		if IsChoice(duration) {
			t.Errorf("IsChoice(%q) = true, want false", duration)
		}
	}
}
