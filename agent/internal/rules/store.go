// SPDX-License-Identifier: GPL-3.0-or-later

// Package rules keeps the agent's copy of the daemon rules and sends rule
// changes to the daemon.
package rules

import (
	"errors"
	"sort"
	"sync"
	"time"

	"sailsnitch/agent/internal/protocol"
)

// ErrDaemonNotConnected is returned when a change cannot reach the daemon.
var ErrDaemonNotConnected = errors.New("daemon is not connected")

// Sender delivers a notification to the daemon.
type Sender func(*protocol.Notification) error

// Store is the rule list the UI shows and edits.
type Store struct {
	mu      sync.Mutex
	rules   map[string]*protocol.Rule
	send    Sender
	changed func()
}

// NewStore returns an empty store. changed is called after every change.
func NewStore(changed func()) *Store {
	return &Store{rules: make(map[string]*protocol.Rule), changed: changed}
}

// Connect sets how changes reach the daemon; nil disconnects.
func (s *Store) Connect(send Sender) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send = send
}

// ReplaceAll replaces the copy with the daemon's rules.
func (s *Store) ReplaceAll(rules []*protocol.Rule) {
	s.mu.Lock()
	s.rules = make(map[string]*protocol.Rule, len(rules))
	for _, rule := range rules {
		s.rules[rule.GetName()] = rule
	}
	s.mu.Unlock()
	s.changed()
}

// Remember records a rule the daemon created from a prompt answer.
func (s *Store) Remember(rule *protocol.Rule) {
	s.mu.Lock()
	s.rules[rule.GetName()] = rule
	s.mu.Unlock()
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
	if err := s.notifyDaemon(protocol.Action_CHANGE_RULE, rule); err != nil {
		return err
	}
	s.Remember(rule)
	return nil
}

// Delete removes a rule from the daemon.
func (s *Store) Delete(name string) error {
	if err := s.notifyDaemon(protocol.Action_DELETE_RULE, &protocol.Rule{Name: name}); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.rules, name)
	s.mu.Unlock()
	s.changed()
	return nil
}

func (s *Store) notifyDaemon(action protocol.Action, rule *protocol.Rule) error {
	s.mu.Lock()
	send := s.send
	s.mu.Unlock()
	if send == nil {
		return ErrDaemonNotConnected
	}
	return send(&protocol.Notification{
		Id:    uint64(time.Now().UnixNano()),
		Type:  action,
		Rules: []*protocol.Rule{rule},
	})
}
