// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"errors"

	"github.com/florianl/go-nfqueue/v2"
	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

var errEmptyPayload = errors.New("queued packet has no payload")

var lazyDecoding = gopacket.DecodeOptions{Lazy: true, NoCopy: true}

func (p *Packet) decode(attributes nfqueue.Attribute) error {
	if attributes.Payload == nil || len(*attributes.Payload) == 0 {
		return errEmptyPayload
	}
	payload := append([]byte(nil), *attributes.Payload...)

	p.NetworkProtocol = ipVersion(payload)
	p.Packet = gopacket.NewPacket(payload, p.networkLayerType(), lazyDecoding)
	p.Mark = valueOr(attributes.Mark, 0)
	p.UID = valueOr(attributes.UID, UnknownUID)
	p.IfaceInIdx = int(valueOr(attributes.InDev, 0))
	p.IfaceOutIdx = int(valueOr(attributes.OutDev, 0))
	return nil
}

func (p *Packet) networkLayerType() gopacket.LayerType {
	if p.IsIPv4() {
		return layers.LayerTypeIPv4
	}
	return layers.LayerTypeIPv6
}

func valueOr(attribute *uint32, absent uint32) uint32 {
	if attribute == nil {
		return absent
	}
	return *attribute
}

func ipVersion(ipHeader []byte) uint8 {
	return ipHeader[0] >> 4
}
