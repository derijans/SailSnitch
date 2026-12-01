// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"errors"
	"fmt"
)

// Defaults is the answer the prompt page starts from.
type Defaults struct {
	Action    Action
	Duration  Duration
	Target    Target
	AlsoMatch []Field
}

// StandardDefaults deny the asking app for 12 hours, as OpenSnitch does.
var StandardDefaults = Defaults{Action: Deny, Duration: "12h", Target: TargetApp}

var targetsUsableAsDefault = map[Target]bool{
	TargetApp:     true,
	TargetCommand: true,
	TargetHost:    true,
	TargetIP:      true,
	TargetPort:    true,
	TargetUser:    true,
}

var fallbackTargets = []Target{TargetApp, TargetUser}

// Validate checks that the defaults can answer any question.
func (d Defaults) Validate() error {
	switch {
	case !knownActions[d.Action]:
		return fmt.Errorf("unknown action %q", d.Action)
	case !d.Duration.isKnown():
		return fmt.Errorf("unknown duration %q", d.Duration)
	case !targetsUsableAsDefault[d.Target]:
		return fmt.Errorf("target %q cannot be a default", d.Target)
	}
	return d.validateAlsoMatch()
}

func (d Defaults) validateAlsoMatch() error {
	seen := map[Field]bool{Field(d.Target): true}
	for _, field := range d.AlsoMatch {
		_, known := fieldAvailable[field]
		switch {
		case !known:
			return fmt.Errorf("unknown field %q", field)
		case field == FieldProcess:
			return errors.New("the process id cannot be a default field")
		case seen[field]:
			return fmt.Errorf("field %q is matched twice", field)
		}
		seen[field] = true
	}
	return nil
}

// AnswerFor fits the defaults to question. A target the question does not
// know falls back to the asking app, and unknown fields are left out.
func (d Defaults) AnswerFor(question Question) Answer {
	answer := Answer{Action: d.Action, Duration: d.Duration, Target: d.availableTarget(question)}
	for _, field := range d.AlsoMatch {
		if field != Field(answer.Target) && fieldAvailable[field](question.Connection) {
			answer.AlsoMatch = append(answer.AlsoMatch, field)
		}
	}
	return answer
}

func (d Defaults) availableTarget(question Question) Target {
	for _, target := range append([]Target{d.Target}, fallbackTargets...) {
		if targetAvailable[target](question) {
			return target
		}
	}
	return TargetUser
}
