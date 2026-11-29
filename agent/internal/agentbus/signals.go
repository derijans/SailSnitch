// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"log/slog"

	"github.com/godbus/dbus/v5"

	"sailsnitch/agent/internal/prompt"
)

const (
	questionAskedSignal = Interface + ".QuestionAsked"
	detailsWantedSignal = Interface + ".DetailsWanted"
	rulesChangedSignal  = Interface + ".RulesChanged"
)

// Signals announces agent events to the SailSnitch app.
type Signals struct {
	bus *dbus.Conn
}

// NewSignals emits on the given bus connection.
func NewSignals(bus *dbus.Conn) *Signals {
	return &Signals{bus: bus}
}

// Present announces a new question. There is nothing to withdraw.
func (s *Signals) Present(question prompt.Question) (func(), error) {
	s.emit(questionAskedSignal, question.Token)
	return func() {}, nil
}

// RulesChanged tells the app to reload the rules.
func (s *Signals) RulesChanged() {
	s.emit(rulesChangedSignal)
}

// DetailsWanted asks the app to open the prompt page for token.
func (s *Signals) DetailsWanted(token string) {
	s.emit(detailsWantedSignal, token)
}

func (s *Signals) emit(signal string, values ...any) {
	if err := s.bus.Emit(ObjectPath, signal, values...); err != nil {
		slog.Warn("emit signal", "signal", signal, "error", err)
	}
}
