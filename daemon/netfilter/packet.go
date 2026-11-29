// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"github.com/florianl/go-nfqueue/v2"
	"github.com/google/gopacket"

	"sailsnitch/daemon/log"
)

// Verdict is the action the kernel applies to a queued packet.
type Verdict int

// Verdicts the daemon sets on queued packets.
const (
	Drop   Verdict = nfqueue.NfDrop
	Accept Verdict = nfqueue.NfAccept
)

// IPv4 is the IP version number of an IPv4 packet.
const IPv4 = 4

// UnknownUID is the UID of a packet that has no local socket owner,
// for example an inbound DNS response.
const UnknownUID uint32 = 0xffffffff

type verdictSender interface {
	SetVerdict(id uint32, verdict int) error
	SetVerdictWithOption(id uint32, verdict int, options ...nfqueue.VerdictOption) error
}

// Packet is a queued network packet waiting for exactly one verdict.
type Packet struct {
	Packet          gopacket.Packet
	Mark            uint32
	UID             uint32
	NetworkProtocol uint8
	IfaceInIdx      int
	IfaceOutIdx     int

	id       uint32
	verdicts verdictSender
}

// SetVerdict applies a verdict to the packet.
func (p *Packet) SetVerdict(v Verdict) {
	p.reportFailure(p.verdicts.SetVerdict(p.id, int(v)))
}

// SetVerdictAndMark applies a verdict and sets the packet mark, so that
// marked packets can be recognised by later firewall rules.
func (p *Packet) SetVerdictAndMark(v Verdict, mark uint32) {
	if mark == 0 {
		p.SetVerdict(v)
		return
	}
	p.reportFailure(p.verdicts.SetVerdictWithOption(p.id, int(v), nfqueue.WithMark(mark)))
}

// IsIPv4 returns if the packet is IPv4.
func (p *Packet) IsIPv4() bool {
	return p.NetworkProtocol == IPv4
}

func (p *Packet) reportFailure(err error) {
	if err != nil {
		log.Error("netfilter: verdict for packet %d failed: %s", p.id, err)
	}
}
