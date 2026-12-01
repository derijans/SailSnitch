// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/procmon/monitor"
	"sailsnitch/daemon/rule"
	"sailsnitch/daemon/ui/config"
	"sailsnitch/daemon/ui/protocol"
)

const interceptionDisabledKey = "InterceptionDisabled"

func (c *Client) handleActionChangeConfig(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	change, err := parseSettingsChange(ntf.Data)
	if err == nil {
		err = c.applySettingsChange(change)
	}
	if err != nil {
		log.Warning("[notification] settings change refused: %s", err)
	}
	c.sendNotificationReply(stream, ntf.Type, ntf.Id, "", err)
}

func (c *Client) handleActionEnableInterception(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	log.Info("[notification] starting interception")
	monitor.ReconfigureMonitorMethod(c.ProcMonitorMethod())
	c.sendNotificationReply(stream, ntf.Type, ntf.Id, "", c.keepInterception(true))
}

func (c *Client) handleActionDisableInterception(stream protocol.UI_NotificationsClient, ntf *protocol.Notification) {
	log.Info("[notification] stopping interception")
	err := c.keepInterception(false)
	if err == nil {
		monitor.End()
	}
	c.sendNotificationReply(stream, ntf.Type, ntf.Id, "", err)
}

func (c *Client) applySettingsChange(change settingsChange) error {
	if change.ConnectedDefaultAction != nil {
		c.setConnectedDefaultAction(rule.Action(*change.ConnectedDefaultAction))
	}
	saved := change.savedFields()
	if len(saved) == 0 {
		return nil
	}
	return c.saveAndApplyConfigFields(saved)
}

func (c *Client) keepInterception(on bool) error {
	return c.saveAndApplyConfigFields(map[string]any{interceptionDisabledKey: !on})
}

func (c *Client) setConnectedDefaultAction(action rule.Action) {
	c.Lock()
	defer c.Unlock()
	clientConnectedRule.Action = action
}

func (c *Client) saveAndApplyConfigFields(fields map[string]any) error {
	saved, err := config.SaveFields(configFile, fields)
	if err != nil {
		return err
	}
	return c.loadConfiguration(true, saved)
}
