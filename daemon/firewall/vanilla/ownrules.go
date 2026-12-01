// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"slices"
	"strconv"
	"strings"

	"sailsnitch/daemon/firewall/iptables"
)

const (
	jumpOption      = "-j"
	queueTarget     = "NFQUEUE"
	queueNumOption  = "--queue-num"
	defaultQueueNum = "0"
)

// OwnRules recognises the chains and rules that SailSnitch adds.
type OwnRules struct {
	QueueNum uint16
}

// IsOwnChain reports whether chain is a SailSnitch system rules chain.
func (o OwnRules) IsOwnChain(chain string) bool {
	return strings.HasPrefix(chain, iptables.SystemRulePrefix)
}

// IsOwnRule reports whether a rule of chain with these arguments sends
// packets to the SailSnitch queue or into a SailSnitch chain.
func (o OwnRules) IsOwnRule(chain string, args []string) bool {
	target := optionValue(args, jumpOption)
	switch {
	case o.IsOwnChain(chain), o.IsOwnChain(target):
		return true
	case target == queueTarget:
		return o.queueNumOf(args) == strconv.Itoa(int(o.QueueNum))
	}
	return false
}

func (o OwnRules) queueNumOf(args []string) string {
	if queueNum := optionValue(args, queueNumOption); queueNum != "" {
		return queueNum
	}
	return defaultQueueNum
}

func optionValue(args []string, option string) string {
	position := slices.Index(args, option)
	if position < 0 || position+1 >= len(args) {
		return ""
	}
	return args[position+1]
}
