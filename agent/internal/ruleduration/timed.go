// SPDX-License-Identifier: GPL-3.0-or-later

// Package ruleduration reads timed rule durations such as "30s" or "12h".
// The daemon expires such rules with time.ParseDuration, so the agent
// uses the same syntax.
package ruleduration

import "time"

// Bounds of a timed duration the user may choose.
const (
	ShortestChoice = time.Second
	LongestChoice  = 24 * time.Hour
)

// Timed returns the lifetime of a timed duration. It reports false for
// "once", "until restart", "always" and anything else that is not a
// positive Go duration.
func Timed(duration string) (time.Duration, bool) {
	lifetime, err := time.ParseDuration(duration)
	if err != nil || lifetime <= 0 {
		return 0, false
	}
	return lifetime, true
}

// IsChoice reports whether duration is a timed duration the user may choose.
func IsChoice(duration string) bool {
	lifetime, timed := Timed(duration)
	return timed && lifetime >= ShortestChoice && lifetime <= LongestChoice
}
