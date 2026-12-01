// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"

	"sailsnitch/daemon/core"
	"sailsnitch/daemon/firewall"
	"sailsnitch/daemon/firewall/vanilla"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/ui/protocol"
)

var errInterceptionOn = errors.New("the firewall is on: remove SailSnitch from the firewall first")

func systemFirewallBackup() vanilla.Service {
	return vanilla.Service{
		Dir:      vanilla.SystemBackupDir(),
		Families: vanilla.SystemFamilies(core.IPv6Enabled),
		Commands: vanilla.SystemCommands{},
	}
}

func (c *Client) handleActionFirewallBackupStatus(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	c.replyWithFirewallReport(stream, ntf, nil)
}

func (c *Client) handleActionRemoveFromFirewall(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	log.Important("[notification] removing SailSnitch from the firewall")
	c.replyWithFirewallReport(stream, ntf, c.removeFromFirewall())
}

func (c *Client) handleActionRestoreFirewallBackup(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	log.Important("[notification] restoring the vanilla firewall backup")
	c.replyWithFirewallReport(stream, ntf, c.restoreFirewallBackup())
}

func (c *Client) replyWithFirewallReport(stream protocol.UI_NotificationsClient, ntf *protocol.Notification, actionErr error) {
	report, err := c.firewallReport()
	if err = errors.Join(actionErr, err); err != nil {
		log.Warning("[notification] %s: %s", ntf.Type, err)
	}
	c.sendNotificationReply(stream, ntf.Type, ntf.Id, report, err)
}

func (c *Client) firewallReport() (string, error) {
	status, err := c.firewallBackup.Status(c.clientCtx, c.ownRules())
	if err != nil {
		return "", err
	}
	report, err := vanilla.ReportJSON(status, firewall.IsIntercepting())
	return string(report), err
}

func (c *Client) removeFromFirewall() error {
	if err := c.keepInterception(false); err != nil {
		return err
	}
	c.RLock()
	fwType, qNum, bypassQueue := c.config.Firewall, c.config.FwOptions.QueueNum, c.config.FwOptions.QueueBypass
	c.RUnlock()
	return firewall.RemoveOwnRules(fwType, qNum, bypassQueue)
}

func (c *Client) restoreFirewallBackup() error {
	if firewall.IsIntercepting() {
		return errInterceptionOn
	}
	return c.firewallBackup.Restore(c.clientCtx, c.ownRules())
}

func (c *Client) ownRules() vanilla.OwnRules {
	c.RLock()
	defer c.RUnlock()
	return vanilla.OwnRules{QueueNum: c.config.FwOptions.QueueNum}
}
