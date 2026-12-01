// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const savedConfig = `{
  "DefaultAction": "deny",
  "LogLevel": 1,
  "Rules": {"Path": "/etc/sailsnitch/rules", "EnableChecksums": false},
  "FwOptions": {"QueueNum": 0, "QueueBypass": true},
  "UnknownUpstreamKey": [1, 2]
}`

func writeConfig(t *testing.T, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func readDocument(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("saved configuration is not JSON: %v", err)
	}
	return document
}

func TestSaveFieldsChangesOnlyGivenKeys(t *testing.T) {
	path := writeConfig(t, savedConfig, 0o600)

	returned, err := SaveFields(path, map[string]any{"LogLevel": int32(3), "InterceptionDisabled": true})
	if err != nil {
		t.Fatalf("SaveFields: %v", err)
	}

	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != string(returned) {
		t.Error("returned content differs from the file")
	}
	got := readDocument(t, onDisk)
	want := readDocument(t, []byte(savedConfig))
	want["LogLevel"] = 3.0
	want["InterceptionDisabled"] = true
	if !reflect.DeepEqual(got, want) {
		t.Errorf("saved configuration = %v, want %v", got, want)
	}
}

func TestSaveFieldsKeepsFileMode(t *testing.T) {
	path := writeConfig(t, savedConfig, 0o640)

	if _, err := SaveFields(path, map[string]any{"DefaultAction": "allow"}); err != nil {
		t.Fatalf("SaveFields: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v, want 0640", info.Mode().Perm())
	}
}

func TestSaveFieldsLeavesBrokenFileAlone(t *testing.T) {
	const broken = `{"LogLevel": 1,`
	path := writeConfig(t, broken, 0o600)

	if _, err := SaveFields(path, map[string]any{"LogLevel": int32(2)}); err == nil {
		t.Fatal("SaveFields succeeded on a broken file")
	}

	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != broken {
		t.Errorf("file changed to %q", onDisk)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries, want only the configuration", len(entries))
	}
}

func TestSaveFieldsRefusesValueOfWrongType(t *testing.T) {
	path := writeConfig(t, savedConfig, 0o600)

	if _, err := SaveFields(path, map[string]any{"LogLevel": "verbose"}); err == nil {
		t.Fatal("SaveFields accepted a value the daemon cannot parse")
	}
}
