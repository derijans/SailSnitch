// SPDX-License-Identifier: GPL-3.0-or-later

// Package recent keeps the latest connection events reported by the daemon.
package recent

import (
	"sync"

	"sailsnitch/agent/internal/protocol"
)

// Events holds the daemon's most recent connection events.
type Events struct {
	mu     sync.Mutex
	latest []*protocol.Event
}

// Update replaces the events with the daemon's latest report.
func (e *Events) Update(events []*protocol.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.latest = events
}

// Latest returns the newest events first.
func (e *Events) Latest() []*protocol.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	newestFirst := make([]*protocol.Event, len(e.latest))
	for i, event := range e.latest {
		newestFirst[len(e.latest)-1-i] = event
	}
	return newestFirst
}
