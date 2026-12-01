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
	"path/filepath"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"google.golang.org/grpc"

	"sailsnitch/agent/internal/agentbus"
	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/desktop"
	"sailsnitch/agent/internal/firewallbackup"
	"sailsnitch/agent/internal/nemo"
	"sailsnitch/agent/internal/peercred"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
	"sailsnitch/agent/internal/settings"
	"sailsnitch/agent/internal/uiserver"
)

const (
	daemonUID           = 0
	daemonReplyTimeout  = 5 * time.Second
	recentEventCapacity = 250
	settingsDirectory   = "sailsnitch-agent"
	settingsFileName    = "settings.json"
)

func main() {
	socketPath := flag.String("socket", "/run/sailsnitch/ui.sock", "UI socket the daemon connects to")
	flag.Parse()

	if err := run(*socketPath); err != nil {
		slog.Error("agent stopped", "error", err)
		os.Exit(1)
	}
}

func run(socketPath string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect session bus: %w", err)
	}
	defer bus.Close()

	signals := agentbus.NewSignals(bus)
	agentSettings, err := loadSettings(signals.SettingsChanged)
	if err != nil {
		return err
	}
	daemon := daemonlink.New(daemonReplyTimeout, signals.SettingsChanged)
	parts := uiserver.Parts{
		Defaults:       agentSettings,
		Rules:          rules.NewStore(daemon, signals.RulesChanged),
		Events:         recent.NewEvents(recentEventCapacity),
		Daemon:         daemon,
		DaemonSettings: daemonsettings.NewMirror(daemon, signals.SettingsChanged),
	}
	targets := nemo.ActionTargets{Answers: agentbus.Target(), Details: agentbus.AppTarget()}
	notifier := nemo.NewNotifier(bus, targets, desktop.NewNames())
	broker := prompt.NewBroker(prompt.Presenters{notifier, signals}, agentSettings)
	parts.Asker = broker
	if err := agentbus.Export(bus, agentbus.Parts{
		Broker:         broker,
		Rules:          parts.Rules,
		Events:         parts.Events,
		Settings:       agentSettings,
		DaemonSettings: parts.DaemonSettings,
		FirewallBackup: firewallbackup.New(daemon, parts.DaemonSettings.ObserveInterception),
	}); err != nil {
		return fmt.Errorf("export %s: %w", agentbus.ServiceName, err)
	}

	return serveDaemon(ctx, socketPath, uiserver.New(parts))
}

func loadSettings(changed func()) (*settings.Store, error) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find the settings directory: %w", err)
	}
	store := settings.NewStore(filepath.Join(configDirectory, settingsDirectory, settingsFileName), changed)
	if err := store.Load(); err != nil {
		slog.Warn("using the standard settings", "error", err)
	}
	return store, nil
}

func serveDaemon(ctx context.Context, socketPath string, service *uiserver.Server) error {
	listener, err := peercred.Listen(socketPath, daemonUID)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", socketPath, err)
	}
	server := grpc.NewServer()
	protocol.RegisterUIServer(server, service)
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	slog.Info("agent ready", "socket", socketPath)
	return server.Serve(listener)
}
