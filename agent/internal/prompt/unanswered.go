// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"sync"
	"time"
)

type unansweredQuestions struct {
	quietPeriod func() time.Duration
	now         func() time.Time

	mu         sync.Mutex
	quietUntil map[string]time.Time
}

func newUnansweredQuestions(quietPeriod func() time.Duration) *unansweredQuestions {
	return &unansweredQuestions{quietPeriod: quietPeriod, now: time.Now, quietUntil: make(map[string]time.Time)}
}

func (u *unansweredQuestions) remember(key string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	now := u.now()
	u.forgetExpired(now)
	u.quietUntil[key] = now.Add(u.quietPeriod())
}

func (u *unansweredQuestions) askedRecently(key string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	until, found := u.quietUntil[key]
	return found && u.now().Before(until)
}

func (u *unansweredQuestions) forgetExpired(now time.Time) {
	for key, until := range u.quietUntil {
		if !now.Before(until) {
			delete(u.quietUntil, key)
		}
	}
}
