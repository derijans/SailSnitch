// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"context"
	"testing"

	"github.com/florianl/go-nfqueue/v2"
)

func newQueueWithoutKernel(backlog int, defaultVerdict Verdict) (*Queue, *verdictRecorder) {
	recorder := &verdictRecorder{}
	ctx, stop := context.WithCancel(context.Background())
	queue := &Queue{
		verdicts:       recorder,
		packets:        make(chan Packet, backlog),
		defaultVerdict: func() Verdict { return defaultVerdict },
		ctx:            ctx,
		stop:           stop,
	}
	return queue, recorder
}

func queuedTCPSyn(t *testing.T, packetID uint32) nfqueue.Attribute {
	payload := tcpSynIPv4(t)
	return nfqueue.Attribute{PacketID: &packetID, Payload: &payload}
}

func TestBusyWorkersGetDefaultVerdictNotAccept(t *testing.T) {
	queue, recorder := newQueueWithoutKernel(0, Drop)

	queue.onPacket(queuedTCPSyn(t, 7))

	verdicts := recorder.recorded()
	if len(verdicts) != 1 || verdicts[0] != (recordedVerdict{packetID: 7, verdict: Drop}) {
		t.Fatalf("verdicts = %+v, want one Drop for packet 7", verdicts)
	}
}

func TestPacketReachesWorkerWithoutVerdict(t *testing.T) {
	queue, recorder := newQueueWithoutKernel(1, Drop)

	queue.onPacket(queuedTCPSyn(t, 8))

	packet := <-queue.Packets()
	if packet.id != 8 || !packet.IsIPv4() {
		t.Fatalf("worker got packet %d (IPv%d), want IPv4 packet 8", packet.id, packet.NetworkProtocol)
	}
	if verdicts := recorder.recorded(); len(verdicts) != 0 {
		t.Fatalf("verdicts before the worker decided = %+v, want none", verdicts)
	}
}

func TestPacketWithoutPayloadGetsDefaultVerdict(t *testing.T) {
	queue, recorder := newQueueWithoutKernel(1, Accept)
	packetID := uint32(9)

	queue.onPacket(nfqueue.Attribute{PacketID: &packetID})

	verdicts := recorder.recorded()
	if len(verdicts) != 1 || verdicts[0] != (recordedVerdict{packetID: 9, verdict: Accept}) {
		t.Fatalf("verdicts = %+v, want one Accept for packet 9", verdicts)
	}
	if len(queue.Packets()) != 0 {
		t.Fatal("undecodable packet was handed to a worker")
	}
}

func TestPacketAfterCloseIsNotDelivered(t *testing.T) {
	queue, _ := newQueueWithoutKernel(1, Drop)
	queue.stopDelivery()

	queue.onPacket(queuedTCPSyn(t, 10))

	if _, open := <-queue.Packets(); open {
		t.Fatal("packet delivered after close")
	}
}

func TestVerdictAndMarkSetsMarkOnlyWhenNonZero(t *testing.T) {
	recorder := &verdictRecorder{}
	unmarked := Packet{id: 1, verdicts: recorder}
	marked := Packet{id: 2, verdicts: recorder}

	unmarked.SetVerdictAndMark(Accept, 0)
	marked.SetVerdictAndMark(Accept, 0x1)

	want := []recordedVerdict{
		{packetID: 1, verdict: Accept},
		{packetID: 2, verdict: Accept, optionUsed: true},
	}
	if got := recorder.recorded(); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("verdicts = %+v, want %+v", got, want)
	}
}
