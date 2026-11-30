// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"testing"
	"time"

	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/rules"
)

const testReplyTimeout = time.Second

func serviceWithDaemonReplying(code protocol.NotificationReplyCode) *Service {
	store := rules.NewStore(func() {}, testReplyTimeout)
	store.Connect(func(notification *protocol.Notification) error {
		store.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: code, Data: "invalid rule name"})
		return nil
	})
	return &Service{rules: store}
}

func TestRuleChangesTheDaemonRejectsAreReported(t *testing.T) {
	service := serviceWithDaemonReplying(protocol.NotificationReplyCode_ERROR)

	expectBusError(t, service.SetRule(`{"name":"../evil","action":"deny","duration":"always"}`), "RuleRejected")
	expectBusError(t, service.DeleteRule("../evil"), "RuleRejected")
}

func TestRuleChangesWithoutDaemonAreReported(t *testing.T) {
	service := &Service{rules: rules.NewStore(func() {}, testReplyTimeout)}

	expectBusError(t, service.SetRule(`{"name":"allow-curl","action":"allow","duration":"always"}`), "DaemonUnavailable")
}

func TestInvalidRuleJSONIsReported(t *testing.T) {
	service := serviceWithDaemonReplying(protocol.NotificationReplyCode_OK)

	expectBusError(t, service.SetRule("not json"), "InvalidRule")
}
