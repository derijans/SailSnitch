// SPDX-License-Identifier: GPL-3.0-or-later

// Package daemonsettings mirrors the daemon settings the user may change
// and sends those changes to the daemon.
package daemonsettings

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
)

// Settings is the daemon's state as last reported or confirmed.
type Settings struct {
	Known         bool
	DefaultAction prompt.Action
	LogLevel      LogLevel
	Intercepting  bool
}

// Mirror keeps the daemon settings and changes them through the daemon.
type Mirror struct {
	daemon  *daemonlink.Link
	changed func()

	mu      sync.Mutex
	current Settings
}

// NewMirror returns a mirror that knows nothing until the daemon subscribes.
// changed is called after every update.
func NewMirror(daemon *daemonlink.Link, changed func()) *Mirror {
	return &Mirror{daemon: daemon, changed: changed}
}

// Current returns the daemon settings.
func (m *Mirror) Current() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

// Connected reports whether changes can reach the daemon now.
func (m *Mirror) Connected() bool {
	return m.daemon.Connected()
}

// Update takes the settings from the configuration the daemon subscribed with.
func (m *Mirror) Update(config *protocol.ClientConfig) {
	var fileSettings struct{ DefaultAction string }
	if err := json.Unmarshal([]byte(config.GetConfig()), &fileSettings); err != nil {
		slog.Warn("daemon configuration is not readable", "error", err)
	}
	m.apply(func(settings *Settings) {
		settings.Known = true
		settings.DefaultAction = prompt.Action(fileSettings.DefaultAction)
		settings.LogLevel = LogLevel(config.GetLogLevel())
		settings.Intercepting = config.GetIsFirewallRunning()
	})
}

// SetDefaultAction changes the action the daemon applies while no agent is
// connected.
func (m *Mirror) SetDefaultAction(action prompt.Action) error {
	if !settableActions[action] {
		return fmt.Errorf("%w: unknown action %q", ErrInvalid, action)
	}
	if err := m.changeConfig(configChange{DefaultAction: &action}); err != nil {
		return err
	}
	m.apply(func(settings *Settings) { settings.DefaultAction = action })
	return nil
}

// SetConnectedDefaultAction changes the action the daemon applies while
// the agent is connected but gives no answer. The daemon does not save it.
func (m *Mirror) SetConnectedDefaultAction(action prompt.Action) error {
	return m.changeConfig(configChange{ConnectedDefaultAction: &action})
}

// SetLogLevel changes the daemon log level.
func (m *Mirror) SetLogLevel(level LogLevel) error {
	if !level.valid() {
		return fmt.Errorf("%w: unknown log level %d", ErrInvalid, level)
	}
	if err := m.changeConfig(configChange{LogLevel: &level}); err != nil {
		return err
	}
	m.apply(func(settings *Settings) { settings.LogLevel = level })
	return nil
}

// SetInterception switches the daemon firewall on or off. The daemon keeps
// the choice across restarts.
func (m *Mirror) SetInterception(on bool) error {
	action := protocol.Action_DISABLE_INTERCEPTION
	if on {
		action = protocol.Action_ENABLE_INTERCEPTION
	}
	if err := m.daemon.Request(&protocol.Notification{Type: action}); err != nil {
		return err
	}
	m.apply(func(settings *Settings) { settings.Intercepting = on })
	return nil
}

// ObserveInterception takes the interception state a daemon reply reported.
func (m *Mirror) ObserveInterception(on bool) {
	m.apply(func(settings *Settings) { settings.Intercepting = on })
}

func (m *Mirror) changeConfig(change configChange) error {
	encoded, err := json.Marshal(change)
	if err != nil {
		return err
	}
	return m.daemon.Request(&protocol.Notification{Type: protocol.Action_CHANGE_CONFIG, Data: string(encoded)})
}

func (m *Mirror) apply(update func(*Settings)) {
	m.mu.Lock()
	update(&m.current)
	m.mu.Unlock()
	m.changed()
}
