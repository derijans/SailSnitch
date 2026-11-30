// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"regexp"
	"strings"
	"testing"

	"sailsnitch/agent/internal/protocol"
)

var daemonRuleName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func operandsOf(rule *protocol.Rule) []string {
	if rule.Operator.Operand != operandList {
		return []string{rule.Operator.Operand + "=" + rule.Operator.Data}
	}
	var operands []string
	for _, operator := range rule.Operator.List {
		operands = append(operands, operator.Operand+"="+operator.Data)
	}
	return operands
}

func expectOperands(t *testing.T, rule *protocol.Rule, want ...string) {
	t.Helper()
	if got := operandsOf(rule); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("operators = %v, want %v", got, want)
	}
}

func TestQuickButtonsAllowOrDenyTheAppOnce(t *testing.T) {
	question := Question{Connection: browserTo("jolla.com")}

	rule := QuickAllow.Rule(question)

	if rule.Action != "allow" || rule.Duration != "once" {
		t.Fatalf("rule = %+v, want allow once", rule)
	}
	expectOperands(t, rule, "app.identity=app:sailfish-browser")
	if QuickDeny.Rule(question).Action != "deny" {
		t.Fatal("QuickDeny does not deny")
	}
}

func TestShortAnswerForDestinationMatchesAppAndHost(t *testing.T) {
	answer, err := ParseAnswer("allow", "always", "destination")
	if err != nil {
		t.Fatal(err)
	}

	rule := answer.Rule(Question{Connection: browserTo("jolla.com")})

	expectOperands(t, rule, "app.identity=app:sailfish-browser", "dest.host=jolla.com")
	if rule.Name != "allow-always-app-sailfish-browser-jolla.com" {
		t.Fatalf("name = %q, want the M3 rule name", rule.Name)
	}
}

func TestShortAnswerWithoutHostUsesTheIP(t *testing.T) {
	connection := &protocol.Connection{AppIdentity: "exe:/usr/bin/curl", DstIp: "198.51.100.7", DstPort: 443}
	answer, err := ParseAnswer("deny", "always", "destination")
	if err != nil {
		t.Fatal(err)
	}

	expectOperands(t, answer.Rule(Question{Connection: connection}), "app.identity=exe:/usr/bin/curl", "dest.ip=198.51.100.7")
}

func TestUnknownProcessNeverGetsAPermanentRule(t *testing.T) {
	connection := &protocol.Connection{AppIdentity: "unknown:", DstHost: "jolla.com"}

	rule := Answer{Action: Allow, Duration: Always, Target: TargetHost}.Rule(Question{Connection: connection})

	if rule.Duration != string(Once) {
		t.Fatalf("duration = %s, want once for an unknown process", rule.Duration)
	}
}

func TestRuleNamesAreAcceptedByTheDaemon(t *testing.T) {
	hostile := &protocol.Connection{
		AppIdentity: "exe:/home/defaultuser/../../etc/x y", DstHost: strings.Repeat("a.", 200) + "com",
		ProcessArgs: []string{"/bin/sh", "-c", "rm -rf ~"},
	}
	answers := []Answer{
		QuickAllow,
		{Action: Deny, Duration: UntilRestart, Target: TargetApp, AlsoMatch: []Field{fieldDestination}},
		{Action: Reject, Duration: "5m", Target: TargetCommand},
		{Action: Allow, Duration: Always, Target: TargetDomain, Domain: "a.com"},
	}
	for _, answer := range answers {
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
	if _, err := ParseAnswer("allow", "always", "everywhere"); err == nil {
		t.Fatal("ParseAnswer accepted an unknown scope")
	}
	if answer, err := ParseAnswer("deny", "until restart", "any"); err != nil || len(answer.AlsoMatch) != 0 {
		t.Fatalf("ParseAnswer() = %+v, %v; want deny until restart for any destination", answer, err)
	}
}

func TestParseAnswerAcceptsTimedDurationsWithinBounds(t *testing.T) {
	for _, duration := range []string{"30s", "5m", "15m", "30m", "1h", "12h", "24h"} {
		answer, err := ParseAnswer("allow", duration, "destination")
		if err != nil || answer.Duration != Duration(duration) {
			t.Errorf("ParseAnswer(%q) = %+v, %v; want a timed answer", duration, answer, err)
		}
	}
	for _, duration := range []string{"0s", "-1m", "48h", "100ms", "5 minutes"} {
		if _, err := ParseAnswer("allow", duration, "destination"); err == nil {
			t.Errorf("ParseAnswer accepted duration %q", duration)
		}
	}
}
