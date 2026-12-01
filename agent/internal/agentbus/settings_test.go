// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/settings"
)

func settingsService(t *testing.T, link *daemonlink.Link) *Service {
	t.Helper()
	mirror := daemonsettings.NewMirror(link, func() {})
	mirror.Update(&protocol.ClientConfig{Config: `{"DefaultAction":"deny"}`, LogLevel: 1, IsFirewallRunning: true})
	store := settings.NewStore(filepath.Join(t.TempDir(), "settings.json"), func() {})
	return &Service{settings: store, daemonSettings: mirror}
}

func TestSettingsListsAgentAndDaemonValues(t *testing.T) {
	var received []*protocol.Notification
	service := settingsService(t, linkWithDaemonReplying(protocol.NotificationReplyCode_OK, &received))

	encoded, busErr := service.Settings()
	if busErr != nil {
		t.Fatal(busErr)
	}

	var listed settingsJSON
	if err := json.Unmarshal([]byte(encoded), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Prompt.Action != "deny" || listed.Prompt.Target != "app" || listed.PromptTimeoutSeconds != 30 || listed.QuietPeriodSeconds != 30 {
		t.Errorf("agent settings = %+v", listed)
	}
	if listed.Limits.PromptTimeoutMaxSeconds != 100 || listed.Limits.QuietPeriodMaxSeconds != 300 {
		t.Errorf("limits = %+v", listed.Limits)
	}
	wantDaemon := daemonJSON{Connected: true, Known: true, DefaultAction: "deny", LogLevel: "info", Intercepting: true}
	if listed.Daemon != wantDaemon {
		t.Errorf("daemon = %+v, want %+v", listed.Daemon, wantDaemon)
	}
}

func TestNewPromptDefaultActionReachesTheConnectedDaemon(t *testing.T) {
	var received []*protocol.Notification
	service := settingsService(t, linkWithDaemonReplying(protocol.NotificationReplyCode_OK, &received))

	if err := service.SetPromptDefaults(`{"action":"deny","duration":"always","target":"dest.host","alsoMatch":[]}`); err != nil {
		t.Fatal(err)
	}
	sentForSameAction := len(received)
	if err := service.SetPromptDefaults(`{"action":"allow","duration":"once","target":"app","alsoMatch":["dest.port"]}`); err != nil {
		t.Fatal(err)
	}

	if sentForSameAction != 0 {
		t.Errorf("an unchanged action sent %d notifications", sentForSameAction)
	}
	if len(received) != 1 || received[0].GetData() != `{"ConnectedDefaultAction":"allow"}` {
		t.Errorf("sent %v, want one ConnectedDefaultAction allow change", received)
	}
	want := prompt.Defaults{Action: prompt.Allow, Duration: prompt.Once, Target: prompt.TargetApp, AlsoMatch: []prompt.Field{prompt.FieldPort}}
	if got := service.settings.PromptDefaults(); got.Action != want.Action || got.Target != want.Target || len(got.AlsoMatch) != 1 {
		t.Errorf("saved defaults = %+v, want %+v", got, want)
	}
}

func TestSettingErrorsAreNamed(t *testing.T) {
	var received []*protocol.Notification
	refusing := settingsService(t, linkWithDaemonReplying(protocol.NotificationReplyCode_ERROR, &received))
	unconnected := settingsService(t, daemonlink.New(testReplyTimeout, func() {}))

	expectBusError(t, refusing.SetPromptDefaults(`{"action":"allow","duration":"always","target":"process.id","alsoMatch":[]}`), "InvalidSetting")
	expectBusError(t, refusing.SetPromptTimeout(120), "InvalidSetting")
	expectBusError(t, refusing.SetQuietPeriod(301), "InvalidSetting")
	expectBusError(t, refusing.SetLogLevel("trace"), "InvalidSetting")
	expectBusError(t, refusing.SetDefaultAction("accept"), "InvalidSetting")
	expectBusError(t, refusing.SetDefaultAction("allow"), "SettingRejected")
	expectBusError(t, unconnected.SetInterception(false), "DaemonUnavailable")
	if len(received) != 1 {
		t.Errorf("daemon received %d changes, want only the valid default action", len(received))
	}
}
