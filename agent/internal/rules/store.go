// SPDX-License-Identifier: GPL-3.0-or-later

// Package rules keeps the agent's copy of the daemon rules and sends rule
// changes to the daemon.
package rules

import (
	"sort"
	"sync"
	"time"

	"sailsnitch/agent/internal/protocol"
)

// Store is the rule list the UI shows and edits.
type Store struct {
	daemon  *daemonLink
	clock   expiryClock
	changed func()

	mu    sync.Mutex
	rules map[string]*protocol.Rule
}

// NewStore returns an empty store. changed is called after every change.
// A change fails when the daemon does not confirm it within replyTimeout.
func NewStore(changed func(), replyTimeout time.Duration) *Store {
	return &Store{
		daemon:  newDaemonLink(replyTimeout),
		clock:   systemClock(),
		changed: changed,
		rules:   make(map[string]*protocol.Rule),
	}
}

// Connect makes send the way changes reach the daemon until disconnect is
// called. A newer connection stays in place when an older one disconnects.
func (s *Store) Connect(send Sender) (disconnect func()) {
	return s.daemon.connect(send)
}

// Acknowledge passes the daemon's reply to the change waiting for it.
func (s *Store) Acknowledge(reply *protocol.NotificationReply) {
	s.daemon.acknowledge(reply)
}

// ReplaceAll replaces the copy with the daemon's rules.
func (s *Store) ReplaceAll(rules []*protocol.Rule) {
	s.mu.Lock()
	s.rules = make(map[string]*protocol.Rule, len(rules))
	for _, rule := range rules {
		s.rules[rule.GetName()] = rule
	}
	s.mu.Unlock()
	for _, rule := range rules {
		s.scheduleExpiry(rule)
	}
	s.changed()
}

// Remember records a rule the daemon created from a prompt answer.
func (s *Store) Remember(rule *protocol.Rule) {
	s.mu.Lock()
	s.rules[rule.GetName()] = rule
	s.mu.Unlock()
	s.scheduleExpiry(rule)
	s.changed()
}

// List returns the rules sorted by name.
func (s *Store) List() []*protocol.Rule {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*protocol.Rule, 0, len(s.rules))
	for _, rule := range s.rules {
		list = append(list, rule)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].GetName() < list[j].GetName() })
	return list
}

// Set adds or replaces a rule in the daemon.
func (s *Store) Set(rule *protocol.Rule) error {
	s.startLifetime(rule)
	if err := s.daemon.request(protocol.Action_CHANGE_RULE, rule); err != nil {
		return err
	}
	s.Remember(rule)
	return nil
}

// Delete removes a rule from the daemon.
func (s *Store) Delete(name string) error {
	if err := s.daemon.request(protocol.Action_DELETE_RULE, &protocol.Rule{Name: name}); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.rules, name)
	s.mu.Unlock()
	s.changed()
	return nil
}
