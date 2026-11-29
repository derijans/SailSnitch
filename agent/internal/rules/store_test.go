// SPDX-License-Identifier: GPL-3.0-or-later

package rules

import (
	"errors"
	"testing"

	"sailsnitch/agent/internal/protocol"
)

func TestChangesNeedTheDaemon(t *testing.T) {
	store := NewStore(func() {})

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); !errors.Is(err, ErrDaemonNotConnected) {
		t.Fatalf("Set() error = %v, want ErrDaemonNotConnected", err)
	}
	if len(store.List()) != 0 {
		t.Fatal("a rule the daemon never received is listed")
	}
}

func TestChangesAreSentToTheDaemon(t *testing.T) {
	var sent []*protocol.Notification
	changes := 0
	store := NewStore(func() { changes++ })
	store.Connect(func(notification *protocol.Notification) error {
		sent = append(sent, notification)
		return nil
	})

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("allow-curl"); err != nil {
		t.Fatal(err)
	}

	if len(sent) != 2 || sent[0].Type != protocol.Action_CHANGE_RULE || sent[1].Type != protocol.Action_DELETE_RULE ||
		sent[1].Rules[0].Name != "allow-curl" {
		t.Fatalf("sent = %v, want CHANGE_RULE then DELETE_RULE of allow-curl", sent)
	}
	if len(store.List()) != 0 || changes != 2 {
		t.Fatalf("rules = %v after %d changes, want none after 2", store.List(), changes)
	}
}
