// SPDX-License-Identifier: GPL-3.0-or-later

package daemonsettings

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
)

const testReplyTimeout = time.Second

type fakeDaemon struct {
	link     *daemonlink.Link
	refuse   bool
	received []*protocol.Notification
}

func mirrorWithDaemon(t *testing.T) (*Mirror, *fakeDaemon) {
	t.Helper()
	link := daemonlink.New(testReplyTimeout, func() {})
	daemon := &fakeDaemon{link: link}
	link.Connect(daemon.receive)
	mirror := NewMirror(link, func() {})
	mirror.Update(&protocol.ClientConfig{Config: `{"DefaultAction":"deny"}`, LogLevel: uint32(LogInfo), IsFirewallRunning: true})
	return mirror, daemon
}

func (d *fakeDaemon) receive(notification *protocol.Notification) error {
	d.received = append(d.received, notification)
	code := protocol.NotificationReplyCode_OK
	if d.refuse {
		code = protocol.NotificationReplyCode_ERROR
	}
	d.link.Acknowledge(&protocol.NotificationReply{Id: notification.GetId(), Code: code, Data: "refused"})
	return nil
}

func (d *fakeDaemon) lastConfigChange(t *testing.T) map[string]any {
	t.Helper()
	last := d.received[len(d.received)-1]
	if last.GetType() != protocol.Action_CHANGE_CONFIG {
		t.Fatalf("sent %v, want CHANGE_CONFIG", last.GetType())
	}
	var change map[string]any
	if err := json.Unmarshal([]byte(last.GetData()), &change); err != nil {
		t.Fatalf("change data is not JSON: %v", err)
	}
	return change
}

func TestSubscribedConfigurationIsMirrored(t *testing.T) {
	mirror, _ := mirrorWithDaemon(t)

	want := Settings{Known: true, DefaultAction: prompt.Deny, LogLevel: LogInfo, Intercepting: true}
	if got := mirror.Current(); got != want {
		t.Errorf("mirrored %+v, want %+v", got, want)
	}
}

func TestEachChangeSendsOnlyItsOwnKey(t *testing.T) {
	mirror, daemon := mirrorWithDaemon(t)

	if err := mirror.SetDefaultAction(prompt.Reject); err != nil {
		t.Fatal(err)
	}
	if got := daemon.lastConfigChange(t); !reflect.DeepEqual(got, map[string]any{"DefaultAction": "reject"}) {
		t.Errorf("default action change = %v", got)
	}
	if err := mirror.SetLogLevel(LogWarning); err != nil {
		t.Fatal(err)
	}
	if got := daemon.lastConfigChange(t); !reflect.DeepEqual(got, map[string]any{"LogLevel": 3.0}) {
		t.Errorf("log level change = %v", got)
	}
	if err := mirror.SetConnectedDefaultAction(prompt.Allow); err != nil {
		t.Fatal(err)
	}
	if got := daemon.lastConfigChange(t); !reflect.DeepEqual(got, map[string]any{"ConnectedDefaultAction": "allow"}) {
		t.Errorf("connected default action change = %v", got)
	}

	want := Settings{Known: true, DefaultAction: prompt.Reject, LogLevel: LogWarning, Intercepting: true}
	if got := mirror.Current(); got != want {
		t.Errorf("mirrored %+v, want %+v", got, want)
	}
}

func TestInterceptionUsesTheInterceptionActions(t *testing.T) {
	mirror, daemon := mirrorWithDaemon(t)

	if err := mirror.SetInterception(false); err != nil {
		t.Fatal(err)
	}
	offSent := daemon.received[0].GetType()
	offMirrored := mirror.Current().Intercepting
	if err := mirror.SetInterception(true); err != nil {
		t.Fatal(err)
	}

	if offSent != protocol.Action_DISABLE_INTERCEPTION || daemon.received[1].GetType() != protocol.Action_ENABLE_INTERCEPTION {
		t.Errorf("sent %v then %v", offSent, daemon.received[1].GetType())
	}
	if offMirrored || !mirror.Current().Intercepting {
		t.Error("the mirror did not follow the confirmed switches")
	}
}

func TestRefusedChangesKeepTheMirror(t *testing.T) {
	mirror, daemon := mirrorWithDaemon(t)
	daemon.refuse = true
	before := mirror.Current()

	errs := []error{mirror.SetDefaultAction(prompt.Allow), mirror.SetLogLevel(LogDebug), mirror.SetInterception(false)}

	for _, err := range errs {
		if !errors.Is(err, daemonlink.ErrRejected) {
			t.Errorf("refused change returned %v, want ErrRejected", err)
		}
	}
	if mirror.Current() != before {
		t.Errorf("mirror changed to %+v", mirror.Current())
	}
}

func TestInvalidValuesNeverReachTheDaemon(t *testing.T) {
	mirror, daemon := mirrorWithDaemon(t)

	if err := mirror.SetDefaultAction("accept"); !errors.Is(err, ErrInvalid) {
		t.Errorf("SetDefaultAction(accept) = %v", err)
	}
	if err := mirror.SetLogLevel(LogLevel(7)); !errors.Is(err, ErrInvalid) {
		t.Errorf("SetLogLevel(7) = %v", err)
	}
	if len(daemon.received) != 0 {
		t.Errorf("daemon received %v", daemon.received)
	}
}

func TestLogLevelNames(t *testing.T) {
	for name, want := range map[string]LogLevel{"debug": LogDebug, "important": LogImportant, "error": LogError} {
		level, err := ParseLogLevel(name)
		if err != nil || level != want || level.String() != name {
			t.Errorf("ParseLogLevel(%q) = %v, %v", name, level, err)
		}
	}
	if _, err := ParseLogLevel("trace"); !errors.Is(err, ErrInvalid) {
		t.Errorf("ParseLogLevel(trace) = %v", err)
	}
}

func TestSubscribeReplyChangesOnlyTheDefaultAction(t *testing.T) {
	config := &protocol.ClientConfig{Name: "phone", Config: `{"DefaultAction":"allow","LogLevel":1,"Rules":{"Path":"/etc/sailsnitch/rules"}}`}

	reply, err := SubscribeReply(config, prompt.Deny)
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal([]byte(reply.GetConfig()), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"DefaultAction": "deny", "LogLevel": 1.0, "Rules": map[string]any{"Path": "/etc/sailsnitch/rules"}}
	if !reflect.DeepEqual(got, want) || reply.GetName() != "phone" {
		t.Errorf("reply = %v %v, want %v", reply.GetName(), got, want)
	}
	if config.GetConfig() != `{"DefaultAction":"allow","LogLevel":1,"Rules":{"Path":"/etc/sailsnitch/rules"}}` {
		t.Error("the daemon's configuration was changed in place")
	}
}
