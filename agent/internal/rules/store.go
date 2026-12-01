// SPDX-License-Identifier: GPL-3.0-or-later

// Package rules keeps the agent's copy of the daemon rules and sends rule
// changes to the daemon.
package rules

import (
	"sort"
	"sync"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
)

// Store is the rule list the UI shows and edits.
type Store struct {
	daemon  *daemonlink.Link
	clock   expiryClock
	changed func()

	mu    sync.Mutex
	rules map[string]*protocol.Rule
}

// NewStore returns an empty store that sends changes over daemon. changed
// is called after every change.
func NewStore(daemon *daemonlink.Link, changed func()) *Store {
	return &Store{
		daemon:  daemon,
		clock:   systemClock(),
		changed: changed,
		rules:   make(map[string]*protocol.Rule),
	}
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
	if err := s.daemon.Request(&protocol.Notification{Type: protocol.Action_CHANGE_RULE, Rules: []*protocol.Rule{rule}}); err != nil {
		return err
	}
	s.Remember(rule)
	return nil
}

// Delete removes a rule from the daemon.
func (s *Store) Delete(name string) error {
	if err := s.daemon.Request(&protocol.Notification{Type: protocol.Action_DELETE_RULE, Rules: []*protocol.Rule{{Name: name}}}); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.rules, name)
	s.mu.Unlock()
	s.changed()
	return nil
}
