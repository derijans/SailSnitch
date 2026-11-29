// SPDX-License-Identifier: GPL-3.0-or-later

package rule

import (
	"testing"

	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/procmon/sailfish"
)

func TestAppIdentityOperandMatchesOnlyTheSameKind(t *testing.T) {
	operator, err := NewOperator(Simple, true, OpAppIdentity, "app:sailfish-browser", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := operator.Compile(); err != nil {
		t.Fatal(err)
	}
	browser := &conman.Connection{Identity: sailfish.Identity{Kind: sailfish.SandboxedApp, Name: "sailfish-browser"}}
	unverifiedNamesake := &conman.Connection{Identity: sailfish.Identity{Kind: sailfish.UserProcess, Name: "sailfish-browser"}}

	if !operator.Match(browser, false) {
		t.Error("app.identity rule does not match the verified Browser")
	}
	if operator.Match(unverifiedNamesake, false) {
		t.Error("app.identity rule for the Browser matches an unverified process")
	}
}
