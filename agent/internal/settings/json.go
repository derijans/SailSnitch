// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"encoding/json"
	"fmt"
	"time"

	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/strictjson"
)

const maxSettingsJSONBytes = 4096

// PromptJSON is the JSON form of the prompt defaults, on the bus and on disk.
type PromptJSON struct {
	Action    string   `json:"action"`
	Duration  string   `json:"duration"`
	Target    string   `json:"target"`
	AlsoMatch []string `json:"alsoMatch"`
}

type fileJSON struct {
	Prompt               PromptJSON `json:"prompt"`
	PromptTimeoutSeconds uint32     `json:"promptTimeoutSeconds"`
	QuietPeriodSeconds   uint32     `json:"quietPeriodSeconds"`
}

// NewPromptJSON converts prompt defaults to their JSON form.
func NewPromptJSON(defaults prompt.Defaults) PromptJSON {
	alsoMatch := make([]string, 0, len(defaults.AlsoMatch))
	for _, field := range defaults.AlsoMatch {
		alsoMatch = append(alsoMatch, string(field))
	}
	return PromptJSON{
		Action:    string(defaults.Action),
		Duration:  string(defaults.Duration),
		Target:    string(defaults.Target),
		AlsoMatch: alsoMatch,
	}
}

func (p PromptJSON) defaults() prompt.Defaults {
	return prompt.Defaults{
		Action:    prompt.Action(p.Action),
		Duration:  prompt.Duration(p.Duration),
		Target:    prompt.Target(p.Target),
		AlsoMatch: prompt.Fields(p.AlsoMatch),
	}
}

// DecodePromptDefaults reads and validates prompt defaults sent by the app.
func DecodePromptDefaults(raw []byte) (prompt.Defaults, error) {
	var decoded PromptJSON
	if err := strictjson.Decode(raw, maxSettingsJSONBytes, &decoded); err != nil {
		return prompt.Defaults{}, fmt.Errorf("%w: prompt defaults: %w", ErrInvalid, err)
	}
	defaults := decoded.defaults()
	if err := defaults.Validate(); err != nil {
		return prompt.Defaults{}, fmt.Errorf("%w: prompt defaults: %w", ErrInvalid, err)
	}
	return defaults, nil
}

// Seconds converts a whole number of seconds from the bus or the file.
func Seconds(seconds uint32) time.Duration {
	return time.Duration(seconds) * time.Second
}

// WholeSeconds converts a setting duration for the bus or the file.
func WholeSeconds(duration time.Duration) uint32 {
	return uint32(duration / time.Second)
}

func encodeFile(settings Settings) ([]byte, error) {
	return json.MarshalIndent(fileJSON{
		Prompt:               NewPromptJSON(settings.Prompt),
		PromptTimeoutSeconds: WholeSeconds(settings.PromptTimeout),
		QuietPeriodSeconds:   WholeSeconds(settings.QuietPeriod),
	}, "", "  ")
}

func decodeFile(raw []byte) (Settings, error) {
	var decoded fileJSON
	if err := strictjson.Decode(raw, maxSettingsJSONBytes, &decoded); err != nil {
		return Settings{}, err
	}
	settings := Settings{
		Prompt:        decoded.Prompt.defaults(),
		PromptTimeout: Seconds(decoded.PromptTimeoutSeconds),
		QuietPeriod:   Seconds(decoded.QuietPeriodSeconds),
	}
	return settings, settings.Validate()
}
