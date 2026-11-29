// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"errors"
	"net"
	"testing"

	"github.com/florianl/go-nfqueue/v2"
	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

var (
	phoneAddress       = net.IPv4(192, 168, 2, 15)
	destinationAddress = net.IPv4(198, 51, 100, 7)
	phoneAddress6      = net.ParseIP("2001:db8::15")
	destinationAddr6   = net.ParseIP("2001:db8::7")
)

func serialize(t *testing.T, packetLayers ...gopacket.SerializableLayer) []byte {
	t.Helper()
	buffer := gopacket.NewSerializeBuffer()
	options := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buffer, options, packetLayers...); err != nil {
		t.Fatalf("serialize test packet: %v", err)
	}
	return buffer.Bytes()
}

func tcpSynIPv4(t *testing.T) []byte {
	ip := &layers.IPv4{Version: 4, IHL: 5, TTL: 64, Protocol: layers.IPProtocolTCP, SrcIP: phoneAddress, DstIP: destinationAddress}
	tcp := &layers.TCP{SrcPort: 40000, DstPort: 443, SYN: true}
	if err := tcp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("set checksum layer: %v", err)
	}
	return serialize(t, ip, tcp)
}

func udpIPv6(t *testing.T) []byte {
	ip := &layers.IPv6{Version: 6, HopLimit: 64, NextHeader: layers.IPProtocolUDP, SrcIP: phoneAddress6, DstIP: destinationAddr6}
	udp := &layers.UDP{SrcPort: 40001, DstPort: 53}
	if err := udp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatalf("set checksum layer: %v", err)
	}
	return serialize(t, ip, udp)
}

func uint32Pointer(value uint32) *uint32 {
	return &value
}

func TestDecodeReadsIPv4Destination(t *testing.T) {
	payload := tcpSynIPv4(t)
	var packet Packet

	if err := packet.decode(nfqueue.Attribute{Payload: &payload, UID: uint32Pointer(100000)}); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if !packet.IsIPv4() {
		t.Fatalf("NetworkProtocol = %d, want IPv4", packet.NetworkProtocol)
	}
	ip, isIPv4 := packet.Packet.NetworkLayer().(*layers.IPv4)
	if !isIPv4 || !ip.DstIP.Equal(destinationAddress) {
		t.Fatalf("network layer = %v, want IPv4 to %s", packet.Packet.NetworkLayer(), destinationAddress)
	}
	if packet.UID != 100000 {
		t.Fatalf("UID = %d, want the uid delivered by the kernel", packet.UID)
	}
}

func TestDecodeReadsIPv6Destination(t *testing.T) {
	payload := udpIPv6(t)
	var packet Packet

	if err := packet.decode(nfqueue.Attribute{Payload: &payload}); err != nil {
		t.Fatalf("decode: %v", err)
	}

	ip, isIPv6 := packet.Packet.NetworkLayer().(*layers.IPv6)
	if packet.IsIPv4() || !isIPv6 || !ip.DstIP.Equal(destinationAddr6) {
		t.Fatalf("network layer = %v, want IPv6 to %s", packet.Packet.NetworkLayer(), destinationAddr6)
	}
}

func TestDecodeMarksPacketWithoutSocketOwnerAsUnknownUID(t *testing.T) {
	payload := udpIPv6(t)
	var packet Packet

	if err := packet.decode(nfqueue.Attribute{Payload: &payload}); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if packet.UID != UnknownUID {
		t.Fatalf("UID = %d, want UnknownUID", packet.UID)
	}
}

func TestDecodeKeepsPacketWhenReceiveBufferIsReused(t *testing.T) {
	payload := tcpSynIPv4(t)
	var packet Packet
	if err := packet.decode(nfqueue.Attribute{Payload: &payload}); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for i := range payload {
		payload[i] = 0
	}

	ip, isIPv4 := packet.Packet.NetworkLayer().(*layers.IPv4)
	if !isIPv4 || !ip.DstIP.Equal(destinationAddress) {
		t.Fatalf("packet changed with the receive buffer: %v", packet.Packet.NetworkLayer())
	}
}

func TestDecodeRejectsEmptyPayload(t *testing.T) {
	empty := []byte{}
	var packet Packet

	for _, attributes := range []nfqueue.Attribute{{}, {Payload: &empty}} {
		if err := packet.decode(attributes); !errors.Is(err, errEmptyPayload) {
			t.Fatalf("decode(%v) error = %v, want errEmptyPayload", attributes, err)
		}
	}
}
