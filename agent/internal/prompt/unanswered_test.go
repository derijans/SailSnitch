// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"context"
	"errors"
	"reflect"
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
	broker, clock, _ := brokerWithTiming(presenter)
	return broker, clock
}

func brokerWithTiming(presenter Presenter) (*Broker, *fakeClock, *testTiming) {
	clock := &fakeClock{current: time.Unix(1_800_000_000, 0)}
	timing := &testTiming{timeout: shortPromptTimeout, quiet: testQuietPeriod}
	broker := NewBroker(presenter, timing)
	broker.unanswered.now = clock.now
	return broker, clock, timing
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
	broker, _, timing := brokerWithTiming(presenter)
	timing.timeout = testTimeout
	first := askAsync(broker, browserTo("jolla.com"))
	broker.Answer(presenter.next(t).Token, QuickDeny)
	<-first

	second := askAsync(broker, browserTo("jolla.com"))

	broker.Answer(presenter.next(t).Token, QuickAllow)
	if got := <-second; got.err != nil || !reflect.DeepEqual(got.answer, QuickAllow) {
		t.Fatalf("Ask() after a one-time answer = %+v, %v; want a new prompt answered QuickAllow", got.answer, got.err)
	}
}

func TestChangedQuietPeriodAppliesToTheNextUnansweredQuestion(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, _, timing := brokerWithTiming(presenter)
	timing.quiet = noQuietPeriod
	letQuestionTimeOut(t, broker, presenter, "jolla.com")
	letQuestionTimeOut(t, broker, presenter, "jolla.com")

	timing.quiet = testQuietPeriod
	letQuestionTimeOut(t, broker, presenter, "jolla.com")
	_, _, err := broker.Ask(context.Background(), browserTo("jolla.com"))

	if !errors.Is(err, ErrRecentlyUnanswered) {
		t.Fatalf("Ask() after the quiet period was switched on = %v, want ErrRecentlyUnanswered", err)
	}
}

func TestChangedPromptTimeoutAppliesToTheNextQuestion(t *testing.T) {
	presenter := newRecordingPresenter()
	broker, _, timing := brokerWithTiming(presenter)
	timing.quiet = noQuietPeriod
	letQuestionTimeOut(t, broker, presenter, "jolla.com")

	const longTimeout = time.Hour
	timing.timeout = longTimeout
	asked := time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _, _, _ = broker.Ask(ctx, browserTo("jolla.com")) }()

	question := presenter.next(t)
	if question.Deadline.Before(asked.Add(longTimeout - time.Minute)) {
		t.Errorf("deadline %v is not about %v after the question", question.Deadline, longTimeout)
	}
}
