// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"sailsnitch/agent/internal/protocol"
)

const tokenBytes = 16

// ErrUnanswered is returned when no answer arrives before the prompt timeout.
var ErrUnanswered = errors.New("question was not answered in time")

// ErrRecentlyUnanswered is returned without a prompt while the same
// question is in its quiet period after going unanswered.
var ErrRecentlyUnanswered = fmt.Errorf("%w: the same question went unanswered moments ago", ErrUnanswered)

// Presenter shows a question to the user until the returned function is called.
type Presenter interface {
	Present(question Question) (withdraw func(), err error)
}

// Broker asks the user one question per app at a time. Identical pending
// questions share one prompt. Each answer token works once. A question that
// went unanswered is not asked again during its quiet period.
type Broker struct {
	presenter  Presenter
	timeout    time.Duration
	unanswered *unansweredQuestions

	mu       sync.Mutex
	byKey    map[string]*pendingQuestion
	byToken  map[string]*pendingQuestion
	appTurns map[string]chan struct{}
}

type pendingQuestion struct {
	question Question
	answered chan struct{}
	answer   Answer
}

// NewBroker returns a broker that waits at most timeout for each answer and
// keeps an unanswered question quiet for quietPeriod.
func NewBroker(presenter Presenter, timeout, quietPeriod time.Duration) *Broker {
	return &Broker{
		presenter:  presenter,
		timeout:    timeout,
		unanswered: newUnansweredQuestions(quietPeriod),
		byKey:      make(map[string]*pendingQuestion),
		byToken:    make(map[string]*pendingQuestion),
		appTurns:   make(map[string]chan struct{}),
	}
}

// Ask presents the connection to the user and waits for the answer.
func (b *Broker) Ask(ctx context.Context, connection *protocol.Connection) (Answer, Question, error) {
	if unasked := (Question{Connection: connection}); b.unanswered.askedRecently(unasked.coalescingKey()) {
		return Answer{}, unasked, ErrRecentlyUnanswered
	}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	deadline, _ := ctx.Deadline()
	pending, isNew, err := b.pendingFor(connection, deadline)
	if err != nil {
		return Answer{}, Question{}, err
	}
	if !isNew {
		answer, err := awaitAnswer(ctx, pending)
		return answer, pending.question, err
	}
	defer b.forget(pending)

	turn := b.appTurn(pending.question.App())
	select {
	case turn <- struct{}{}:
		defer func() { <-turn }()
	case <-ctx.Done():
		return Answer{}, pending.question, ErrUnanswered
	}

	withdraw, err := b.presenter.Present(pending.question)
	if err != nil {
		return Answer{}, pending.question, err
	}
	defer withdraw()
	answer, err := awaitAnswer(ctx, pending)
	if errors.Is(err, ErrUnanswered) {
		b.unanswered.remember(pending.question.coalescingKey())
	}
	return answer, pending.question, err
}

// Answer resolves the question with token. It reports false for unknown
// or already used tokens.
func (b *Broker) Answer(token string, answer Answer) bool {
	b.mu.Lock()
	pending, found := b.byToken[token]
	delete(b.byToken, token)
	b.mu.Unlock()
	if !found {
		return false
	}
	pending.answer = answer
	close(pending.answered)
	return true
}

// Pending returns the open question with token.
func (b *Broker) Pending(token string) (Question, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	pending, found := b.byToken[token]
	if !found {
		return Question{}, false
	}
	return pending.question, true
}

func (b *Broker) pendingFor(connection *protocol.Connection, deadline time.Time) (*pendingQuestion, bool, error) {
	token, err := newToken()
	if err != nil {
		return nil, false, err
	}
	question := Question{Token: token, Deadline: deadline, Connection: connection}

	b.mu.Lock()
	defer b.mu.Unlock()
	if pending, found := b.byKey[question.coalescingKey()]; found {
		return pending, false, nil
	}
	pending := &pendingQuestion{question: question, answered: make(chan struct{})}
	b.byKey[question.coalescingKey()] = pending
	b.byToken[token] = pending
	return pending, true, nil
}

func (b *Broker) forget(pending *pendingQuestion) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.byKey, pending.question.coalescingKey())
	delete(b.byToken, pending.question.Token)
}

func (b *Broker) appTurn(app string) chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	turn, found := b.appTurns[app]
	if !found {
		turn = make(chan struct{}, 1)
		b.appTurns[app] = turn
	}
	return turn
}

func awaitAnswer(ctx context.Context, pending *pendingQuestion) (Answer, error) {
	select {
	case <-pending.answered:
		return pending.answer, nil
	case <-ctx.Done():
		return Answer{}, ErrUnanswered
	}
}

func newToken() (string, error) {
	random := make([]byte, tokenBytes)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return hex.EncodeToString(random), nil
}
