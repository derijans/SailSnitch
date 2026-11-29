// SPDX-License-Identifier: GPL-3.0-or-later

package iptables

import "testing"

const ourRuleFirst = `-P OUTPUT ACCEPT
-A OUTPUT ! -o lo -m conntrack --ctstate NEW,RELATED -m owner ! --uid-owner 500000-699999 -j NFQUEUE --queue-num 0 --queue-bypass
-A OUTPUT -j connman-OUTPUT
`

const connmanRuleFirst = `-P OUTPUT ACCEPT
-A OUTPUT -j connman-OUTPUT
-A OUTPUT ! -o lo -m conntrack --ctstate NEW,RELATED -m owner ! --uid-owner 500000-699999 -j NFQUEUE --queue-num 0 --queue-bypass
`

const otherQueueFirst = `-P OUTPUT ACCEPT
-A OUTPUT ! -o lo -m conntrack --ctstate NEW,RELATED -j NFQUEUE --queue-num 10 --queue-bypass
`

const emptyChain = "-P OUTPUT ACCEPT\n"

const dnsRuleOnPhone = `-P INPUT ACCEPT
-A INPUT -p udp -m udp --sport 53 -j NFQUEUE --queue-num 0 --queue-bypass
`

func TestDNSRuleCheckOnPhoneListing(t *testing.T) {
	if !sendsToQueue(firstRuleOf(dnsRuleOnPhone, dnsResponsesChain), 0) {
		t.Fatal("DNS response rule listed by the phone's iptables was not recognised")
	}
}

func TestInterceptionRuleCheck(t *testing.T) {
	tests := []struct {
		name     string
		listing  string
		queueNum uint16
		want     bool
	}{
		{"our rule is first", ourRuleFirst, 0, true},
		{"ConnMan jump inserted before our rule", connmanRuleFirst, 0, false},
		{"another queue number is a prefix of ours", otherQueueFirst, 1, false},
		{"rule missing", emptyChain, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sendsToQueue(firstRuleOf(test.listing, connectionsChain), test.queueNum); got != test.want {
				t.Fatalf("rule check = %v, want %v", got, test.want)
			}
		})
	}
}

func TestFirstRuleOfIgnoresOtherChains(t *testing.T) {
	listing := "-P INPUT ACCEPT\n-A INPUTX -j NFQUEUE --queue-num 0\n-A INPUT -p udp -j ACCEPT\n"

	if got := firstRuleOf(listing, dnsResponsesChain); got != "-A INPUT -p udp -j ACCEPT" {
		t.Fatalf("firstRuleOf() = %q, want the first INPUT rule", got)
	}
}
