// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"errors"
	"fmt"
	"strings"

	"sailsnitch/agent/internal/protocol"
)

const minDomainLabels = 2

var errProcessRuleOutlivesProcess = errors.New("a rule for a process id must last once or for a set time")

var knownActions = map[Action]bool{Allow: true, Deny: true, Reject: true}

var targetAvailable = map[Target]func(Question) bool{
	TargetApp:     func(q Question) bool { return q.App() != "" },
	TargetCommand: func(q Question) bool { return len(q.Connection.GetProcessArgs()) > 0 },
	TargetHost:    func(q Question) bool { return q.Connection.GetDstHost() != "" },
	TargetDomain:  func(q Question) bool { return q.Connection.GetDstHost() != "" },
	TargetIP:      func(q Question) bool { return q.Connection.GetDstIp() != "" },
	TargetPort:    func(q Question) bool { return q.Connection.GetDstPort() != 0 },
	TargetUser:    func(Question) bool { return true },
	TargetProcess: func(q Question) bool { return q.Connection.GetProcessId() != 0 },
}

var fieldAvailable = map[Field]func(*protocol.Connection) bool{
	FieldHost:     func(c *protocol.Connection) bool { return c.GetDstHost() != "" },
	FieldIP:       func(c *protocol.Connection) bool { return c.GetDstIp() != "" },
	FieldPort:     func(c *protocol.Connection) bool { return c.GetDstPort() != 0 },
	FieldUser:     func(*protocol.Connection) bool { return true },
	FieldProcess:  func(c *protocol.Connection) bool { return c.GetProcessId() != 0 },
	FieldChecksum: func(c *protocol.Connection) bool { return c.GetProcessChecksums()[string(FieldChecksum)] != "" },
}

func (a Answer) validateFor(question Question) error {
	if !knownActions[a.Action] {
		return fmt.Errorf("unknown action %q", a.Action)
	}
	if !a.Duration.isKnown() {
		return fmt.Errorf("unknown duration %q", a.Duration)
	}
	if err := a.validateTarget(question); err != nil {
		return err
	}
	if err := a.validateAlsoMatch(question.Connection); err != nil {
		return err
	}
	if a.narrowsToProcess() && a.Duration.outlivesProcess() {
		return errProcessRuleOutlivesProcess
	}
	return nil
}

func (a Answer) validateTarget(question Question) error {
	available, known := targetAvailable[a.Target]
	if !known {
		return fmt.Errorf("unknown target %q", a.Target)
	}
	if !available(question) {
		return fmt.Errorf("target %q is not known for this connection", a.Target)
	}
	if a.Target != TargetDomain {
		if a.Domain != "" {
			return errors.New("a domain is only allowed with the domain target")
		}
		return nil
	}
	return validateDomain(a.Domain, question.Connection.GetDstHost())
}

func (a Answer) validateAlsoMatch(connection *protocol.Connection) error {
	seen := map[Field]bool{Field(a.Target): true}
	for _, field := range a.AlsoMatch {
		available, known := fieldAvailable[field]
		switch {
		case !known:
			return fmt.Errorf("unknown field %q", field)
		case seen[field]:
			return fmt.Errorf("field %q is matched twice", field)
		case !available(connection):
			return fmt.Errorf("field %q is not known for this connection", field)
		}
		seen[field] = true
	}
	return nil
}

func validateDomain(domain, host string) error {
	labels := strings.Split(domain, ".")
	if len(labels) < minDomainLabels {
		return fmt.Errorf("domain %q needs at least %d labels", domain, minDomainLabels)
	}
	for _, label := range labels {
		if label == "" {
			return fmt.Errorf("domain %q has an empty label", domain)
		}
	}
	host = strings.ToLower(host)
	if host != domain && !strings.HasSuffix(host, "."+domain) {
		return fmt.Errorf("domain %q does not contain host %q", domain, host)
	}
	return nil
}
