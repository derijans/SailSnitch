// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"strings"
	"testing"
)

func TestIsOwnRuleMatchesOnlyTheConfiguredQueue(t *testing.T) {
	own := OwnRules{QueueNum: 3}
	cases := []struct {
		rule string
		want bool
	}{
		{"-j NFQUEUE --queue-num 3 --queue-bypass", true},
		{"-j NFQUEUE --queue-num 4", false},
		{"-j NFQUEUE", false},
		{"-j opensnitch-filter-OUTPUT", true},
		{"-m comment --comment --queue-num -j ACCEPT", false},
		{"-j", false},
	}
	for _, c := range cases {
		if got := own.IsOwnRule("OUTPUT", strings.Fields(c.rule)); got != c.want {
			t.Errorf("IsOwnRule(%q) = %v, want %v", c.rule, got, c.want)
		}
	}
}

func TestIsOwnRuleTakesQueueZeroWhenTheNumberIsLeftOut(t *testing.T) {
	if !queueZero.IsOwnRule("OUTPUT", strings.Fields("-j NFQUEUE --queue-bypass")) {
		t.Error("a queue rule without --queue-num is not seen as queue 0")
	}
}

func TestEveryRuleOfAnOwnChainIsOwn(t *testing.T) {
	if !queueZero.IsOwnRule("opensnitch-filter-OUTPUT", strings.Fields("-j ACCEPT")) {
		t.Error("a rule inside a SailSnitch chain is not seen as SailSnitch's")
	}
}
