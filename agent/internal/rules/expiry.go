// SPDX-License-Identifier: GPL-3.0-or-later

package rules

import (
	"time"

	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/ruleduration"
)

type expiryClock struct {
	now       func() time.Time
	afterFunc func(delay time.Duration, run func())
}

func systemClock() expiryClock {
	return expiryClock{
		now:       time.Now,
		afterFunc: func(delay time.Duration, run func()) { time.AfterFunc(delay, run) },
	}
}

// startLifetime makes a timed rule live from now on, as the daemon starts
// its expiry timer when it receives the rule.
func (s *Store) startLifetime(rule *protocol.Rule) {
	if _, timed := ruleduration.Timed(rule.GetDuration()); timed {
		rule.Created = s.clock.now().Unix()
	}
}

// The daemon does not report expiry.
func (s *Store) scheduleExpiry(rule *protocol.Rule) {
	lifetime, timed := ruleduration.Timed(rule.GetDuration())
	if !timed {
		return
	}
	expiresAt := time.Unix(rule.GetCreated(), 0).Add(lifetime)
	s.clock.afterFunc(max(expiresAt.Sub(s.clock.now()), 0), func() { s.expire(rule) })
}

func (s *Store) expire(rule *protocol.Rule) {
	s.mu.Lock()
	stillListed := s.rules[rule.GetName()] == rule
	if stillListed {
		delete(s.rules, rule.GetName())
	}
	s.mu.Unlock()
	if stillListed {
		s.changed()
	}
}
