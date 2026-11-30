// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import (
	"testing"
	"time"

	"sailsnitch/daemon/rule"
)

type fakeClock struct{ current time.Time }

func (c *fakeClock) now() time.Time { return c.current }

func newRecentWithClock(capacity int) (*recentDecisions, *fakeClock) {
	clock := &fakeClock{current: time.Unix(1_800_000_000, 0)}
	recent := newRecentDecisions(capacity)
	recent.now = clock.now
	return recent, clock
}

func socketOnPort(port uint) socketKey {
	return socketKey{Protocol: "tcp", Source: "192.0.2.100", SourcePort: port, Destination: "192.0.2.1", DestinationPort: 443}
}

func TestRecentDecisionLastsTheRepeatWindow(t *testing.T) {
	recent, clock := newRecentWithClock(4)
	deny := ruleWith("deny-once", rule.Deny)
	recent.remember(socketOnPort(40000), deny)

	clock.current = clock.current.Add(repeatWindow - time.Second)
	if got, found := recent.lookup(socketOnPort(40000)); !found || got != deny {
		t.Errorf("lookup inside the window = %v, %t; want the decision", got, found)
	}
	clock.current = clock.current.Add(time.Second)
	if _, found := recent.lookup(socketOnPort(40000)); found {
		t.Error("decision still found after the window")
	}
}

func TestRecentUnansweredDecisionIsRemembered(t *testing.T) {
	recent, _ := newRecentWithClock(4)
	recent.remember(socketOnPort(40000), nil)

	if got, found := recent.lookup(socketOnPort(40000)); !found || got != nil {
		t.Errorf("lookup = %v, %t; want the default action", got, found)
	}
}

func TestRecentDecisionsStayWithinCapacity(t *testing.T) {
	recent, clock := newRecentWithClock(2)
	recent.remember(socketOnPort(40000), nil)
	recent.remember(socketOnPort(40001), nil)

	recent.remember(socketOnPort(40002), nil)
	if _, found := recent.lookup(socketOnPort(40002)); found {
		t.Error("a decision was remembered beyond the capacity")
	}

	clock.current = clock.current.Add(repeatWindow)
	recent.remember(socketOnPort(40003), nil)
	if _, found := recent.lookup(socketOnPort(40003)); !found {
		t.Error("expired decisions did not make room")
	}
	if size := len(recent.decided); size != 1 {
		t.Errorf("remembered %d sockets after expiry, want 1", size)
	}
}
