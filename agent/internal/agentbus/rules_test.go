// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"testing"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/rules"
)

const testReplyTimeout = time.Second

func linkWithDaemonReplying(code protocol.NotificationReplyCode, received *[]*protocol.Notification) *daemonlink.Link {
	link := daemonlink.New(testReplyTimeout, func() {})
	link.Connect(func(notification *protocol.Notification) error {
		*received = append(*received, notification)
		link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: code, Data: "refused"})
		return nil
	})
	return link
}

func serviceWithDaemonReplying(code protocol.NotificationReplyCode) *Service {
	var received []*protocol.Notification
	return &Service{rules: rules.NewStore(linkWithDaemonReplying(code, &received), func() {})}
}

func TestRuleChangesTheDaemonRejectsAreReported(t *testing.T) {
	service := serviceWithDaemonReplying(protocol.NotificationReplyCode_ERROR)

	expectBusError(t, service.SetRule(`{"name":"../evil","action":"deny","duration":"always"}`), "RuleRejected")
	expectBusError(t, service.DeleteRule("../evil"), "RuleRejected")
}

func TestRuleChangesWithoutDaemonAreReported(t *testing.T) {
	service := &Service{rules: rules.NewStore(daemonlink.New(testReplyTimeout, func() {}), func() {})}

	expectBusError(t, service.SetRule(`{"name":"allow-curl","action":"allow","duration":"always"}`), "DaemonUnavailable")
}

func TestInvalidRuleJSONIsReported(t *testing.T) {
	service := serviceWithDaemonReplying(protocol.NotificationReplyCode_OK)

	expectBusError(t, service.SetRule("not json"), "InvalidRule")
}
