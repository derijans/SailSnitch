// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/godbus/dbus/v5"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/settings"
)

type settingsJSON struct {
	Prompt               settings.PromptJSON `json:"prompt"`
	PromptTimeoutSeconds uint32              `json:"promptTimeoutSeconds"`
	QuietPeriodSeconds   uint32              `json:"quietPeriodSeconds"`
	Limits               limitsJSON          `json:"limits"`
	Daemon               daemonJSON          `json:"daemon"`
}

type limitsJSON struct {
	PromptTimeoutMinSeconds uint32 `json:"promptTimeoutMinSeconds"`
	PromptTimeoutMaxSeconds uint32 `json:"promptTimeoutMaxSeconds"`
	QuietPeriodMaxSeconds   uint32 `json:"quietPeriodMaxSeconds"`
}

type daemonJSON struct {
	Connected     bool   `json:"connected"`
	Known         bool   `json:"known"`
	DefaultAction string `json:"defaultAction"`
	LogLevel      string `json:"logLevel"`
	Intercepting  bool   `json:"intercepting"`
}

var settingLimits = limitsJSON{
	PromptTimeoutMinSeconds: settings.WholeSeconds(settings.MinPromptTimeout),
	PromptTimeoutMaxSeconds: settings.WholeSeconds(settings.MaxPromptTimeout),
	QuietPeriodMaxSeconds:   settings.WholeSeconds(settings.MaxQuietPeriod),
}

// Settings returns the agent and daemon settings as JSON.
func (s *Service) Settings() (string, *dbus.Error) {
	agent := s.settings.Current()
	daemon := s.daemonSettings.Current()
	encoded, err := json.Marshal(settingsJSON{
		Prompt:               settings.NewPromptJSON(agent.Prompt),
		PromptTimeoutSeconds: settings.WholeSeconds(agent.PromptTimeout),
		QuietPeriodSeconds:   settings.WholeSeconds(agent.QuietPeriod),
		Limits:               settingLimits,
		Daemon: daemonJSON{
			Connected:     s.daemonSettings.Connected(),
			Known:         daemon.Known,
			DefaultAction: string(daemon.DefaultAction),
			LogLevel:      daemon.LogLevel.String(),
			Intercepting:  daemon.Intercepting,
		},
	})
	if err != nil {
		return "", busError("Internal", err)
	}
	return string(encoded), nil
}

// SetPromptDefaults saves the answer the prompt starts from, which also
// answers unanswered questions.
func (s *Service) SetPromptDefaults(defaultsJSON string) *dbus.Error {
	defaults, err := settings.DecodePromptDefaults([]byte(defaultsJSON))
	if err != nil {
		return agentSettingError(err)
	}
	previousAction := s.settings.PromptDefaults().Action
	if err := s.settings.SetPromptDefaults(defaults); err != nil {
		return agentSettingError(err)
	}
	if defaults.Action != previousAction {
		s.tellDaemonConnectedDefaultAction(defaults.Action)
	}
	return nil
}

// SetPromptTimeout saves how many seconds a prompt waits.
func (s *Service) SetPromptTimeout(seconds uint32) *dbus.Error {
	return agentSettingError(s.settings.SetPromptTimeout(settings.Seconds(seconds)))
}

// SetQuietPeriod saves how many seconds an unanswered question stays quiet.
func (s *Service) SetQuietPeriod(seconds uint32) *dbus.Error {
	return agentSettingError(s.settings.SetQuietPeriod(settings.Seconds(seconds)))
}

// SetDefaultAction changes the daemon action while no agent is connected.
func (s *Service) SetDefaultAction(action string) *dbus.Error {
	return daemonSettingError(s.daemonSettings.SetDefaultAction(prompt.Action(action)))
}

// SetLogLevel changes the daemon log level: debug, info, important,
// warning or error.
func (s *Service) SetLogLevel(level string) *dbus.Error {
	parsed, err := daemonsettings.ParseLogLevel(level)
	if err != nil {
		return daemonSettingError(err)
	}
	return daemonSettingError(s.daemonSettings.SetLogLevel(parsed))
}

// SetInterception switches the firewall on or off.
func (s *Service) SetInterception(enabled bool) *dbus.Error {
	return daemonSettingError(s.daemonSettings.SetInterception(enabled))
}

func (s *Service) tellDaemonConnectedDefaultAction(action prompt.Action) {
	if !s.daemonSettings.Connected() {
		return
	}
	if err := s.daemonSettings.SetConnectedDefaultAction(action); err != nil {
		slog.Warn("daemon keeps its previous connected default action until it subscribes again", "error", err)
	}
}

func agentSettingError(err error) *dbus.Error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, settings.ErrInvalid):
		return busError("InvalidSetting", err)
	default:
		return busError("SettingNotSaved", err)
	}
}

func daemonSettingError(err error) *dbus.Error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, daemonsettings.ErrInvalid):
		return busError("InvalidSetting", err)
	case errors.Is(err, daemonlink.ErrRejected):
		return busError("SettingRejected", err)
	default:
		return busError("DaemonUnavailable", err)
	}
}
