// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"errors"

	"github.com/godbus/dbus/v5"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/firewallbackup"
)

// FirewallBackupStatus returns the daemon's JSON report: the vanilla backup
// and how the live firewall differs from it, as chain names and counts.
func (s *Service) FirewallBackupStatus() (string, *dbus.Error) {
	return firewallReport(s.firewallBackup.Status())
}

// RemoveFromFirewall switches the firewall off, removes every SailSnitch
// rule and chain, and returns the report.
func (s *Service) RemoveFromFirewall() (string, *dbus.Error) {
	return firewallReport(s.firewallBackup.RemoveSailSnitch())
}

// RestoreFirewallBackup loads the vanilla backup, restarts ConnMan and
// returns the report.
func (s *Service) RestoreFirewallBackup() (string, *dbus.Error) {
	return firewallReport(s.firewallBackup.Restore())
}

func firewallReport(report string, err error) (string, *dbus.Error) {
	switch {
	case err == nil:
		return report, nil
	case errors.Is(err, daemonlink.ErrRejected):
		return "", busError("FirewallChangeRejected", err)
	case errors.Is(err, firewallbackup.ErrInvalidReport):
		return "", busError("Internal", err)
	default:
		return "", busError("DaemonUnavailable", err)
	}
}
