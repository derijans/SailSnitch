// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/ruleduration"
)

// Action is the verdict for matching connections.
type Action string

// Duration is how long a rule lives.
type Duration string

// Actions and durations known to the daemon rule engine.
const (
	Allow  Action = "allow"
	Deny   Action = "deny"
	Reject Action = "reject"

	Once         Duration = "once"
	UntilRestart Duration = "until restart"
	Always       Duration = "always"
)

// Scopes of the short answer from AnswerWith.
const (
	scopeThisDestination = "destination"
	scopeAnyDestination  = "any"
)

const (
	maxRuleNameLength  = 128
	ruleNameHashLength = 12
)

// Answer is the user's decision on a question: the verdict, how long it
// lasts, and which connections the resulting rule covers.
type Answer struct {
	Action    Action
	Duration  Duration
	Target    Target
	Domain    string
	AlsoMatch []Field
}

// Quick answers offered as notification buttons.
var (
	QuickAllow = Answer{Action: Allow, Duration: Once, Target: TargetApp}
	QuickDeny  = Answer{Action: Deny, Duration: Once, Target: TargetApp}
)

// ParseAnswer validates a short answer received over D-Bus: the asking app
// for this destination or for any destination.
func ParseAnswer(action, duration, scope string) (Answer, error) {
	answer := Answer{Action: Action(action), Duration: Duration(duration), Target: TargetApp}
	switch {
	case answer.Action != Allow && answer.Action != Deny:
		return Answer{}, fmt.Errorf("unknown action %q", action)
	case !answer.Duration.isKnown():
		return Answer{}, fmt.Errorf("unknown duration %q", duration)
	case scope == scopeThisDestination:
		answer.AlsoMatch = []Field{fieldDestination}
	case scope != scopeAnyDestination:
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
	matches := a.matches(question)
	return &protocol.Rule{
		Created:  time.Now().Unix(),
		Name:     ruleName(a.Action, duration, matches),
		Enabled:  true,
		Action:   string(a.Action),
		Duration: string(duration),
		Operator: combined(matches),
	}
}

func (a Answer) matches(question Question) []match {
	var matches []match
	if a.Target == TargetCommand && question.Connection.GetAppVerified() {
		matches = append(matches, targetMatch(TargetApp, "", question))
	}
	matches = append(matches, targetMatch(a.Target, a.Domain, question))
	for _, field := range a.AlsoMatch {
		matches = append(matches, fieldMatch(field, question))
	}
	return matches
}

func (a Answer) narrowsToProcess() bool {
	if a.Target == TargetProcess {
		return true
	}
	for _, field := range a.AlsoMatch {
		if field == FieldProcess {
			return true
		}
	}
	return false
}

func (d Duration) isKnown() bool {
	return d == Once || d == UntilRestart || d == Always || ruleduration.IsChoice(string(d))
}

func (d Duration) outlivesProcess() bool {
	return d == UntilRestart || d == Always
}

func ruleName(action Action, duration Duration, matches []match) string {
	parts := []string{string(action), string(duration)}
	for _, match := range matches {
		parts = append(parts, match.namePart)
	}
	name := sanitizeRuleName(strings.Join(parts, "-"))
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
