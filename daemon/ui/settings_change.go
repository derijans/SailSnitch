// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"sailsnitch/daemon/log"
	"sailsnitch/daemon/rule"
)

const maxSettingsChangeBytes = 1024

var settableActions = map[string]bool{
	string(rule.Allow):  true,
	string(rule.Deny):   true,
	string(rule.Reject): true,
}

type settingsChange struct {
	DefaultAction          *string `json:"DefaultAction"`
	LogLevel               *int32  `json:"LogLevel"`
	ConnectedDefaultAction *string `json:"ConnectedDefaultAction"`
}

func parseSettingsChange(data string) (settingsChange, error) {
	if len(data) > maxSettingsChangeBytes {
		return settingsChange{}, fmt.Errorf("settings change is longer than %d bytes", maxSettingsChangeBytes)
	}
	if err := rejectRepeatedKeys([]byte(data)); err != nil {
		return settingsChange{}, err
	}
	change, err := decodeSettingsChange([]byte(data))
	if err != nil {
		return settingsChange{}, err
	}
	return change, change.validate()
}

func decodeSettingsChange(data []byte) (settingsChange, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var change settingsChange
	if err := decoder.Decode(&change); err != nil {
		return settingsChange{}, fmt.Errorf("settings change is not valid: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return settingsChange{}, errors.New("settings change has data after the object")
	}
	return change, nil
}

func rejectRepeatedKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return errors.New("settings change is not a JSON object")
	}
	seen := make(map[string]bool)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("settings change is not valid: %w", err)
		}
		name, _ := key.(string)
		if seen[name] {
			return fmt.Errorf("settings change repeats %q", name)
		}
		seen[name] = true
		var skipped json.RawMessage
		if err := decoder.Decode(&skipped); err != nil {
			return fmt.Errorf("settings change is not valid: %w", err)
		}
	}
	return nil
}

func (change settingsChange) validate() error {
	switch {
	case change.DefaultAction == nil && change.LogLevel == nil && change.ConnectedDefaultAction == nil:
		return errors.New("settings change is empty")
	case change.DefaultAction != nil && !settableActions[*change.DefaultAction]:
		return fmt.Errorf("unknown default action %q", *change.DefaultAction)
	case change.ConnectedDefaultAction != nil && !settableActions[*change.ConnectedDefaultAction]:
		return fmt.Errorf("unknown connected default action %q", *change.ConnectedDefaultAction)
	case change.LogLevel != nil && (*change.LogLevel < log.DEBUG || *change.LogLevel > log.ERROR):
		return fmt.Errorf("log level %d is not between %d and %d", *change.LogLevel, log.DEBUG, log.ERROR)
	}
	return nil
}

func (change settingsChange) savedFields() map[string]any {
	fields := make(map[string]any)
	if change.DefaultAction != nil {
		fields["DefaultAction"] = *change.DefaultAction
	}
	if change.LogLevel != nil {
		fields["LogLevel"] = *change.LogLevel
	}
	return fields
}
