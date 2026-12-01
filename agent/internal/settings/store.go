// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"sailsnitch/agent/internal/prompt"
)

const directoryMode = 0o700

// Store holds the current settings and saves every change to its file.
type Store struct {
	path    string
	changed func()

	mu      sync.Mutex
	current Settings
}

// NewStore returns a store with the standard settings that saves to path.
// changed is called after every saved change.
func NewStore(path string, changed func()) *Store {
	return &Store{path: path, changed: changed, current: Standard}
}

// Load reads the settings file. A missing file keeps the standard settings.
func (s *Store) Load() error {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	loaded, err := decodeFile(raw)
	if err != nil {
		return fmt.Errorf("settings file %s: %w", s.path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = loaded
	return nil
}

// Current returns all settings.
func (s *Store) Current() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current
}

// PromptDefaults returns the answer the prompt starts from.
func (s *Store) PromptDefaults() prompt.Defaults {
	return s.Current().Prompt
}

// PromptTimeout returns how long a prompt waits for the user.
func (s *Store) PromptTimeout() time.Duration {
	return s.Current().PromptTimeout
}

// QuietPeriod returns how long an unanswered question is not asked again.
func (s *Store) QuietPeriod() time.Duration {
	return s.Current().QuietPeriod
}

// SetPromptDefaults saves new prompt defaults.
func (s *Store) SetPromptDefaults(defaults prompt.Defaults) error {
	return s.change(func(settings *Settings) { settings.Prompt = defaults })
}

// SetPromptTimeout saves a new prompt timeout.
func (s *Store) SetPromptTimeout(timeout time.Duration) error {
	return s.change(func(settings *Settings) { settings.PromptTimeout = timeout })
}

// SetQuietPeriod saves a new quiet period. Zero switches it off.
func (s *Store) SetQuietPeriod(period time.Duration) error {
	return s.change(func(settings *Settings) { settings.QuietPeriod = period })
}

func (s *Store) change(apply func(*Settings)) error {
	if err := s.saveChanged(apply); err != nil {
		return err
	}
	s.changed()
	return nil
}

func (s *Store) saveChanged(apply func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := s.current
	apply(&changed)
	if err := changed.Validate(); err != nil {
		return err
	}
	if err := s.save(changed); err != nil {
		return err
	}
	s.current = changed
	return nil
}

func (s *Store) save(settings Settings) error {
	encoded, err := encodeFile(settings)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), directoryMode); err != nil {
		return err
	}
	return replaceFile(s.path, encoded)
}
