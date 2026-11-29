// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"regexp"
	"strings"
	"testing"

	"sailsnitch/agent/internal/protocol"
)

var daemonRuleName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func TestQuickAllowMatchesAppAndHost(t *testing.T) {
	question := Question{Connection: browserTo("jolla.com")}

	rule := QuickAllow.Rule(question)

	if rule.Action != "allow" || rule.Duration != "always" || rule.Operator.Operand != operandList {
		t.Fatalf("rule = %+v, want an always-allow list rule", rule)
	}
	list := rule.Operator.List
	if len(list) != 2 || list[0].Operand != operandAppIdentity || list[0].Data != "app:sailfish-browser" ||
		list[1].Operand != operandDestHost || list[1].Data != "jolla.com" {
		t.Fatalf("operators = %v, want app.identity and dest.host", list)
	}
}

func TestDestinationWithoutHostUsesTheIP(t *testing.T) {
	connection := &protocol.Connection{AppIdentity: "exe:/usr/bin/curl", DstIp: "198.51.100.7", DstPort: 443}

	rule := QuickDeny.Rule(Question{Connection: connection})

	if match := rule.Operator.List[1]; match.Operand != operandDestIP || match.Data != "198.51.100.7" {
		t.Fatalf("destination operator = %+v, want dest.ip", match)
	}
}

func TestUnknownProcessNeverGetsAPermanentRule(t *testing.T) {
	connection := &protocol.Connection{AppIdentity: "unknown:", DstHost: "jolla.com"}

	rule := Answer{Action: Allow, Duration: Always, Scope: AnyDestination}.Rule(Question{Connection: connection})

	if rule.Duration != string(Once) {
		t.Fatalf("duration = %s, want once for an unknown process", rule.Duration)
	}
}

func TestRuleNamesAreAcceptedByTheDaemon(t *testing.T) {
	hostile := &protocol.Connection{AppIdentity: "exe:/home/defaultuser/../../etc/x y", DstHost: strings.Repeat("a.", 200) + "com"}

	for _, answer := range []Answer{QuickAllow, {Action: Deny, Duration: UntilRestart, Scope: AnyDestination}} {
		name := answer.Rule(Question{Connection: hostile}).Name
		if !daemonRuleName.MatchString(name) {
			t.Errorf("rule name %q is rejected by the daemon", name)
		}
	}
}

func TestParseAnswerRejectsUnknownValues(t *testing.T) {
	if _, err := ParseAnswer("allow", "forever", "destination"); err == nil {
		t.Fatal("ParseAnswer accepted an unknown duration")
	}
	if answer, err := ParseAnswer("deny", "until restart", "any"); err != nil || answer.Scope != AnyDestination {
		t.Fatalf("ParseAnswer() = %+v, %v; want deny until restart for any destination", answer, err)
	}
}
