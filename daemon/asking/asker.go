// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import (
	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/rule"
)

// UI answers a question about a connection. A nil rule means no answer
// arrived in time. Ask must return within a bounded time.
type UI interface {
	Ask(con *conman.Connection) *rule.Rule
}

// RuleBook holds the daemon's rules.
type RuleBook interface {
	FindFirstMatch(con *conman.Connection) *rule.Rule
	Keep(answer *rule.Rule)
}

// Settle decides a held connection with the rule that answers its question.
// A nil decision means the default action.
type Settle[T any] func(connection T, decision *rule.Rule)

// Asker asks the UI one question per key, several keys at once, and settles
// every connection held for a question with its answer.
type Asker[T any] struct {
	desk   *desk[waiting[T]]
	recent *recentDecisions
	ui     UI
	book   RuleBook
	settle Settle[T]
}

type waiting[T any] struct {
	con        *conman.Connection
	connection T
}

// NewAsker returns an asker bounded by limits.
func NewAsker[T any](limits Limits, ui UI, book RuleBook, settle Settle[T]) *Asker[T] {
	return &Asker[T]{
		desk:   newDesk[waiting[T]](limits),
		recent: newRecentDecisions(limits.RememberedSockets),
		ui:     ui,
		book:   book,
		settle: settle,
	}
}

// Submit holds connection until the question about con is answered, and asks
// the UI if that question is not open yet. Submit never blocks on the UI.
// With Asking, Held and Repeated, settle receives connection exactly once.
func (a *Asker[T]) Submit(con *conman.Connection, connection T) Admission {
	if decision, found := a.recent.lookup(socketKeyOf(con)); found {
		a.settle(connection, decision)
		return Repeated
	}
	key := KeyOf(con)
	admission := a.desk.admit(key, waiting[T]{con: con, connection: connection})
	if admission == Asking {
		go a.ask(key, con)
	}
	return admission
}

func (a *Asker[T]) ask(key Key, con *conman.Connection) {
	decision := a.decide(con)
	rememberSockets := func(held []waiting[T]) {
		for _, socket := range held {
			a.recent.remember(socketKeyOf(socket.con), decision)
		}
	}
	for _, held := range a.desk.close(key, rememberSockets) {
		a.settle(held.connection, decision)
	}
}

func (a *Asker[T]) decide(con *conman.Connection) *rule.Rule {
	if keptMeanwhile := a.book.FindFirstMatch(con); keptMeanwhile != nil {
		return keptMeanwhile
	}
	answer := a.ui.Ask(con)
	if answer != nil {
		a.book.Keep(answer)
	}
	return answer
}
