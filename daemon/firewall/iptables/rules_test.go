// SPDX-License-Identifier: GPL-3.0-or-later

package iptables

import (
	"slices"
	"testing"
)

func newIptablesForQueue(queueNum uint16, bypassQueue bool) *Iptables {
	ipt := &Iptables{bypassQueue: bypassQueue}
	ipt.SetQueueNum(queueNum)
	return ipt
}

func TestConnectionsRuleSkipsLoopbackAndAndroidApps(t *testing.T) {
	ipt := newIptablesForQueue(3, true)

	want := []string{
		"OUTPUT", "-t", "mangle",
		"!", "-o", "lo",
		"-m", "conntrack", "--ctstate", "NEW,RELATED",
		"-m", "owner", "!", "--uid-owner", "500000-699999",
		"-j", "NFQUEUE", "--queue-num", "3", "--queue-bypass",
	}
	if got := ipt.connectionsRule(); !slices.Equal(got, want) {
		t.Fatalf("connectionsRule() = %q, want %q", got, want)
	}
}

func TestDNSResponsesRuleUsesMangleInputBeforeConnMan(t *testing.T) {
	ipt := newIptablesForQueue(0, true)

	want := []string{
		"INPUT", "-t", "mangle",
		"--protocol", "udp", "--sport", "53",
		"-j", "NFQUEUE", "--queue-num", "0", "--queue-bypass",
	}
	if got := ipt.dnsResponsesRule(); !slices.Equal(got, want) {
		t.Fatalf("dnsResponsesRule() = %q, want %q", got, want)
	}
}

func TestQueueTargetWithoutBypassLeavesOptionEmpty(t *testing.T) {
	ipt := newIptablesForQueue(0, false)

	target := ipt.queueTarget()
	if last := target[len(target)-1]; last != "" {
		t.Fatalf("last target argument = %q, want empty so RunRule drops it", last)
	}
}
