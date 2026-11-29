// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"errors"
	"testing"
)

func TestExecBinarySkipsLaunchWrappers(t *testing.T) {
	tests := map[string]string{
		"/usr/bin/invoker --type=browser,silica-qt5 -A -- /usr/bin/sailfish-browser %U": "/usr/bin/sailfish-browser",
		"/usr/bin/sailjail -p jolla-clock.desktop /usr/bin/jolla-clock":                 "/usr/bin/jolla-clock",
		"/usr/bin/sailjail -- /usr/bin/jolla-messages":                                  "/usr/bin/jolla-messages",
		"invoker --single-instance --type=silica-qt5 /usr/bin/jolla-settings":           "/usr/bin/jolla-settings",
		"/usr/bin/voicecall-ui": "/usr/bin/voicecall-ui",
	}
	for execLine, want := range tests {
		if got, err := execBinary(execLine); err != nil || got != want {
			t.Errorf("execBinary(%q) = %q, %v; want %q", execLine, got, err, want)
		}
	}
}

func TestExecBinaryRejectsRelativeBinary(t *testing.T) {
	for _, execLine := range []string{"invoker --type=silica-qt5 store-client show", "", "/usr/bin/invoker -A --"} {
		if got, err := execBinary(execLine); !errors.Is(err, errNoAbsoluteBinary) {
			t.Errorf("execBinary(%q) = %q, %v; want errNoAbsoluteBinary", execLine, got, err)
		}
	}
}

func TestAppBinaryReadsOnlyTheDesktopEntryGroup(t *testing.T) {
	f := newSystemFixture(t)
	f.addDesktopFile("jolla-clock", "/usr/bin/sailjail -p jolla-clock.desktop /usr/bin/jolla-clock")

	got, err := f.resolver().desktops.appBinary("jolla-clock")

	if err != nil || got != "/usr/bin/jolla-clock" {
		t.Fatalf("appBinary() = %q, %v; want /usr/bin/jolla-clock", got, err)
	}
}
