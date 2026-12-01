// SPDX-License-Identifier: GPL-3.0-or-later

// Package firewallbackup asks the daemon how the firewall differs from the
// vanilla backup, removes SailSnitch from the firewall and restores the backup.
package firewallbackup

import (
	"encoding/json"
	"errors"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
)

const (
	statusTimeout  = 15 * time.Second
	removeTimeout  = 20 * time.Second
	restoreTimeout = 45 * time.Second
)

// ErrInvalidReport means the daemon's reply is not a firewall report.
var ErrInvalidReport = errors.New("daemon sent an invalid firewall report")

// Client sends the firewall backup actions to the daemon. Each action
// returns the daemon's JSON report of the firewall after it.
type Client struct {
	daemon           *daemonlink.Link
	interceptionSeen func(on bool)
}

// New returns a client. interceptionSeen gets the interception state of
// every report.
func New(daemon *daemonlink.Link, interceptionSeen func(on bool)) *Client {
	return &Client{daemon: daemon, interceptionSeen: interceptionSeen}
}

// Status reports the backup and how the live firewall differs from it.
func (c *Client) Status() (string, error) {
	return c.ask(protocol.Action_FIREWALL_BACKUP_STATUS, statusTimeout)
}

// RemoveSailSnitch switches the firewall off and removes every SailSnitch
// rule and chain.
func (c *Client) RemoveSailSnitch() (string, error) {
	return c.ask(protocol.Action_REMOVE_FROM_FIREWALL, removeTimeout)
}

// Restore loads the backup and restarts ConnMan.
func (c *Client) Restore() (string, error) {
	return c.ask(protocol.Action_RESTORE_FIREWALL_BACKUP, restoreTimeout)
}

func (c *Client) ask(action protocol.Action, timeout time.Duration) (string, error) {
	report, err := c.daemon.Query(&protocol.Notification{Type: action}, timeout)
	if err != nil {
		return "", err
	}
	var head struct {
		Intercepting *bool `json:"intercepting"`
	}
	if err := json.Unmarshal([]byte(report), &head); err != nil || head.Intercepting == nil {
		return "", ErrInvalidReport
	}
	c.interceptionSeen(*head.Intercepting)
	return report, nil
}
