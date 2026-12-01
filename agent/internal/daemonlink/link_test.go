// SPDX-License-Identifier: GPL-3.0-or-later

package daemonlink

import (
	"errors"
	"testing"
	"time"

	"sailsnitch/agent/internal/protocol"
)

const testReplyTimeout = time.Second

func TestConnectionChangesAreAnnounced(t *testing.T) {
	changes := 0
	link := New(testReplyTimeout, func() { changes++ })

	disconnectOld := link.Connect(func(*protocol.Notification) error { return nil })
	disconnectNew := link.Connect(func(*protocol.Notification) error { return nil })
	disconnectOld()
	connectedAfterOldLeft := link.Connected()
	disconnectNew()

	if !connectedAfterOldLeft {
		t.Error("closing an older stream disconnected the newer one")
	}
	if link.Connected() {
		t.Error("link is connected after the current stream closed")
	}
	if changes != 3 {
		t.Errorf("announced %d connection changes, want 3 (two connects, one disconnect)", changes)
	}
}

func TestRequestsGetDistinctIdsAndTheirReplies(t *testing.T) {
	link := New(testReplyTimeout, func() {})
	var sent []uint64
	link.Connect(func(notification *protocol.Notification) error {
		sent = append(sent, notification.GetId())
		code := protocol.NotificationReplyCode_OK
		if notification.GetType() == protocol.Action_DISABLE_INTERCEPTION {
			code = protocol.NotificationReplyCode_ERROR
		}
		link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: code, Data: "refused"})
		return nil
	})

	if err := link.Request(&protocol.Notification{Type: protocol.Action_ENABLE_INTERCEPTION}); err != nil {
		t.Errorf("confirmed request: %v", err)
	}
	if err := link.Request(&protocol.Notification{Type: protocol.Action_DISABLE_INTERCEPTION}); !errors.Is(err, ErrRejected) {
		t.Errorf("refused request = %v, want ErrRejected", err)
	}
	if len(sent) != 2 || sent[0] == sent[1] {
		t.Errorf("sent ids %v, want two distinct ids", sent)
	}
}

func TestQueryReturnsTheDataOfTheReply(t *testing.T) {
	link := New(testReplyTimeout, func() {})
	link.Connect(func(notification *protocol.Notification) error {
		link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: protocol.NotificationReplyCode_OK, Data: `{"backup":null}`})
		return nil
	})

	data, err := link.Query(&protocol.Notification{Type: protocol.Action_FIREWALL_BACKUP_STATUS}, testReplyTimeout)
	if err != nil || data != `{"backup":null}` {
		t.Errorf("Query = %q, %v; want the reply data", data, err)
	}
}

func TestQueryWaitsForItsOwnTimeout(t *testing.T) {
	link := New(time.Millisecond, func() {})
	link.Connect(func(notification *protocol.Notification) error {
		go func() {
			time.Sleep(50 * time.Millisecond)
			link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Data: "late"})
		}()
		return nil
	})

	if data, err := link.Query(&protocol.Notification{}, testReplyTimeout); err != nil || data != "late" {
		t.Errorf("Query = %q, %v; want the late reply within its own timeout", data, err)
	}
}

func TestUnconnectedAndSilentDaemonsFailRequests(t *testing.T) {
	link := New(10*time.Millisecond, func() {})
	if err := link.Request(&protocol.Notification{}); !errors.Is(err, ErrNotConnected) {
		t.Errorf("request without daemon = %v, want ErrNotConnected", err)
	}
	link.Connect(func(*protocol.Notification) error { return nil })
	if err := link.Request(&protocol.Notification{}); !errors.Is(err, ErrNoReply) {
		t.Errorf("request to a silent daemon = %v, want ErrNoReply", err)
	}
}
