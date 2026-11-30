// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	shortPromptTimeout = 50 * time.Millisecond
	testQuietPeriod    = 30 * time.Second
)

type fakeClock struct {
	current time.Time
}

func (c *fakeClock) now() time.Time {
	return c.current
}

func brokerWithClock(presenter Presenter) (*Broker, *fakeClock) {
	clock := &fakeClock{current: time.Unix(1_800_000_000, 0)}
	broker := NewBroker(presenter, shortPromptTimeout, testQuietPeriod)
	broker.unanswered.now = clock.now
	return broker, clock
}

func letQuestionTimeOut(t *testing.T, broker *Broker, presenter *recordingPresenter, host string) {
	t.Helper()
	if _, _, err := broker.Ask(context.Background(), browserTo(host)); !errors.Is(err, ErrUnanswered) {
		t.Fatalf("Ask() error = %v, want ErrUnanswered", err)
	}
	presenter.next(t)
}

func TestUnansweredQuestionIsNotAskedAgainDuringTheQuietPeriod(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, clock := brokerWithClock(presenter)
	letQuestionTimeOut(t, broker, presenter, "jolla.com")

	clock.current = clock.current.Add(testQuietPeriod - time.Second)
	_, _, err := broker.Ask(context.Background(), browserTo("jolla.com"))

	if !errors.Is(err, ErrRecentlyUnanswered) || !errors.Is(err, ErrUnanswered) {
		t.Fatalf("repeated Ask() error = %v, want ErrRecentlyUnanswered", err)
	}
	if len(presenter.presented) != 0 {
		t.Fatal("the unanswered question was presented again during its quiet period")
	}
}

func TestOtherDestinationsAreAskedDuringTheQuietPeriod(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, _ := brokerWithClock(presenter)
	letQuestionTimeOut(t, broker, presenter, "jolla.com")

	letQuestionTimeOut(t, broker, presenter, "example.org")
}

func TestUnansweredQuestionIsAskedAgainAfterTheQuietPeriod(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, clock := brokerWithClock(presenter)
	letQuestionTimeOut(t, broker, presenter, "jolla.com")

	clock.current = clock.current.Add(testQuietPeriod)

	letQuestionTimeOut(t, broker, presenter, "jolla.com")
}

func TestAnsweredQuestionIsAskedAgain(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, _ := brokerWithClock(presenter)
	broker.timeout = testTimeout
	first := askAsync(broker, browserTo("jolla.com"))
	broker.Answer(presenter.next(t).Token, Answer{Action: Deny, Duration: Once, Scope: ThisDestination})
	<-first

	second := askAsync(broker, browserTo("jolla.com"))

	broker.Answer(presenter.next(t).Token, QuickAllow)
	if got := <-second; got.err != nil || got.answer != QuickAllow {
		t.Fatalf("Ask() after a one-time answer = %+v, %v; want a new prompt answered QuickAllow", got.answer, got.err)
	}
}
