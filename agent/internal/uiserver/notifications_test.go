// SPDX-License-Identifier: GPL-3.0-or-later

package uiserver

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"google.golang.org/grpc"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
)

const (
	streamWaitLimit   = 5 * time.Second
	testEventCapacity = 10
)

type fakeNotificationStream struct {
	grpc.ServerStream

	receiving chan struct{}
	closed    chan struct{}
	sent      chan *protocol.Notification
	replies   chan *protocol.NotificationReply
}

func newFakeNotificationStream() *fakeNotificationStream {
	return &fakeNotificationStream{
		receiving: make(chan struct{}, 1),
		closed:    make(chan struct{}),
		sent:      make(chan *protocol.Notification, 1),
		replies:   make(chan *protocol.NotificationReply, 1),
	}
}

func (s *fakeNotificationStream) Send(notification *protocol.Notification) error {
	s.sent <- notification
	s.replies <- &protocol.NotificationReply{Id: notification.GetId(), Code: protocol.NotificationReplyCode_OK}
	return nil
}

func (s *fakeNotificationStream) Recv() (*protocol.NotificationReply, error) {
	select {
	case s.receiving <- struct{}{}:
	default:
	}
	select {
	case reply := <-s.replies:
		return reply, nil
	case <-s.closed:
		return nil, io.EOF
	}
}

func (s *fakeNotificationStream) Context() context.Context {
	return context.Background()
}

func newTestServer() (*Server, *rules.Store) {
	link := daemonlink.New(streamWaitLimit, func() {})
	store := rules.NewStore(link, func() {})
	return New(Parts{Rules: store, Events: recent.NewEvents(testEventCapacity), Daemon: link}), store
}

func serveNotifications(t *testing.T, server *Server, stream *fakeNotificationStream) <-chan struct{} {
	t.Helper()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		if err := server.Notifications(stream); err != nil {
			t.Errorf("Notifications() error = %v", err)
		}
	}()
	waitFor(t, stream.receiving, "stream to start receiving")
	return finished
}

func waitFor[T any](t *testing.T, ready <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-ready:
		return value
	case <-time.After(streamWaitLimit):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

func TestClosingAnOldStreamKeepsTheNewerStreamConnected(t *testing.T) {
	server, store := newTestServer()
	oldStream := newFakeNotificationStream()
	newStream := newFakeNotificationStream()
	oldFinished := serveNotifications(t, server, oldStream)
	newFinished := serveNotifications(t, server, newStream)

	close(oldStream.closed)
	waitFor(t, oldFinished, "old stream to finish")

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); err != nil {
		t.Fatalf("Set() after the old stream closed: %v", err)
	}
	if sent := waitFor(t, newStream.sent, "change on the newer stream"); sent.GetRules()[0].GetName() != "allow-curl" {
		t.Fatalf("newer stream got %v, want the allow-curl change", sent)
	}
	close(newStream.closed)
	waitFor(t, newFinished, "newer stream to finish")
}

func TestClosingTheCurrentStreamDisconnectsTheDaemon(t *testing.T) {
	server, store := newTestServer()
	stream := newFakeNotificationStream()
	finished := serveNotifications(t, server, stream)

	close(stream.closed)
	waitFor(t, finished, "stream to finish")

	if err := store.Set(&protocol.Rule{Name: "allow-curl"}); !errors.Is(err, daemonlink.ErrNotConnected) {
		t.Fatalf("Set() error = %v, want ErrDaemonNotConnected", err)
	}
}
