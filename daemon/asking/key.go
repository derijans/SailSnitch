// SPDX-License-Identifier: GPL-3.0-or-later

// Package asking asks the UI about connections that no rule matches. Questions
// from different apps are open at the same time, and repeated connections wait
// for the answer to their open question.
package asking

import "sailsnitch/daemon/conman"

// Key identifies one question. The agent coalesces its prompts by the same
// fields, so one daemon question is always one agent prompt.
type Key struct {
	App         string
	Protocol    string
	Destination string
	Port        uint
}

// KeyOf returns the question key of a connection. The destination is the
// host name when known, otherwise the IP address.
func KeyOf(con *conman.Connection) Key {
	destination := con.DstHost
	if destination == "" {
		destination = con.DstIP.String()
	}
	return Key{
		App:         con.Identity.Key(),
		Protocol:    con.Protocol,
		Destination: destination,
		Port:        con.DstPort,
	}
}
