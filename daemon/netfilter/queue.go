// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/florianl/go-nfqueue/v2"
	"github.com/mdlayher/netlink"

	"sailsnitch/daemon/log"
)

const (
	maxQueuedPackets    = 4096
	maxCopiedPacketSize = 4096
	// go-nfqueue sets one socket write deadline, shared by all workers,
	// just before each verdict. A worker descheduled past a short deadline
	// fails its verdict, so the deadline only guards against a hung socket.
	verdictWriteTimeout = 2 * time.Second
	workerHandoffWait   = time.Millisecond
	packetBacklog       = 1024
)

// DefaultVerdict returns the verdict for a packet that the daemon cannot
// hand to a worker. It follows the configured default action.
type DefaultVerdict func() Verdict

// Queue receives the packets of one netfilter queue.
// Verdicts are set asynchronously, so a slow decision never blocks the queue.
type Queue struct {
	kernelQueue    *nfqueue.Nfqueue
	verdicts       verdictSender
	packets        chan Packet
	defaultVerdict DefaultVerdict
	ctx            context.Context
	stop           context.CancelFunc
	closing        sync.RWMutex
	closed         bool
}

// NewQueue binds the netfilter queue queueID and starts receiving packets.
func NewQueue(queueID uint16, defaultVerdict DefaultVerdict) (*Queue, error) {
	kernelQueue, err := openKernelQueue(queueID)
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	q := &Queue{
		kernelQueue:    kernelQueue,
		verdicts:       kernelQueue,
		packets:        make(chan Packet, packetBacklog),
		defaultVerdict: defaultVerdict,
		ctx:            ctx,
		stop:           stop,
	}
	if err := kernelQueue.RegisterWithErrorFunc(ctx, q.onPacket, q.onReceiveError); err != nil {
		stop()
		kernelQueue.Close()
		return nil, fmt.Errorf("bind netfilter queue %d: %w", queueID, err)
	}
	return q, nil
}

func openKernelQueue(queueID uint16) (*nfqueue.Nfqueue, error) {
	kernelQueue, err := nfqueue.Open(&nfqueue.Config{
		NfQueue:      queueID,
		MaxQueueLen:  maxQueuedPackets,
		MaxPacketLen: maxCopiedPacketSize,
		Copymode:     nfqueue.NfQnlCopyPacket,
		Flags:        nfqueue.NfQaCfgFlagUIDGid,
		WriteTimeout: verdictWriteTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("open netfilter queue %d: %w", queueID, err)
	}
	if err := kernelQueue.SetOption(netlink.NoENOBUFS, true); err != nil {
		kernelQueue.Close()
		return nil, fmt.Errorf("disable ENOBUFS on netfilter queue %d: %w", queueID, err)
	}
	return kernelQueue, nil
}

// Packets returns the channel of received packets.
// It is closed when the queue is closed.
func (q *Queue) Packets() <-chan Packet {
	return q.packets
}

// Close stops receiving packets and releases the netfilter queue.
func (q *Queue) Close() {
	if !q.stopDelivery() {
		return
	}
	if err := q.kernelQueue.Close(); err != nil {
		log.Warning("netfilter: closing queue: %s", err)
	}
}

func (q *Queue) stopDelivery() (wasDelivering bool) {
	q.stop()
	q.closing.Lock()
	defer q.closing.Unlock()
	if q.closed {
		return false
	}
	q.closed = true
	close(q.packets)
	return true
}

func (q *Queue) onPacket(attributes nfqueue.Attribute) int {
	if attributes.PacketID == nil {
		log.Warning("netfilter: received a queued packet without id")
		return 0
	}
	packet := Packet{id: *attributes.PacketID, verdicts: q.verdicts}
	if err := packet.decode(attributes); err != nil {
		log.Warning("netfilter: packet %d: %s, applying the default verdict", packet.id, err)
		packet.SetVerdict(q.defaultVerdict())
		return 0
	}
	q.handToWorker(packet)
	return 0
}

func (q *Queue) handToWorker(packet Packet) {
	q.closing.RLock()
	defer q.closing.RUnlock()
	if q.closed {
		return
	}
	select {
	case q.packets <- packet:
	case <-time.After(workerHandoffWait):
		log.Warning("netfilter: no worker took packet %d within %s, applying the default verdict", packet.id, workerHandoffWait)
		packet.SetVerdict(q.defaultVerdict())
	case <-q.ctx.Done():
	}
}

func (q *Queue) onReceiveError(err error) int {
	if q.ctx.Err() != nil {
		return 1
	}
	log.Warning("netfilter: receiving from queue: %s", err)
	return 0
}
