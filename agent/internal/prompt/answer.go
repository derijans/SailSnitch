// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"sailsnitch/agent/internal/protocol"
)

// Action is the verdict for matching connections.
type Action string

// Duration is how long a rule lives.
type Duration string

// Scope is which destinations a rule covers.
type Scope string

// Actions, durations and scopes known to the daemon rule engine.
const (
	Allow Action = "allow"
	Deny  Action = "deny"

	Once         Duration = "once"
	UntilRestart Duration = "until restart"
	Always       Duration = "always"

	ThisDestination Scope = "destination"
	AnyDestination  Scope = "any"
)

const (
	operandAppIdentity = "app.identity"
	operandDestHost    = "dest.host"
	operandDestIP      = "dest.ip"
	operandList        = "list"
	typeSimple         = "simple"
	typeList           = "list"
	maxRuleNameLength  = 128
	ruleNameHashLength = 12
)

// Answer is the user's decision on a question.
type Answer struct {
	Action   Action
	Duration Duration
	Scope    Scope
}

// Quick answers offered as notification buttons.
var (
	QuickAllow = Answer{Action: Allow, Duration: Always, Scope: ThisDestination}
	QuickDeny  = Answer{Action: Deny, Duration: Always, Scope: ThisDestination}
)

// ParseAnswer validates an answer received over D-Bus.
func ParseAnswer(action, duration, scope string) (Answer, error) {
	answer := Answer{Action: Action(action), Duration: Duration(duration), Scope: Scope(scope)}
	switch {
	case answer.Action != Allow && answer.Action != Deny:
		return Answer{}, fmt.Errorf("unknown action %q", action)
	case answer.Duration != Once && answer.Duration != UntilRestart && answer.Duration != Always:
		return Answer{}, fmt.Errorf("unknown duration %q", duration)
	case answer.Scope != ThisDestination && answer.Scope != AnyDestination:
		return Answer{}, fmt.Errorf("unknown scope %q", scope)
	}
	return answer, nil
}

// Rule builds the daemon rule for this answer. Processes without a known
// identity only get one-time rules, so no rule ever matches all of them.
func (a Answer) Rule(question Question) *protocol.Rule {
	duration := a.Duration
	if !question.HasKnownApp() {
		duration = Once
	}
	return &protocol.Rule{
		Created:  time.Now().Unix(),
		Name:     ruleName(a.Action, duration, question, a.Scope),
		Enabled:  true,
		Action:   string(a.Action),
		Duration: string(duration),
		Operator: a.operator(question),
	}
}

func (a Answer) operator(question Question) *protocol.Operator {
	appMatch := &protocol.Operator{Type: typeSimple, Operand: operandAppIdentity, Data: question.App(), Sensitive: true}
	if a.Scope == AnyDestination {
		return appMatch
	}
	return &protocol.Operator{
		Type:    typeList,
		Operand: operandList,
		List:    []*protocol.Operator{appMatch, destinationMatch(question)},
	}
}

func destinationMatch(question Question) *protocol.Operator {
	if host := question.Connection.GetDstHost(); host != "" {
		return &protocol.Operator{Type: typeSimple, Operand: operandDestHost, Data: host}
	}
	return &protocol.Operator{Type: typeSimple, Operand: operandDestIP, Data: question.Connection.GetDstIp()}
}

func ruleName(action Action, duration Duration, question Question, scope Scope) string {
	destination := "any"
	if scope == ThisDestination {
		destination = question.Destination()
	}
	name := sanitizeRuleName(strings.Join([]string{string(action), string(duration), question.App(), destination}, "-"))
	if len(name) <= maxRuleNameLength {
		return name
	}
	digest := sha256.Sum256([]byte(name))
	suffix := hex.EncodeToString(digest[:])[:ruleNameHashLength]
	return name[:maxRuleNameLength-len(suffix)-1] + "-" + suffix
}

func sanitizeRuleName(raw string) string {
	sanitized := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		default:
			return '-'
		}
	}, raw)
	return strings.TrimLeft(sanitized, "._-")
}
