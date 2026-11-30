// SPDX-License-Identifier: GPL-3.0-or-later

// Package prompt turns connection questions from the daemon into user
// prompts and their answers into firewall rules.
package prompt

import (
	"strconv"
	"strings"
	"time"

	"sailsnitch/agent/internal/protocol"
)

const unknownIdentityPrefix = "unknown:"

// Question is one pending connection the user has to decide on.
type Question struct {
	Token      string
	Deadline   time.Time
	Connection *protocol.Connection
}

// App is the rule key of the asking process.
func (q Question) App() string {
	return q.Connection.GetAppIdentity()
}

// Destination is the host name when known, otherwise the IP address.
func (q Question) Destination() string {
	if host := q.Connection.GetDstHost(); host != "" {
		return host
	}
	return q.Connection.GetDstIp()
}

// HasKnownApp reports whether a rule may be saved for the asking process.
func (q Question) HasKnownApp() bool {
	return q.App() != "" && !strings.HasPrefix(q.App(), unknownIdentityPrefix)
}

func (q Question) coalescingKey() string {
	return strings.Join([]string{
		q.App(),
		q.Connection.GetProtocol(),
		q.Destination(),
		strconv.FormatUint(uint64(q.Connection.GetDstPort()), 10),
	}, "|")
}
