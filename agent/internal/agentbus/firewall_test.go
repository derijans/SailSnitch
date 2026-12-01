// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"testing"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/firewallbackup"
	"sailsnitch/agent/internal/protocol"
)

func firewallService(link *daemonlink.Link) (*Service, *daemonsettings.Mirror) {
	mirror := daemonsettings.NewMirror(link, func() {})
	mirror.Update(&protocol.ClientConfig{Config: `{}`, IsFirewallRunning: true})
	return &Service{daemonSettings: mirror, firewallBackup: firewallbackup.New(link, mirror.ObserveInterception)}, mirror
}

func TestRemovingSailSnitchShowsTheFirewallOffInSettings(t *testing.T) {
	link := daemonlink.New(testReplyTimeout, func() {})
	link.Connect(func(notification *protocol.Notification) error {
		link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Data: `{"intercepting":false}`})
		return nil
	})
	service, mirror := firewallService(link)

	if _, err := service.RemoveFromFirewall(); err != nil {
		t.Fatalf("RemoveFromFirewall: %v", err)
	}
	if mirror.Current().Intercepting {
		t.Error("settings still show the firewall on")
	}
}

func TestFirewallBackupErrorsAreNamed(t *testing.T) {
	var received []*protocol.Notification
	rejecting, _ := firewallService(linkWithDaemonReplying(protocol.NotificationReplyCode_ERROR, &received))
	_, err := rejecting.RestoreFirewallBackup()
	expectBusError(t, err, "FirewallChangeRejected")

	unconnected, _ := firewallService(daemonlink.New(testReplyTimeout, func() {}))
	_, err = unconnected.FirewallBackupStatus()
	expectBusError(t, err, "DaemonUnavailable")
}
