// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"sailsnitch/agent/internal/prompt"
)

func storeIn(t *testing.T) (*Store, *int) {
	t.Helper()
	changes := 0
	path := filepath.Join(t.TempDir(), "sailsnitch-agent", "settings.json")
	return NewStore(path, func() { changes++ }), &changes
}

func TestMissingFileGivesStandardSettings(t *testing.T) {
	store, _ := storeIn(t)

	if err := store.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(store.Current(), Standard) {
		t.Errorf("settings = %+v, want %+v", store.Current(), Standard)
	}
}

func TestSavedSettingsAreLoadedByTheNextAgent(t *testing.T) {
	store, changes := storeIn(t)
	defaults := prompt.Defaults{Action: prompt.Allow, Duration: "15m", Target: prompt.TargetHost, AlsoMatch: []prompt.Field{prompt.FieldPort}}

	mustSucceed(t, store.SetPromptDefaults(defaults))
	mustSucceed(t, store.SetPromptTimeout(90*time.Second))
	mustSucceed(t, store.SetQuietPeriod(0))

	next := NewStore(store.path, func() {})
	mustSucceed(t, next.Load())
	want := Settings{Prompt: defaults, PromptTimeout: 90 * time.Second, QuietPeriod: 0}
	if !reflect.DeepEqual(next.Current(), want) {
		t.Errorf("loaded %+v, want %+v", next.Current(), want)
	}
	if *changes != 3 {
		t.Errorf("announced %d changes, want 3", *changes)
	}
}

func TestSettingsFileIsPrivate(t *testing.T) {
	store, _ := storeIn(t)
	mustSucceed(t, store.SetPromptTimeout(60*time.Second))

	info, err := os.Stat(store.path)
	mustSucceed(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v, want 0600", info.Mode().Perm())
	}
	directory, err := os.Stat(filepath.Dir(store.path))
	mustSucceed(t, err)
	if directory.Mode().Perm() != 0o700 {
		t.Errorf("directory mode = %v, want 0700", directory.Mode().Perm())
	}
}

func TestInvalidChangesKeepTheSettings(t *testing.T) {
	store, changes := storeIn(t)
	mustSucceed(t, store.SetPromptTimeout(60*time.Second))
	saved, err := os.ReadFile(store.path)
	mustSucceed(t, err)

	refused := map[string]error{
		"timeout above the limit": store.SetPromptTimeout(101 * time.Second),
		"timeout of zero":         store.SetPromptTimeout(0),
		"quiet period too long":   store.SetQuietPeriod(301 * time.Second),
		"process target default":  store.SetPromptDefaults(prompt.Defaults{Action: prompt.Deny, Duration: prompt.Always, Target: prompt.TargetProcess}),
	}
	for name, err := range refused {
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}

	if store.PromptTimeout() != 60*time.Second || !reflect.DeepEqual(store.PromptDefaults(), prompt.StandardDefaults) {
		t.Errorf("settings changed to %+v", store.Current())
	}
	onDisk, err := os.ReadFile(store.path)
	mustSucceed(t, err)
	if string(onDisk) != string(saved) {
		t.Error("a refused change reached the file")
	}
	if *changes != 1 {
		t.Errorf("announced %d changes, want only the accepted one", *changes)
	}
}

func TestBrokenFileIsReported(t *testing.T) {
	store, _ := storeIn(t)
	mustSucceed(t, os.MkdirAll(filepath.Dir(store.path), 0o700))
	mustSucceed(t, os.WriteFile(store.path, []byte(`{"promptTimeoutSeconds": 500}`), 0o600))

	if err := store.Load(); err == nil {
		t.Fatal("Load accepted a file with an unknown layout and timeout")
	}
	if !reflect.DeepEqual(store.Current(), Standard) {
		t.Errorf("settings = %+v after a broken file, want the standard settings", store.Current())
	}
}

func TestDecodePromptDefaultsChecksTheApp(t *testing.T) {
	defaults, err := DecodePromptDefaults([]byte(`{"action":"reject","duration":"always","target":"dest.ip","alsoMatch":["dest.port"]}`))
	mustSucceed(t, err)
	want := prompt.Defaults{Action: prompt.Reject, Duration: prompt.Always, Target: prompt.TargetIP, AlsoMatch: []prompt.Field{prompt.FieldPort}}
	if !reflect.DeepEqual(defaults, want) {
		t.Errorf("decoded %+v, want %+v", defaults, want)
	}

	for _, raw := range []string{
		`{"action":"allow","duration":"always","target":"process.id","alsoMatch":[]}`,
		`{"action":"allow","duration":"once","target":"app","alsoMatch":[],"domain":"jolla.com"}`,
		`{"action":"allow","duration":"once","target":"app","alsoMatch":["process.id"]}`,
	} {
		if _, err := DecodePromptDefaults([]byte(raw)); err == nil {
			t.Errorf("DecodePromptDefaults(%s) accepted", raw)
		}
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
