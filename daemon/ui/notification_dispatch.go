// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"

	"sailsnitch/daemon/ui/protocol"
)

type notificationHandler func(c *Client, stream protocol.UI_NotificationsClient, ntf *protocol.Notification)

// The UI runs as the unprivileged session user. Actions that make the root
// daemon write files, run tasks, or load firewall rules are not accepted.
var permittedNotifications = map[protocol.Action]notificationHandler{
	protocol.Action_ENABLE_INTERCEPTION:  (*Client).handleActionEnableInterception,
	protocol.Action_DISABLE_INTERCEPTION: (*Client).handleActionDisableInterception,
	protocol.Action_ENABLE_RULE:          (*Client).handleActionEnableRule,
	protocol.Action_DISABLE_RULE:         (*Client).handleActionDisableRule,
	protocol.Action_DELETE_RULE:          (*Client).handleActionDeleteRule,
	protocol.Action_CHANGE_RULE:          (*Client).handleActionChangeRule,
}

func (c *Client) handleNotification(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	handle, permitted := permittedNotifications[ntf.Type]
	if !permitted {
		c.sendNotificationReply(stream, ntf.Type, ntf.Id, "", fmt.Errorf("action %s is not permitted for the UI", ntf.Type))
		return
	}
	handle(c, stream, ntf)
}
