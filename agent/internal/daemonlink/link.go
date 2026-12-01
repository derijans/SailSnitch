// SPDX-License-Identifier: GPL-3.0-or-later

// Package daemonlink sends changes to the daemon over its notification
// stream and waits for the daemon to confirm each one.
package daemonlink

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"sailsnitch/agent/internal/protocol"
)

// Errors of a change sent to the daemon.
var (
	ErrNotConnected = errors.New("daemon is not connected")
	ErrNoReply      = errors.New("daemon did not confirm the change in time")
	ErrRejected     = errors.New("daemon rejected the change")
)

// Sender delivers a notification to the daemon.
type Sender func(*protocol.Notification) error

type connection struct {
	send Sender
}

// Link is the agent's way to the daemon.
type Link struct {
	replyTimeout      time.Duration
	connectionChanged func()
	lastID            atomic.Uint64

	mu         sync.Mutex
	connection *connection
	awaiting   map[uint64]chan error
}

// New returns an unconnected link. A change fails when the daemon does not
// confirm it within replyTimeout. connectionChanged is called after the
// daemon connects or disconnects.
func New(replyTimeout time.Duration, connectionChanged func()) *Link {
	return &Link{replyTimeout: replyTimeout, connectionChanged: connectionChanged, awaiting: make(map[uint64]chan error)}
}

// Connect makes send the way changes reach the daemon until disconnect is
// called. A newer connection stays in place when an older one disconnects.
func (l *Link) Connect(send Sender) (disconnect func()) {
	current := &connection{send: send}
	l.mu.Lock()
	l.connection = current
	l.mu.Unlock()
	l.connectionChanged()
	return func() {
		l.mu.Lock()
		stillCurrent := l.connection == current
		if stillCurrent {
			l.connection = nil
		}
		l.mu.Unlock()
		if stillCurrent {
			l.connectionChanged()
		}
	}
}

// Connected reports whether a daemon stream is connected.
func (l *Link) Connected() bool {
	return l.currentConnection() != nil
}

// Acknowledge passes the daemon's reply to the change waiting for it.
func (l *Link) Acknowledge(reply *protocol.NotificationReply) {
	l.mu.Lock()
	waiting, found := l.awaiting[reply.GetId()]
	delete(l.awaiting, reply.GetId())
	l.mu.Unlock()
	if found {
		waiting <- replyError(reply)
	}
}

// Request sends notification with a new id and waits for the daemon's reply.
func (l *Link) Request(notification *protocol.Notification) error {
	current := l.currentConnection()
	if current == nil {
		return ErrNotConnected
	}
	notification.Id = l.lastID.Add(1)
	reply := l.await(notification.Id)
	defer l.stopAwaiting(notification.Id)
	if err := current.send(notification); err != nil {
		return err
	}
	select {
	case err := <-reply:
		return err
	case <-time.After(l.replyTimeout):
		return ErrNoReply
	}
}

func (l *Link) currentConnection() *connection {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.connection
}

func (l *Link) await(id uint64) <-chan error {
	reply := make(chan error, 1)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.awaiting[id] = reply
	return reply
}

func (l *Link) stopAwaiting(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.awaiting, id)
}

func replyError(reply *protocol.NotificationReply) error {
	if reply.GetCode() == protocol.NotificationReplyCode_ERROR {
		return fmt.Errorf("%w: %s", ErrRejected, reply.GetData())
	}
	return nil
}
