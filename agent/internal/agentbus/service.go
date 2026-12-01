// SPDX-License-Identifier: GPL-3.0-or-later

// Package agentbus exports the agent on the session bus for notification
// buttons and the SailSnitch app.
package agentbus

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/firewallbackup"
	"sailsnitch/agent/internal/nemo"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
	"sailsnitch/agent/internal/settings"
)

// Bus address of the agent.
const (
	ServiceName = "org.sailsnitch.Agent"
	ObjectPath  = dbus.ObjectPath("/org/sailsnitch/Agent")
	Interface   = "org.sailsnitch.Agent"

	errorNamePrefix = Interface + ".Error."
)

var errUnknownQuestion = errors.New("no open question for this token")

// Broker answers pending questions.
type Broker interface {
	Answer(token string, answer prompt.Answer) bool
	Pending(token string) (prompt.Question, bool)
}

// Service is the exported agent object. Every exported method is a D-Bus method.
type Service struct {
	broker         Broker
	rules          *rules.Store
	events         *recent.Events
	settings       *settings.Store
	daemonSettings *daemonsettings.Mirror
	firewallBackup *firewallbackup.Client
}

// Parts are the agent parts the bus service works with.
type Parts struct {
	Broker         Broker
	Rules          *rules.Store
	Events         *recent.Events
	Settings       *settings.Store
	DaemonSettings *daemonsettings.Mirror
	FirewallBackup *firewallbackup.Client
}

// Target is where notification buttons send their calls.
func Target() nemo.ActionTarget {
	return nemo.ActionTarget{Service: ServiceName, Path: string(ObjectPath), Interface: Interface}
}

// Export claims the bus name and exports the service.
func Export(bus *dbus.Conn, parts Parts) error {
	service := &Service{
		broker:         parts.Broker,
		rules:          parts.Rules,
		events:         parts.Events,
		settings:       parts.Settings,
		daemonSettings: parts.DaemonSettings,
		firewallBackup: parts.FirewallBackup,
	}
	if err := bus.Export(service, ObjectPath, Interface); err != nil {
		return err
	}
	reply, err := bus.RequestName(ServiceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return err
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("bus name %s is already taken", ServiceName)
	}
	return nil
}

// Answer applies a notification button: "allow" or "deny" for this
// app and destination, always.
func (s *Service) Answer(token, choice string) *dbus.Error {
	answers := map[string]prompt.Answer{nemo.QuickAllow: prompt.QuickAllow, nemo.QuickDeny: prompt.QuickDeny}
	answer, known := answers[choice]
	if !known {
		return busError("InvalidAnswer", fmt.Errorf("unknown choice %q", choice))
	}
	return s.resolve(token, answer)
}

// AnswerWith applies a full answer from the app's prompt page.
func (s *Service) AnswerWith(token, action, duration, scope string) *dbus.Error {
	answer, err := prompt.ParseAnswer(action, duration, scope)
	if err != nil {
		return busError("InvalidAnswer", err)
	}
	return s.resolve(token, answer)
}

// PendingQuestion returns the connection of an open question as JSON.
func (s *Service) PendingQuestion(token string) (string, *dbus.Error) {
	question, pending := s.broker.Pending(token)
	if !pending {
		return "", busError("UnknownQuestion", errUnknownQuestion)
	}
	return marshalMessage(question.Connection)
}

// ListRules returns the daemon rules as a JSON array.
func (s *Service) ListRules() (string, *dbus.Error) {
	return marshalList(s.rules.List())
}

// SetRule adds or replaces a rule given as JSON.
func (s *Service) SetRule(ruleJSON string) *dbus.Error {
	var rule protocol.Rule
	if err := protojson.Unmarshal([]byte(ruleJSON), &rule); err != nil {
		return busError("InvalidRule", err)
	}
	if err := s.rules.Set(&rule); err != nil {
		return ruleChangeError(err)
	}
	return nil
}

// DeleteRule removes the named rule.
func (s *Service) DeleteRule(name string) *dbus.Error {
	if err := s.rules.Delete(name); err != nil {
		return ruleChangeError(err)
	}
	return nil
}

// RecentConnections returns the latest connection events as a JSON array.
func (s *Service) RecentConnections() (string, *dbus.Error) {
	return marshalList(s.events.Latest())
}

func (s *Service) resolve(token string, answer prompt.Answer) *dbus.Error {
	if !s.broker.Answer(token, answer) {
		return busError("UnknownQuestion", errUnknownQuestion)
	}
	return nil
}

func marshalMessage(message proto.Message) (string, *dbus.Error) {
	encoded, err := protojson.Marshal(message)
	if err != nil {
		return "", busError("Internal", err)
	}
	return string(encoded), nil
}

func marshalList[T proto.Message](messages []T) (string, *dbus.Error) {
	items := make([]json.RawMessage, 0, len(messages))
	for _, message := range messages {
		encoded, err := protojson.Marshal(message)
		if err != nil {
			return "", busError("Internal", err)
		}
		items = append(items, encoded)
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "", busError("Internal", err)
	}
	return string(encoded), nil
}

func busError(name string, err error) *dbus.Error {
	return dbus.NewError(errorNamePrefix+name, []any{err.Error()})
}

func ruleChangeError(err error) *dbus.Error {
	if errors.Is(err, daemonlink.ErrRejected) {
		return busError("RuleRejected", err)
	}
	return busError("DaemonUnavailable", err)
}
