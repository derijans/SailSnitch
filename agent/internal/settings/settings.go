// SPDX-License-Identifier: GPL-3.0-or-later

// Package settings keeps the agent settings the user changes in the app:
// the prompt defaults, the prompt timeout, and the quiet period.
package settings

import (
	"errors"
	"fmt"
	"time"

	"sailsnitch/agent/internal/prompt"
)

// Limits of the timing settings. The daemon waits 120 s for an answer, so
// the prompt must time out before the daemon gives up on the question.
const (
	MinPromptTimeout = 1 * time.Second
	MaxPromptTimeout = 100 * time.Second
	MaxQuietPeriod   = 300 * time.Second
)

// ErrInvalid is returned for a setting value outside its limits.
var ErrInvalid = errors.New("invalid setting")

// Settings is one complete set of agent settings.
type Settings struct {
	Prompt        prompt.Defaults
	PromptTimeout time.Duration
	QuietPeriod   time.Duration
}

// Standard is used until the user changes a setting.
var Standard = Settings{
	Prompt:        prompt.StandardDefaults,
	PromptTimeout: 30 * time.Second,
	QuietPeriod:   30 * time.Second,
}

// Validate checks every setting.
func (s Settings) Validate() error {
	if err := s.Prompt.Validate(); err != nil {
		return fmt.Errorf("%w: prompt defaults: %w", ErrInvalid, err)
	}
	if s.PromptTimeout < MinPromptTimeout || s.PromptTimeout > MaxPromptTimeout {
		return fmt.Errorf("%w: prompt timeout %v is not between %v and %v", ErrInvalid, s.PromptTimeout, MinPromptTimeout, MaxPromptTimeout)
	}
	if s.QuietPeriod < 0 || s.QuietPeriod > MaxQuietPeriod {
		return fmt.Errorf("%w: quiet period %v is not between 0 and %v", ErrInvalid, s.QuietPeriod, MaxQuietPeriod)
	}
	return nil
}
