// SPDX-License-Identifier: GPL-3.0-or-later

// Package recent keeps the latest connection events reported by the daemon.
package recent

import (
	"sync"

	"sailsnitch/agent/internal/protocol"
)

// Events holds the daemon's most recent connection events.
type Events struct {
	capacity int

	mu     sync.Mutex
	oldest []*protocol.Event
}

// NewEvents keeps at most capacity events.
func NewEvents(capacity int) *Events {
	return &Events{capacity: capacity}
}

// Update adds the events the daemon reported since its previous ping.
func (e *Events) Update(events []*protocol.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.oldest = append(e.oldest, events...)
	if overflow := len(e.oldest) - e.capacity; overflow > 0 {
		e.oldest = append([]*protocol.Event(nil), e.oldest[overflow:]...)
	}
}

// Latest returns the newest events first.
func (e *Events) Latest() []*protocol.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	newestFirst := make([]*protocol.Event, len(e.oldest))
	for i, event := range e.oldest {
		newestFirst[len(e.oldest)-1-i] = event
	}
	return newestFirst
}
