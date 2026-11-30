// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"

	"sailsnitch/agent/internal/prompt"
)

type recordingBroker struct {
	openToken string
	answered  []prompt.Answer
}

func (b *recordingBroker) Answer(token string, answer prompt.Answer) bool {
	if token != b.openToken {
		return false
	}
	b.answered = append(b.answered, answer)
	return true
}

func (b *recordingBroker) Pending(token string) (prompt.Question, bool) {
	return prompt.Question{Token: token}, token == b.openToken
}

func expectBusError(t *testing.T, err *dbus.Error, name string) {
	t.Helper()
	if err == nil || err.Name != errorNamePrefix+name {
		t.Errorf("error = %v, want %s", err, errorNamePrefix+name)
	}
}

func TestNotificationButtonsGiveQuickAnswers(t *testing.T) {
	broker := &recordingBroker{openToken: "t1"}
	service := &Service{broker: broker}

	if err := service.Answer("t1", "allow"); err != nil {
		t.Fatalf("Answer(allow) = %v", err)
	}
	if len(broker.answered) != 1 || !reflect.DeepEqual(broker.answered[0], prompt.QuickAllow) {
		t.Fatalf("answers = %+v, want QuickAllow", broker.answered)
	}
}

func TestInvalidAnswersAreRejected(t *testing.T) {
	broker := &recordingBroker{openToken: "t1"}
	service := &Service{broker: broker}

	expectBusError(t, service.Answer("t1", "maybe"), "InvalidAnswer")
	expectBusError(t, service.Answer("guess", "allow"), "UnknownQuestion")
	expectBusError(t, service.AnswerWith("t1", "allow", "forever", "any"), "InvalidAnswer")
	if len(broker.answered) != 0 {
		t.Fatalf("invalid calls answered the question: %+v", broker.answered)
	}
}
