// SPDX-License-Identifier: GPL-3.0-or-later

package iptables

import "sailsnitch/daemon/core"

const maxLeftoverCopies = 8

// RemoveLeftoverInterception deletes every copy of the interception rules
// that a daemon with this queue configuration may have left behind.
func (ipt *Iptables) RemoveLeftoverInterception(qNum uint16, bypassQueue bool) {
	ipt.bypassQueue = bypassQueue
	ipt.SetQueueNum(qNum)
	ipt.deleteEveryCopy(ipt.connectionsRule())
	ipt.deleteEveryCopy(ipt.dnsResponsesRule())
}

func (ipt *Iptables) deleteEveryCopy(rule []string) {
	for range maxLeftoverCopies {
		err4, err6 := ipt.RunRule(DELETE, true, false, rule)
		if err4 != nil && (err6 != nil || !core.IPv6Enabled) {
			return
		}
	}
}
