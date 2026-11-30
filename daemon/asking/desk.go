// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import "sync"

// Limits bound the open questions and the connections held for them, so a
// flood of connections keeps memory and goroutines bounded.
type Limits struct {
	Questions         int
	QuestionsPerApp   int
	HeldPerQuestion   int
	RememberedSockets int
}

// DefaultLimits keep at least eight apps asking at once, hold at most 512
// connections, and remember the decisions of at most 1024 sockets.
var DefaultLimits = Limits{Questions: 32, QuestionsPerApp: 4, HeldPerQuestion: 16, RememberedSockets: 1024}

// Admission tells the caller what happened to a submitted connection.
type Admission int

const (
	// Asking opened a new question. The connection is settled with its answer.
	Asking Admission = iota
	// Held joined the open question with the same key. The connection is
	// settled with that question's answer.
	Held
	// HoldFull means the open question with the same key holds the most
	// connections already. The caller decides the connection itself.
	HoldFull
	// Busy means no new question may open. The caller decides the
	// connection itself.
	Busy
	// Repeated means the same socket was decided moments ago, for example a
	// SYN retransmission. The connection was settled with that decision.
	Repeated
)

type desk[T any] struct {
	limits Limits

	mu         sync.Mutex
	waiting    map[Key][]T
	openPerApp map[string]int
}

func newDesk[T any](limits Limits) *desk[T] {
	return &desk[T]{
		limits:     limits,
		waiting:    make(map[Key][]T),
		openPerApp: make(map[string]int),
	}
}

func (d *desk[T]) admit(key Key, connection T) Admission {
	d.mu.Lock()
	defer d.mu.Unlock()
	if held, open := d.waiting[key]; open {
		return d.hold(key, held, connection)
	}
	if !d.mayOpen(key.App) {
		return Busy
	}
	d.waiting[key] = []T{connection}
	d.openPerApp[key.App]++
	return Asking
}

func (d *desk[T]) hold(key Key, held []T, connection T) Admission {
	if len(held) >= d.limits.HeldPerQuestion {
		return HoldFull
	}
	d.waiting[key] = append(held, connection)
	return Held
}

func (d *desk[T]) mayOpen(app string) bool {
	return len(d.waiting) < d.limits.Questions && d.openPerApp[app] < d.limits.QuestionsPerApp
}

func (d *desk[T]) close(key Key, beforeRelease func(held []T)) []T {
	d.mu.Lock()
	defer d.mu.Unlock()
	held := d.waiting[key]
	beforeRelease(held)
	delete(d.waiting, key)
	d.openPerApp[key.App]--
	if d.openPerApp[key.App] <= 0 {
		delete(d.openPerApp, key.App)
	}
	return held
}
