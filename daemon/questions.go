// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"sailsnitch/daemon/asking"
	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/dns"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/netfilter"
	"sailsnitch/daemon/rule"
)

var questions *asking.Asker[waitingPacket]

type waitingPacket struct {
	packet netfilter.Packet
	con    *conman.Connection
}

type answerBook struct {
	*rule.Loader
}

func setupQuestions() {
	questions = asking.NewAsker(asking.DefaultLimits, uiClient, answerBook{rules}, settleWaitingPacket)
}

func askUser(packet netfilter.Packet, con *conman.Connection) {
	if !uiClient.Connected() {
		decide(packet, con, nil)
		return
	}
	if con.DstHost == "" {
		con.DstHost = dns.HostOr(con.DstIP, con.DstHost)
	}
	switch questions.Submit(con, waitingPacket{packet: packet, con: con}) {
	case asking.HoldFull:
		log.Debug("question about %s holds the most connections, dropping a repeat", con)
		packet.SetVerdict(netfilter.Drop)
	case asking.Busy:
		log.Debug("too many open questions, applying the default action to %s", con)
		decide(packet, con, nil)
	}
}

func settleWaitingPacket(waiting waitingPacket, decision *rule.Rule) {
	decide(waiting.packet, waiting.con, decision)
}

func (book answerBook) Keep(answer *rule.Rule) {
	if err := book.Add(answer, answer.Duration == rule.Always); err != nil {
		log.Error("Error while keeping rule %s: %s", answer.Name, err)
		return
	}
	log.Important("New rule %s: %s if %s", answer.Name, answer.Action, answer.Operator.String())
}
