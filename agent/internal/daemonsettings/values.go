// SPDX-License-Identifier: GPL-3.0-or-later

package daemonsettings

import (
	"errors"
	"fmt"

	"sailsnitch/agent/internal/prompt"
)

// ErrInvalid is returned for a value the daemon does not know.
var ErrInvalid = errors.New("invalid daemon setting")

// LogLevel is the daemon's minimum log level, as numbered by the daemon.
type LogLevel int32

// Daemon log levels.
const (
	LogDebug LogLevel = iota
	LogInfo
	LogImportant
	LogWarning
	LogError
)

var logLevelNames = map[LogLevel]string{
	LogDebug:     "debug",
	LogInfo:      "info",
	LogImportant: "important",
	LogWarning:   "warning",
	LogError:     "error",
}

var settableActions = map[prompt.Action]bool{prompt.Allow: true, prompt.Deny: true, prompt.Reject: true}

type configChange struct {
	DefaultAction          *prompt.Action `json:"DefaultAction,omitempty"`
	LogLevel               *LogLevel      `json:"LogLevel,omitempty"`
	ConnectedDefaultAction *prompt.Action `json:"ConnectedDefaultAction,omitempty"`
}

// ParseLogLevel reads a log level name.
func ParseLogLevel(name string) (LogLevel, error) {
	for level, levelName := range logLevelNames {
		if levelName == name {
			return level, nil
		}
	}
	return 0, fmt.Errorf("%w: unknown log level %q", ErrInvalid, name)
}

// String returns the log level name, empty for an unknown level.
func (l LogLevel) String() string {
	return logLevelNames[l]
}

func (l LogLevel) valid() bool {
	_, known := logLevelNames[l]
	return known
}
