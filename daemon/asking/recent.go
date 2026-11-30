// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import (
	"sync"
	"time"

	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/rule"
)

// repeatWindow covers the TCP SYN retransmissions of one socket with the
// default tcp_syn_retries of 6, which give up after about 127 s.
const repeatWindow = 2 * time.Minute

type socketKey struct {
	Protocol        string
	Source          string
	SourcePort      uint
	Destination     string
	DestinationPort uint
}

func socketKeyOf(con *conman.Connection) socketKey {
	return socketKey{
		Protocol:        con.Protocol,
		Source:          con.SrcIP.String(),
		SourcePort:      con.SrcPort,
		Destination:     con.DstIP.String(),
		DestinationPort: con.DstPort,
	}
}

type recentDecision struct {
	decision *rule.Rule
	until    time.Time
}

type recentDecisions struct {
	capacity int
	now      func() time.Time

	mu      sync.Mutex
	decided map[socketKey]recentDecision
}

func newRecentDecisions(capacity int) *recentDecisions {
	return &recentDecisions{capacity: capacity, now: time.Now, decided: make(map[socketKey]recentDecision)}
}

func (r *recentDecisions) remember(socket socketKey, decision *rule.Rule) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	if len(r.decided) >= r.capacity {
		r.forgetExpired(now)
	}
	if len(r.decided) < r.capacity {
		r.decided[socket] = recentDecision{decision: decision, until: now.Add(repeatWindow)}
	}
}

func (r *recentDecisions) lookup(socket socketKey) (*rule.Rule, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	recent, found := r.decided[socket]
	if !found || !r.now().Before(recent.until) {
		return nil, false
	}
	return recent.decision, true
}

func (r *recentDecisions) forgetExpired(now time.Time) {
	for socket, recent := range r.decided {
		if !now.Before(recent.until) {
			delete(r.decided, socket)
		}
	}
}
