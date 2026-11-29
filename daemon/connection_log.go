// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/rule"
)

const defaultActionRuleName = "default-action"

func logConnection(con *conman.Connection, matched *rule.Rule) {
	action, ruleName := uiClient.DefaultAction(), defaultActionRuleName
	if matched != nil && matched.Enabled {
		action, ruleName = matched.Action, matched.Name
	}
	log.Info("connection %s pid=%d uid=%d app=%s verified=%t -> %s:%d action=%s rule=%s",
		con.Protocol, con.Process.ID, con.Entry.UserId, con.Identity.Key(), con.Identity.Verified(),
		con.To(), con.DstPort, action, ruleName)
}
