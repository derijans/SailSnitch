// SPDX-License-Identifier: GPL-3.0-or-later

// Command sailsnitch-agent is the session agent of SailSnitch. It serves the
// daemon's UI socket, prompts the user through notifications, and exports
// the agent on the session bus for the SailSnitch app.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"google.golang.org/grpc"

	"sailsnitch/agent/internal/agentbus"
	"sailsnitch/agent/internal/desktop"
	"sailsnitch/agent/internal/nemo"
	"sailsnitch/agent/internal/peercred"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
	"sailsnitch/agent/internal/uiserver"
)

const (
	daemonUID           = 0
	daemonReplyTimeout  = 5 * time.Second
	recentEventCapacity = 250
)

type options struct {
	socketPath    string
	promptTimeout time.Duration
	quietPeriod   time.Duration
}

func main() {
	var opts options
	flag.StringVar(&opts.socketPath, "socket", "/run/sailsnitch/ui.sock", "UI socket the daemon connects to")
	flag.DurationVar(&opts.promptTimeout, "prompt-timeout", 30*time.Second, "how long a prompt waits before the daemon default action applies")
	flag.DurationVar(&opts.quietPeriod, "unanswered-quiet-period", 30*time.Second, "how long an unanswered question gets the default action without a new prompt")
	flag.Parse()

	if err := run(opts); err != nil {
		slog.Error("agent stopped", "error", err)
		os.Exit(1)
	}
}

func run(opts options) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect session bus: %w", err)
	}
	defer bus.Close()

	signals := agentbus.NewSignals(bus)
	store := rules.NewStore(signals.RulesChanged, daemonReplyTimeout)
	events := recent.NewEvents(recentEventCapacity)
	targets := nemo.ActionTargets{Answers: agentbus.Target(), Details: agentbus.AppTarget()}
	notifier := nemo.NewNotifier(bus, targets, desktop.NewNames(), opts.promptTimeout)
	broker := prompt.NewBroker(prompt.Presenters{notifier, signals}, opts.promptTimeout, opts.quietPeriod)
	if err := agentbus.Export(bus, broker, store, events); err != nil {
		return fmt.Errorf("export %s: %w", agentbus.ServiceName, err)
	}

	listener, err := peercred.Listen(opts.socketPath, daemonUID)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", opts.socketPath, err)
	}
	server := grpc.NewServer()
	protocol.RegisterUIServer(server, uiserver.New(broker, store, events))
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	slog.Info("agent ready", "socket", opts.socketPath, "prompt_timeout", opts.promptTimeout)
	return server.Serve(listener)
}
