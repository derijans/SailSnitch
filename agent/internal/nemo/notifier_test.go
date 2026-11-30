// SPDX-License-Identifier: GPL-3.0-or-later

package nemo

import (
	"strings"
	"testing"

	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
)

func remoteActionCall(t *testing.T, notifier *Notifier, action string) (service, method string) {
	t.Helper()
	question := prompt.Question{Token: "t1", Connection: &protocol.Connection{}}
	value, ok := notifier.hints(question, "summary", "body")["x-nemo-remote-action-"+action].Value().(string)
	if !ok {
		t.Fatalf("remote action %q is missing", action)
	}
	fields := strings.Fields(value)
	return fields[0], fields[3]
}

func TestTappingOpensAppWhileButtonsAnswerAgent(t *testing.T) {
	notifier := &Notifier{targets: ActionTargets{
		Answers: ActionTarget{Service: "org.sailsnitch.Agent", Path: "/org/sailsnitch/Agent", Interface: "org.sailsnitch.Agent"},
		Details: ActionTarget{Service: "org.sailsnitch.App", Path: "/org/sailsnitch/App", Interface: "org.sailsnitch.App"},
	}}

	if service, method := remoteActionCall(t, notifier, "default"); service != "org.sailsnitch.App" || method != ShowQuestionMethod {
		t.Errorf("tap calls %s %s, want org.sailsnitch.App %s", service, method, ShowQuestionMethod)
	}
	for _, button := range []string{QuickAllow, QuickDeny} {
		if service, method := remoteActionCall(t, notifier, button); service != "org.sailsnitch.Agent" || method != AnswerMethod {
			t.Errorf("%s button calls %s %s, want org.sailsnitch.Agent %s", button, service, method, AnswerMethod)
		}
	}
}
