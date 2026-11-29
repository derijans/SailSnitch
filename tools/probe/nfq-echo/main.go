package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	nfqueue "github.com/florianl/go-nfqueue/v2"
	"github.com/mdlayher/netlink"
)

const (
	maxPacketLen   = 0xFFFF
	maxQueueLen    = 0xFF
	verdictTimeout = 15 * time.Millisecond
	unknownOwnerID = -1
)

func main() {
	queueNumber := flag.Uint("queue", 4242, "NFQUEUE number to bind")
	lifetime := flag.Duration("for", 60*time.Second, "how long to accept packets before exiting")
	withConntrack := flag.Bool("conntrack", false, "request conntrack attributes (needs CONFIG_NETFILTER_NETLINK_GLUE_CT)")
	flag.Parse()

	if err := run(uint16(*queueNumber), *lifetime, queueFlags(*withConntrack)); err != nil {
		log.Fatal(err)
	}
}

func queueFlags(withConntrack bool) uint32 {
	flags := uint32(nfqueue.NfQaCfgFlagUIDGid)
	if withConntrack {
		flags |= nfqueue.NfQaCfgFlagConntrack
	}
	return flags
}

func run(queueNumber uint16, lifetime time.Duration, flags uint32) error {
	queue, err := openQueue(queueNumber, flags)
	if err != nil {
		return err
	}
	defer queue.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, lifetime)
	defer cancel()

	acceptAndReport := func(packet nfqueue.Attribute) int {
		reportPacket(packet)
		if err := queue.SetVerdict(*packet.PacketID, nfqueue.NfAccept); err != nil {
			log.Printf("verdict failed: %v", err)
		}
		return 0
	}
	stopOnError := func(err error) int {
		if ctx.Err() == nil {
			log.Printf("receive failed: %v", err)
		}
		return 1
	}
	if err := queue.RegisterWithErrorFunc(ctx, acceptAndReport, stopOnError); err != nil {
		return fmt.Errorf("register queue %d: %w", queueNumber, err)
	}
	fmt.Printf("nfq.bound=%d\n", queueNumber)
	<-ctx.Done()
	return nil
}

func openQueue(queueNumber uint16, flags uint32) (*nfqueue.Nfqueue, error) {
	queue, err := nfqueue.Open(&nfqueue.Config{
		NfQueue:      queueNumber,
		MaxPacketLen: maxPacketLen,
		MaxQueueLen:  maxQueueLen,
		Copymode:     nfqueue.NfQnlCopyPacket,
		Flags:        flags,
		WriteTimeout: verdictTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("open queue %d: %w", queueNumber, err)
	}
	if err := queue.SetOption(netlink.NoENOBUFS, true); err != nil {
		queue.Close()
		return nil, fmt.Errorf("set NoENOBUFS: %w", err)
	}
	return queue, nil
}

func reportPacket(packet nfqueue.Attribute) {
	fmt.Printf("nfq.packet id=%d uid=%d gid=%d payload_len=%d conntrack=%t\n",
		*packet.PacketID,
		ownerIDOrUnknown(packet.UID),
		ownerIDOrUnknown(packet.GID),
		payloadLength(packet.Payload),
		packet.Ct != nil,
	)
}

func ownerIDOrUnknown(id *uint32) int64 {
	if id == nil {
		return unknownOwnerID
	}
	return int64(*id)
}

func payloadLength(payload *[]byte) int {
	if payload == nil {
		return 0
	}
	return len(*payload)
}
