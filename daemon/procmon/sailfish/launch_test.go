// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"errors"
	"testing"
)

func TestLaunchClaimsAfterEndOfOptionsAreIgnored(t *testing.T) {
	arguments := []string{firejailBinary, desktopWhitelistPrefix + "jolla-clock.desktop", endOfOptions,
		"/usr/bin/jolla-clock", desktopWhitelistPrefix + "sailfish-browser.desktop"}

	launch, err := parseSandboxLaunch(arguments)

	if err != nil || launch.desktopID != "jolla-clock" {
		t.Fatalf("parseSandboxLaunch() = %q, %v; want jolla-clock", launch.desktopID, err)
	}
}

func TestLaunchRejectsUnclearDesktopClaims(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		want      error
	}{
		{"no claim", []string{firejailBinary, "--quiet"}, errNoDesktopClaim},
		{"two claims", []string{firejailBinary, desktopWhitelistPrefix + "a.desktop", desktopWhitelistPrefix + "b.desktop"}, errSeveralDesktopClaims},
		{"path traversal", []string{firejailBinary, desktopWhitelistPrefix + "../../../tmp/fake.desktop"}, errInvalidDesktopFileID},
		{"empty id", []string{firejailBinary, desktopWhitelistPrefix + ".desktop"}, errInvalidDesktopFileID},
		{"empty command line", nil, errEmptyFirejailCommand},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseSandboxLaunch(test.arguments); !errors.Is(err, test.want) {
				t.Fatalf("parseSandboxLaunch() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestLaunchProfilesAreNotPermissions(t *testing.T) {
	arguments := sailjailArguments("org.sailfishos", "browser", "sailfish-browser", []string{"Internet"})

	launch, err := parseSandboxLaunch(arguments)

	if err != nil || len(launch.permissions) != 1 || launch.permissions[0] != "Internet" {
		t.Fatalf("permissions = %v, %v; want only Internet", launch.permissions, err)
	}
}
