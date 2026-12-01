// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"reflect"
	"testing"

	"sailsnitch/agent/internal/protocol"
)

func TestDefaultsAnswerKeepsEveryChoiceTheQuestionKnows(t *testing.T) {
	defaults := Defaults{Action: Allow, Duration: Always, Target: TargetHost, AlsoMatch: []Field{FieldPort, FieldUser}}

	answer := defaults.AnswerFor(curlQuestion())

	want := Answer{Action: Allow, Duration: Always, Target: TargetHost, AlsoMatch: []Field{FieldPort, FieldUser}}
	if !reflect.DeepEqual(answer, want) {
		t.Errorf("answer = %+v, want %+v", answer, want)
	}
	if err := answer.validateFor(curlQuestion()); err != nil {
		t.Errorf("default answer is not valid: %v", err)
	}
}

func TestDefaultsAnswerFallsBackToTheAppWithoutTheTarget(t *testing.T) {
	question := curlQuestion()
	question.Connection.DstHost = ""
	defaults := Defaults{Action: Deny, Duration: UntilRestart, Target: TargetHost, AlsoMatch: []Field{FieldHost, FieldIP}}

	answer := defaults.AnswerFor(question)

	want := Answer{Action: Deny, Duration: UntilRestart, Target: TargetApp, AlsoMatch: []Field{FieldIP}}
	if !reflect.DeepEqual(answer, want) {
		t.Errorf("answer = %+v, want %+v", answer, want)
	}
	if err := answer.validateFor(question); err != nil {
		t.Errorf("default answer is not valid: %v", err)
	}
}

func TestDefaultsAnswerWithoutAppMatchesTheUser(t *testing.T) {
	question := Question{Connection: &protocol.Connection{Protocol: "udp", DstIp: "192.0.2.1", DstPort: 53}}

	answer := Defaults{Action: Deny, Duration: Once, Target: TargetCommand}.AnswerFor(question)

	if answer.Target != TargetUser {
		t.Errorf("target = %q, want %q", answer.Target, TargetUser)
	}
	if err := answer.validateFor(question); err != nil {
		t.Errorf("default answer is not valid: %v", err)
	}
}

func TestDefaultsAnswerDropsTheFieldTheFallbackTargets(t *testing.T) {
	question := curlQuestion()
	question.Connection.ProcessArgs = nil
	question.Connection.AppIdentity = ""

	answer := Defaults{Action: Deny, Duration: Once, Target: TargetCommand, AlsoMatch: []Field{FieldUser}}.AnswerFor(question)

	if answer.Target != TargetUser || len(answer.AlsoMatch) != 0 {
		t.Errorf("answer = %+v, want user target without fields", answer)
	}
	if err := answer.validateFor(question); err != nil {
		t.Errorf("default answer is not valid: %v", err)
	}
}

func TestDefaultsValidation(t *testing.T) {
	valid := []Defaults{
		StandardDefaults,
		{Action: Reject, Duration: "15m", Target: TargetPort, AlsoMatch: []Field{FieldHost, FieldChecksum}},
		{Action: Allow, Duration: Always, Target: TargetCommand},
	}
	for _, defaults := range valid {
		if err := defaults.Validate(); err != nil {
			t.Errorf("Validate(%+v) = %v", defaults, err)
		}
	}
	invalid := map[string]Defaults{
		"unknown action":      {Action: "accept", Duration: Once, Target: TargetApp},
		"unknown duration":    {Action: Deny, Duration: "forever", Target: TargetApp},
		"domain target":       {Action: Deny, Duration: Once, Target: TargetDomain},
		"process target":      {Action: Deny, Duration: Once, Target: TargetProcess},
		"unknown target":      {Action: Deny, Duration: Once, Target: "everything"},
		"process field":       {Action: Deny, Duration: Once, Target: TargetApp, AlsoMatch: []Field{FieldProcess}},
		"unknown field":       {Action: Deny, Duration: Once, Target: TargetApp, AlsoMatch: []Field{"destination"}},
		"field twice":         {Action: Deny, Duration: Once, Target: TargetApp, AlsoMatch: []Field{FieldIP, FieldIP}},
		"field is the target": {Action: Deny, Duration: Once, Target: TargetIP, AlsoMatch: []Field{FieldIP}},
	}
	for name, defaults := range invalid {
		t.Run(name, func(t *testing.T) {
			if err := defaults.Validate(); err == nil {
				t.Errorf("Validate(%+v) accepted", defaults)
			}
		})
	}
}
