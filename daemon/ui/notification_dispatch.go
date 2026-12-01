// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"

	"sailsnitch/daemon/ui/protocol"
)

type notificationHandler func(c *Client, stream protocol.UI_NotificationsClient, ntf *protocol.Notification)

// The UI runs as the unprivileged session user. Actions that make the root
// daemon write files, run tasks, or load firewall rules are not accepted.
func permittedNotification(action protocol.Action) (notificationHandler, bool) {
	switch action {
	case protocol.Action_CHANGE_CONFIG:
		return (*Client).handleActionChangeConfig, true
	case protocol.Action_ENABLE_INTERCEPTION:
		return (*Client).handleActionEnableInterception, true
	case protocol.Action_DISABLE_INTERCEPTION:
		return (*Client).handleActionDisableInterception, true
	case protocol.Action_ENABLE_RULE:
		return (*Client).handleActionEnableRule, true
	case protocol.Action_DISABLE_RULE:
		return (*Client).handleActionDisableRule, true
	case protocol.Action_DELETE_RULE:
		return (*Client).handleActionDeleteRule, true
	case protocol.Action_CHANGE_RULE:
		return (*Client).handleActionChangeRule, true
	case protocol.Action_FIREWALL_BACKUP_STATUS:
		return (*Client).handleActionFirewallBackupStatus, true
	case protocol.Action_REMOVE_FROM_FIREWALL:
		return (*Client).handleActionRemoveFromFirewall, true
	case protocol.Action_RESTORE_FIREWALL_BACKUP:
		return (*Client).handleActionRestoreFirewallBackup, true
	}
	return nil, false
}

func (c *Client) handleNotification(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	handle, permitted := permittedNotification(ntf.Type)
	if !permitted {
		c.sendNotificationReply(stream, ntf.Type, ntf.Id, "", fmt.Errorf("action %s is not permitted for the UI", ntf.Type))
		return
	}
	handle(c, stream, ntf)
}
