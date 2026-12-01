// SPDX-License-Identifier: GPL-3.0-or-later

package firewallbackup

import (
	"errors"
	"testing"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
)

const removedReport = `{"backup":null,"intercepting":false,"sailSnitchEntries":0,"families":[]}`

type daemonReply struct {
	code protocol.NotificationReplyCode
	data string
}

func clientWithDaemonReplying(reply daemonReply, sent *[]protocol.Action, seen *[]bool) *Client {
	link := daemonlink.New(time.Second, func() {})
	link.Connect(func(notification *protocol.Notification) error {
		*sent = append(*sent, notification.GetType())
		link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: reply.code, Data: reply.data})
		return nil
	})
	return New(link, func(on bool) { *seen = append(*seen, on) })
}

func TestEachMethodSendsItsActionAndReturnsTheReport(t *testing.T) {
	var sent []protocol.Action
	var seen []bool
	client := clientWithDaemonReplying(daemonReply{protocol.NotificationReplyCode_OK, removedReport}, &sent, &seen)

	for _, call := range []func() (string, error){client.Status, client.RemoveSailSnitch, client.Restore} {
		if report, err := call(); err != nil || report != removedReport {
			t.Errorf("report = %q, %v; want the daemon's report", report, err)
		}
	}
	want := []protocol.Action{
		protocol.Action_FIREWALL_BACKUP_STATUS,
		protocol.Action_REMOVE_FROM_FIREWALL,
		protocol.Action_RESTORE_FIREWALL_BACKUP,
	}
	if len(sent) != len(want) || sent[0] != want[0] || sent[1] != want[1] || sent[2] != want[2] {
		t.Errorf("sent %v, want %v", sent, want)
	}
	if len(seen) != 3 || seen[1] {
		t.Errorf("interception seen %v, want three times off", seen)
	}
}

func TestReportsWithoutInterceptionStateAreRefused(t *testing.T) {
	for _, data := range []string{"", "refused", `{"backup":null}`, `{"intercepting":"no"}`} {
		var sent []protocol.Action
		var seen []bool
		client := clientWithDaemonReplying(daemonReply{protocol.NotificationReplyCode_OK, data}, &sent, &seen)
		if _, err := client.Status(); !errors.Is(err, ErrInvalidReport) {
			t.Errorf("report %q: error = %v, want ErrInvalidReport", data, err)
		}
		if len(seen) != 0 {
			t.Errorf("report %q changed the interception state", data)
		}
	}
}

func TestRefusalsOfTheDaemonArePassedOn(t *testing.T) {
	var sent []protocol.Action
	var seen []bool
	client := clientWithDaemonReplying(daemonReply{protocol.NotificationReplyCode_ERROR, "the firewall is on"}, &sent, &seen)
	if _, err := client.Restore(); !errors.Is(err, daemonlink.ErrRejected) {
		t.Errorf("error = %v, want ErrRejected", err)
	}
}
