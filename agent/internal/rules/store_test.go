// SPDX-License-Identifier: GPL-3.0-or-later

package rules

import (
	"errors"
	"testing"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
)

const (
	testReplyTimeout = time.Second
	noReplyTimeout   = 10 * time.Millisecond
)

type fakeDaemon struct {
	link      *daemonlink.Link
	replyCode protocol.NotificationReplyCode
	silent    bool
	received  []*protocol.Notification
}

func newTestStore(changed func(), replyTimeout time.Duration) (*Store, *daemonlink.Link) {
	link := daemonlink.New(replyTimeout, func() {})
	return NewStore(link, changed), link
}

func connectFakeDaemon(link *daemonlink.Link, replyCode protocol.NotificationReplyCode) *fakeDaemon {
	daemon := &fakeDaemon{link: link, replyCode: replyCode}
	link.Connect(daemon.receive)
	return daemon
}

func (d *fakeDaemon) receive(notification *protocol.Notification) error {
	d.received = append(d.received, notification)
	if !d.silent {
		d.link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: d.replyCode, Data: "invalid rule"})
	}
	return nil
}

func listedNames(store *Store) []string {
	var names []string
	for _, rule := range store.List() {
		names = append(names, rule.GetName())
	}
	return names
}

func TestChangesNeedTheDaemon(t *testing.T) {
	store, _ := newTestStore(func() {}, testReplyTimeout)

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); !errors.Is(err, daemonlink.ErrNotConnected) {
		t.Fatalf("Set() error = %v, want daemonlink.ErrNotConnected", err)
	}
	if len(store.List()) != 0 {
		t.Fatal("a rule the daemon never received is listed")
	}
}

func TestConfirmedChangesAreApplied(t *testing.T) {
	changes := 0
	store, link := newTestStore(func() { changes++ }, testReplyTimeout)
	daemon := connectFakeDaemon(link, protocol.NotificationReplyCode_OK)

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("allow-curl"); err != nil {
		t.Fatal(err)
	}

	sent := daemon.received
	if len(sent) != 2 || sent[0].Type != protocol.Action_CHANGE_RULE || sent[1].Type != protocol.Action_DELETE_RULE ||
		sent[1].Rules[0].Name != "allow-curl" || sent[0].Id == sent[1].Id {
		t.Fatalf("sent = %v, want CHANGE_RULE then DELETE_RULE of allow-curl with distinct ids", sent)
	}
	if len(store.List()) != 0 || changes != 2 {
		t.Fatalf("rules = %v after %d changes, want none after 2", listedNames(store), changes)
	}
}

func TestRejectedChangesAreNotApplied(t *testing.T) {
	store, link := newTestStore(func() {}, testReplyTimeout)
	store.ReplaceAll([]*protocol.Rule{{Name: "allow-curl"}})
	connectFakeDaemon(link, protocol.NotificationReplyCode_ERROR)

	if err := store.Set(&protocol.Rule{Name: "../evil"}); !errors.Is(err, daemonlink.ErrRejected) {
		t.Fatalf("Set() error = %v, want daemonlink.ErrRejected", err)
	}
	if err := store.Delete("allow-curl"); !errors.Is(err, daemonlink.ErrRejected) {
		t.Fatalf("Delete() error = %v, want daemonlink.ErrRejected", err)
	}

	if names := listedNames(store); len(names) != 1 || names[0] != "allow-curl" {
		t.Fatalf("rules = %v, want only allow-curl", names)
	}
}

func TestUnconfirmedChangesTimeOut(t *testing.T) {
	store, link := newTestStore(func() {}, noReplyTimeout)
	daemon := connectFakeDaemon(link, protocol.NotificationReplyCode_OK)
	daemon.silent = true

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); !errors.Is(err, daemonlink.ErrNoReply) {
		t.Fatalf("Set() error = %v, want daemonlink.ErrNoReply", err)
	}
	if len(store.List()) != 0 {
		t.Fatal("a rule the daemon never confirmed is listed")
	}
}
