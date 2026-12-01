// SPDX-License-Identifier: GPL-3.0-or-later

package rules

import (
	"testing"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
)

type fakeClock struct {
	current time.Time
	delays  []time.Duration
	pending []func()
}

func (c *fakeClock) expiryClock() expiryClock {
	return expiryClock{
		now: func() time.Time { return c.current },
		afterFunc: func(delay time.Duration, run func()) {
			c.delays = append(c.delays, delay)
			c.pending = append(c.pending, run)
		},
	}
}

func (c *fakeClock) fireAll() {
	pending := c.pending
	c.pending = nil
	for _, run := range pending {
		run()
	}
}

func storeWithFakeClock(changed func()) (*Store, *fakeClock, *daemonlink.Link) {
	clock := &fakeClock{current: time.Unix(1764500000, 0)}
	store, link := newTestStore(changed, testReplyTimeout)
	store.clock = clock.expiryClock()
	return store, clock, link
}

func TestTimedRuleLeavesListWhenDaemonExpiresIt(t *testing.T) {
	changes := 0
	store, clock, link := storeWithFakeClock(func() { changes++ })
	connectFakeDaemon(link, protocol.NotificationReplyCode_OK)

	if err := store.Set(&protocol.Rule{Name: "allow-30s-curl", Duration: "30s", Created: 1}); err != nil {
		t.Fatal(err)
	}
	if len(clock.delays) != 1 || clock.delays[0] != 30*time.Second {
		t.Fatalf("expiry delays = %v, want one of 30s from now", clock.delays)
	}

	clock.fireAll()

	if len(store.List()) != 0 || changes != 2 {
		t.Fatalf("rules = %v after %d changes, want none after 2", listedNames(store), changes)
	}
}

func TestDaemonRulesExpireAtTheirCreationTimePlusLifetime(t *testing.T) {
	store, clock, _ := storeWithFakeClock(func() {})
	created := clock.current.Add(-10 * time.Minute).Unix()

	store.ReplaceAll([]*protocol.Rule{
		{Name: "deny-15m-tracker", Duration: "15m", Created: created},
		{Name: "allow-always-browser", Duration: "always", Created: created},
		{Name: "allow-restart-curl", Duration: "until restart", Created: created},
	})

	if len(clock.delays) != 1 || clock.delays[0] != 5*time.Minute {
		t.Fatalf("expiry delays = %v, want only the 15m rule after 5m", clock.delays)
	}
}

func TestOlderTimerKeepsReplacedRule(t *testing.T) {
	store, clock, _ := storeWithFakeClock(func() {})
	store.Remember(&protocol.Rule{Name: "allow-5m-curl", Duration: "5m", Created: clock.current.Unix()})
	staleTimers := clock.pending
	clock.pending = nil

	store.Remember(&protocol.Rule{Name: "allow-5m-curl", Duration: "5m", Created: clock.current.Unix()})
	for _, run := range staleTimers {
		run()
	}

	if names := listedNames(store); len(names) != 1 {
		t.Fatalf("rules = %v, want the newer allow-5m-curl kept", names)
	}
}
