// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseSettingsChangeAcceptsPermittedFields(t *testing.T) {
	change, err := parseSettingsChange(`{"DefaultAction":"reject","LogLevel":3,"ConnectedDefaultAction":"allow"}`)
	if err != nil {
		t.Fatalf("parseSettingsChange: %v", err)
	}
	want := map[string]any{"DefaultAction": "reject", "LogLevel": int32(3)}
	if got := change.savedFields(); !reflect.DeepEqual(got, want) {
		t.Errorf("saved fields = %v, want %v", got, want)
	}
	if *change.ConnectedDefaultAction != "allow" {
		t.Errorf("connected default action = %q, want allow", *change.ConnectedDefaultAction)
	}
}

func TestParseSettingsChangeSavesOnlyGivenFields(t *testing.T) {
	change, err := parseSettingsChange(`{"ConnectedDefaultAction":"deny"}`)
	if err != nil {
		t.Fatalf("parseSettingsChange: %v", err)
	}
	if saved := change.savedFields(); len(saved) != 0 {
		t.Errorf("saved fields = %v, want none", saved)
	}
}

func TestParseSettingsChangeRefusesUnsafeInput(t *testing.T) {
	cases := map[string]string{
		"rules path":            `{"Rules":{"Path":"/tmp"}}`,
		"log file":              `{"Server":{"LogFile":"/etc/shadow"}}`,
		"permitted plus other":  `{"LogLevel":1,"ProcMonitorMethod":"proc"}`,
		"repeated key":          `{"LogLevel":1,"LogLevel":4}`,
		"empty object":          `{}`,
		"null fields only":      `{"LogLevel":null}`,
		"unknown action":        `{"DefaultAction":"accept"}`,
		"unknown connected":     `{"ConnectedDefaultAction":""}`,
		"log level below debug": `{"LogLevel":-1}`,
		"log level above error": `{"LogLevel":5}`,
		"data after object":     `{"LogLevel":1}{"LogLevel":2}`,
		"not an object":         `["LogLevel"]`,
		"too long":              `{"LogLevel":1` + strings.Repeat(" ", maxSettingsChangeBytes) + `}`,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseSettingsChange(data); err == nil {
				t.Errorf("parseSettingsChange(%s) succeeded, want an error", data)
			}
		})
	}
}
