// SPDX-License-Identifier: GPL-3.0-or-later

package firewall

import (
	"reflect"
	"testing"
)

const fakeBackendName = "fake"

type fakeBackend struct {
	Firewall
	running bool
	calls   []string
}

func (f *fakeBackend) Init(uint16, string, string, bool) {
	f.running = true
	f.calls = append(f.calls, "enable")
}

func (f *fakeBackend) Stop()                    { f.running = false }
func (f *fakeBackend) Name() string             { return fakeBackendName }
func (f *fakeBackend) IsRunning() bool          { return f.running }
func (f *fakeBackend) EnableInterception()      { f.calls = append(f.calls, "enable") }
func (f *fakeBackend) DisableInterception(bool) { f.calls = append(f.calls, "disable") }

func useFakeBackend(t *testing.T) *fakeBackend {
	t.Helper()
	backend := &fakeBackend{}
	backendConstructors[fakeBackendName] = func() (Firewall, error) { return backend, nil }
	t.Cleanup(func() {
		delete(backendConstructors, fakeBackendName)
		fw = nil
		interception.off = false
	})
	return backend
}

func initFake(t *testing.T) {
	t.Helper()
	if err := Init(fakeBackendName, "system-fw.json", "10s", true, 0); err != nil {
		t.Fatalf("Init: %v", err)
	}
}

func TestInterceptionSwitchedOffBeforeStartStaysOff(t *testing.T) {
	backend := useFakeBackend(t)

	KeepInterception(false)
	initFake(t)

	if want := []string{"enable", "disable"}; !reflect.DeepEqual(backend.calls, want) {
		t.Errorf("backend calls = %v, want %v", backend.calls, want)
	}
	if IsIntercepting() {
		t.Error("IsIntercepting() = true after start with interception off")
	}
}

func TestInterceptionOffSurvivesReload(t *testing.T) {
	backend := useFakeBackend(t)
	initFake(t)
	KeepInterception(false)
	backend.calls = nil

	if err := Reload(fakeBackendName, "system-fw.json", "10s", true, 0); err != nil {
		t.Fatalf("Reload: %v", err)
	}

	if want := []string{"enable", "disable"}; !reflect.DeepEqual(backend.calls, want) {
		t.Errorf("backend calls after reload = %v, want %v", backend.calls, want)
	}
}

func TestKeepInterceptionSwitchesOnlyOnChange(t *testing.T) {
	backend := useFakeBackend(t)
	initFake(t)
	backend.calls = nil

	KeepInterception(true)
	KeepInterception(false)
	KeepInterception(false)
	KeepInterception(true)

	if want := []string{"disable", "enable"}; !reflect.DeepEqual(backend.calls, want) {
		t.Errorf("backend calls = %v, want %v", backend.calls, want)
	}
	if !IsIntercepting() {
		t.Error("IsIntercepting() = false after switching on")
	}
}
