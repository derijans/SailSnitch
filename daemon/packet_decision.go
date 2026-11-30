// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"

	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/dns"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/netfilter"
	"sailsnitch/daemon/netlink"
	"sailsnitch/daemon/rule"
)

func onPacket(packet netfilter.Packet) {
	if dns.TrackAnswers(packet.Packet) {
		packet.SetVerdictAndMark(netfilter.Accept, packet.Mark)
		stats.OnDNSResponse()
		return
	}

	con := conman.Parse(packet, uiClient.InterceptUnknown())
	if con == nil {
		applyDefaultAction(&packet, nil)
		return
	}
	if con.Process.ID == os.Getpid() {
		packet.SetVerdict(netfilter.Accept)
		return
	}

	if matched := rules.FindFirstMatch(con); matched != nil {
		decide(packet, con, matched)
		return
	}
	askUser(packet, con)
}

func decide(packet netfilter.Packet, con *conman.Connection, decision *rule.Rule) {
	applyVerdict(&packet, con, decision)
	if decision != nil && decision.Nolog {
		return
	}
	logConnection(con, decision)
	stats.OnConnectionEvent(con, decision, decision == nil)
}

func applyVerdict(packet *netfilter.Packet, con *conman.Connection, decision *rule.Rule) {
	switch {
	case decision == nil || !decision.Enabled:
		applyDefaultAction(packet, con)
	case decision.Action == rule.Allow:
		packet.SetVerdictAndMark(netfilter.Accept, packet.Mark)
	case decision.Action == rule.Reject:
		netlink.KillSocket(con.Protocol, con.SrcIP, con.SrcPort, con.DstIP, con.DstPort)
		packet.SetVerdict(netfilter.Drop)
	default:
		packet.SetVerdict(netfilter.Drop)
	}
}

func applyDefaultAction(packet *netfilter.Packet, con *conman.Connection) {
	log.Trace("Applying DefaultAction (%s) on %s", uiClient.DefaultAction(), con)
	if uiClient.DefaultAction() == rule.Allow {
		packet.SetVerdictAndMark(netfilter.Accept, packet.Mark)
		return
	}
	if uiClient.DefaultAction() == rule.Reject && con != nil {
		netlink.KillSocket(con.Protocol, con.SrcIP, con.SrcPort, con.DstIP, con.DstPort)
	}
	packet.SetVerdict(netfilter.Drop)
}
