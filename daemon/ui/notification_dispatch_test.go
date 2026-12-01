// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"sailsnitch/daemon/ui/protocol"
)

func TestOnlyAllowlistedActionsArePermittedForTheUI(t *testing.T) {
	allowlist := map[protocol.Action]bool{
		protocol.Action_CHANGE_CONFIG:           true,
		protocol.Action_ENABLE_INTERCEPTION:     true,
		protocol.Action_DISABLE_INTERCEPTION:    true,
		protocol.Action_ENABLE_RULE:             true,
		protocol.Action_DISABLE_RULE:            true,
		protocol.Action_DELETE_RULE:             true,
		protocol.Action_CHANGE_RULE:             true,
		protocol.Action_FIREWALL_BACKUP_STATUS:  true,
		protocol.Action_REMOVE_FROM_FIREWALL:    true,
		protocol.Action_RESTORE_FIREWALL_BACKUP: true,
	}
	for number, name := range protocol.Action_name {
		action := protocol.Action(number)
		if _, permitted := permittedNotification(action); permitted != allowlist[action] {
			t.Errorf("%s permitted = %v, want %v", name, permitted, allowlist[action])
		}
	}
}
