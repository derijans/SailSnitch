// SPDX-License-Identifier: GPL-3.0-or-later

package rules

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"sailsnitch/agent/internal/protocol"
)

// Errors of a rule change sent to the daemon.
var (
	ErrDaemonNotConnected = errors.New("daemon is not connected")
	ErrNoDaemonReply      = errors.New("daemon did not confirm the change in time")
	ErrDaemonRejected     = errors.New("daemon rejected the change")
)

// Sender delivers a notification to the daemon.
type Sender func(*protocol.Notification) error

type daemonConnection struct {
	send Sender
}

type daemonLink struct {
	replyTimeout time.Duration
	lastID       atomic.Uint64

	mu         sync.Mutex
	connection *daemonConnection
	awaiting   map[uint64]chan error
}

func newDaemonLink(replyTimeout time.Duration) *daemonLink {
	return &daemonLink{replyTimeout: replyTimeout, awaiting: make(map[uint64]chan error)}
}

func (l *daemonLink) connect(send Sender) (disconnect func()) {
	connection := &daemonConnection{send: send}
	l.mu.Lock()
	l.connection = connection
	l.mu.Unlock()
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.connection == connection {
			l.connection = nil
		}
	}
}

func (l *daemonLink) acknowledge(reply *protocol.NotificationReply) {
	l.mu.Lock()
	waiting, found := l.awaiting[reply.GetId()]
	delete(l.awaiting, reply.GetId())
	l.mu.Unlock()
	if found {
		waiting <- replyError(reply)
	}
}

func (l *daemonLink) request(action protocol.Action, rule *protocol.Rule) error {
	connection := l.currentConnection()
	if connection == nil {
		return ErrDaemonNotConnected
	}
	id := l.lastID.Add(1)
	reply := l.await(id)
	defer l.stopAwaiting(id)
	if err := connection.send(&protocol.Notification{Id: id, Type: action, Rules: []*protocol.Rule{rule}}); err != nil {
		return err
	}
	select {
	case err := <-reply:
		return err
	case <-time.After(l.replyTimeout):
		return ErrNoDaemonReply
	}
}

func (l *daemonLink) currentConnection() *daemonConnection {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.connection
}

func (l *daemonLink) await(id uint64) <-chan error {
	reply := make(chan error, 1)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.awaiting[id] = reply
	return reply
}

func (l *daemonLink) stopAwaiting(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.awaiting, id)
}

func replyError(reply *protocol.NotificationReply) error {
	if reply.GetCode() == protocol.NotificationReplyCode_ERROR {
		return fmt.Errorf("%w: %s", ErrDaemonRejected, reply.GetData())
	}
	return nil
}
