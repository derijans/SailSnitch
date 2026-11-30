// SPDX-License-Identifier: GPL-3.0-or-later

package recent

import (
	"testing"

	"sailsnitch/agent/internal/protocol"
)

func eventTo(host string) *protocol.Event {
	return &protocol.Event{Connection: &protocol.Connection{DstHost: host}}
}

func latestHosts(events *Events) []string {
	var hosts []string
	for _, event := range events.Latest() {
		hosts = append(hosts, event.GetConnection().GetDstHost())
	}
	return hosts
}

func TestEventsOfEarlierPingsAreKept(t *testing.T) {
	events := NewEvents(10)

	events.Update([]*protocol.Event{eventTo("a.example"), eventTo("b.example")})
	events.Update(nil)
	events.Update([]*protocol.Event{eventTo("c.example")})

	hosts := latestHosts(events)
	if len(hosts) != 3 || hosts[0] != "c.example" || hosts[1] != "b.example" || hosts[2] != "a.example" {
		t.Fatalf("latest = %v, want c, b, a", hosts)
	}
}

func TestOnlyTheNewestEventsAreKept(t *testing.T) {
	events := NewEvents(2)

	events.Update([]*protocol.Event{eventTo("a.example"), eventTo("b.example"), eventTo("c.example")})
	events.Update([]*protocol.Event{eventTo("d.example")})

	hosts := latestHosts(events)
	if len(hosts) != 2 || hosts[0] != "d.example" || hosts[1] != "c.example" {
		t.Fatalf("latest = %v, want d, c", hosts)
	}
}
