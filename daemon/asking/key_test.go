// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import "testing"

func TestKeySeparatesAppsAndFallsBackToTheIP(t *testing.T) {
	withHost := connectionOf(curl, "example.net", 443)
	withoutHost := connectionOf(curl, "", 443)
	otherApp := connectionOf(browser, "example.net", 443)

	if got := KeyOf(withoutHost).Destination; got != "192.0.2.1" {
		t.Errorf("destination without a host = %q, want the IP", got)
	}
	if KeyOf(withHost) == KeyOf(otherApp) {
		t.Error("two apps to the same destination share one question")
	}
	if got := KeyOf(withHost).App; got != "exe:/usr/bin/curl" {
		t.Errorf("app = %q, want the identity key", got)
	}
}
