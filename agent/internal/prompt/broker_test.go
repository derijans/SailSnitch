// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"sailsnitch/agent/internal/protocol"
)

const (
	testTimeout   = 2 * time.Second
	noQuietPeriod = 0
)

type testTiming struct {
	timeout time.Duration
	quiet   time.Duration
}

func (t *testTiming) PromptTimeout() time.Duration { return t.timeout }
func (t *testTiming) QuietPeriod() time.Duration   { return t.quiet }

type recordingPresenter struct {
	presented chan Question
	withdrawn atomic.Int32
}

func newRecordingPresenter() *recordingPresenter {
	return &recordingPresenter{presented: make(chan Question, 8)}
}

func (p *recordingPresenter) Present(question Question) (func(), error) {
	p.presented <- question
	return func() { p.withdrawn.Add(1) }, nil
}

func (p *recordingPresenter) next(t *testing.T) Question {
	t.Helper()
	select {
	case question := <-p.presented:
		return question
	case <-time.After(testTimeout):
		t.Fatal("no question was presented")
		return Question{}
	}
}

type askResult struct {
	answer Answer
	err    error
}

func askAsync(broker *Broker, connection *protocol.Connection) <-chan askResult {
	results := make(chan askResult, 1)
	go func() {
		answer, _, err := broker.Ask(context.Background(), connection)
		results <- askResult{answer, err}
	}()
	return results
}

func browserTo(host string) *protocol.Connection {
	return &protocol.Connection{AppIdentity: "app:sailfish-browser", Protocol: "tcp", DstHost: host, DstIp: "198.51.100.7", DstPort: 443}
}

func TestAnswerByTokenResolvesTheQuestion(t *testing.T) {
	presenter := newRecordingPresenter()
	broker := NewBroker(presenter, &testTiming{timeout: testTimeout, quiet: noQuietPeriod})

	result := askAsync(broker, browserTo("jolla.com"))
	question := presenter.next(t)

	if !broker.Answer(question.Token, QuickAllow) {
		t.Fatal("Answer() rejected the token of the presented question")
	}
	if got := <-result; got.err != nil || !reflect.DeepEqual(got.answer, QuickAllow) {
		t.Fatalf("Ask() = %+v, %v; want QuickAllow", got.answer, got.err)
	}
	if presenter.withdrawn.Load() != 1 {
		t.Fatal("answered prompt was not withdrawn")
	}
}

func TestTokenWorksOnlyOnce(t *testing.T) {
	presenter := newRecordingPresenter()
	broker := NewBroker(presenter, &testTiming{timeout: testTimeout, quiet: noQuietPeriod})
	result := askAsync(broker, browserTo("jolla.com"))
	question := presenter.next(t)

	broker.Answer(question.Token, QuickDeny)
	<-result

	if broker.Answer(question.Token, QuickAllow) {
		t.Fatal("a used token was accepted again")
	}
}

func TestUnansweredQuestionTimesOut(t *testing.T) {
	presenter := newRecordingPresenter()
	broker := NewBroker(presenter, &testTiming{timeout: 50 * time.Millisecond, quiet: noQuietPeriod})

	_, _, err := broker.Ask(context.Background(), browserTo("jolla.com"))

	if !errors.Is(err, ErrUnanswered) {
		t.Fatalf("Ask() error = %v, want ErrUnanswered", err)
	}
	if presenter.withdrawn.Load() != 1 {
		t.Fatal("timed out prompt was not withdrawn")
	}
}

func TestIdenticalQuestionsShareOnePrompt(t *testing.T) {
	presenter := newRecordingPresenter()
	broker := NewBroker(presenter, &testTiming{timeout: testTimeout, quiet: noQuietPeriod})

	first := askAsync(broker, browserTo("jolla.com"))
	question := presenter.next(t)
	second := askAsync(broker, browserTo("jolla.com"))
	time.Sleep(50 * time.Millisecond)
	broker.Answer(question.Token, QuickAllow)

	for _, result := range []<-chan askResult{first, second} {
		if got := <-result; got.err != nil || !reflect.DeepEqual(got.answer, QuickAllow) {
			t.Fatalf("coalesced Ask() = %+v, %v; want QuickAllow", got.answer, got.err)
		}
	}
	if len(presenter.presented) != 0 {
		t.Fatal("identical question was presented twice")
	}
}

func TestAppHasOnlyOneOpenPrompt(t *testing.T) {
	presenter := newRecordingPresenter()
	broker := NewBroker(presenter, &testTiming{timeout: testTimeout, quiet: noQuietPeriod})

	askAsync(broker, browserTo("jolla.com"))
	first := presenter.next(t)
	second := askAsync(broker, browserTo("example.org"))

	select {
	case question := <-presenter.presented:
		t.Fatalf("second prompt %s shown while the first is open", question.Destination())
	case <-time.After(100 * time.Millisecond):
	}
	broker.Answer(first.Token, QuickAllow)
	queued := presenter.next(t)
	broker.Answer(queued.Token, QuickDeny)
	if got := <-second; !reflect.DeepEqual(got.answer, QuickDeny) {
		t.Fatalf("queued Ask() = %+v, want QuickDeny", got.answer)
	}
}
