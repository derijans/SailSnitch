// SPDX-License-Identifier: GPL-3.0-or-later

package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDisplayNames(t *testing.T) {
	dir := t.TempDir()
	content := "[Desktop Entry]\nType=Application\nName=Browser\nName[fi]=Selain\n[X-Sailjail]\nName=wrong\n"
	if err := os.WriteFile(filepath.Join(dir, "sailfish-browser.desktop"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	names := Names{dir: dir}

	tests := map[string]string{
		"app:sailfish-browser": "Browser",
		"app:jolla-clock":      "jolla-clock",
		"app:../../etc/passwd": "../../etc/passwd",
		"unit:connman.service": "connman.service",
		"exe:/usr/bin/curl":    "curl",
		"unknown:":             "unknown:",
	}
	for identity, want := range tests {
		if got := names.DisplayName(identity); got != want {
			t.Errorf("DisplayName(%q) = %q, want %q", identity, got, want)
		}
	}
}
