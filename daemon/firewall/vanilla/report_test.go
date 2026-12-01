// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestReportJSONCarriesCountsAndNoRuleText(t *testing.T) {
	saved, _ := ParseDump([]byte(vanillaDump), queueZero)
	live, _ := ParseDump([]byte(strings.Replace(vanillaDump, ":INPUT DROP", ":INPUT ACCEPT", 1)), queueZero)
	status := Status{
		Origin:   &Origin{SavedAt: time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC), OSVersion: "5.2.0.22"},
		Families: []FamilyStatus{{Name: "ipv4", Live: live, Saved: &saved, Differences: Differences(saved, live)}},
	}

	encoded, err := ReportJSON(status, false)
	if err != nil {
		t.Fatalf("ReportJSON: %v", err)
	}
	want := `{"backup":{"savedUtc":"2026-12-01T09:30:00Z","osVersion":"5.2.0.22"},"intercepting":false,` +
		`"sailSnitchEntries":0,"families":[{"family":"ipv4","live":{"chains":7,"rules":5},"saved":{"chains":7,"rules":5},` +
		`"differences":[{"table":"filter","chain":"INPUT","nameHidden":false,"saved":{"policy":"DROP","rules":1},"live":{"policy":"ACCEPT","rules":1}}]}]}`
	if string(encoded) != want {
		t.Errorf("ReportJSON =\n%s\nwant\n%s", encoded, want)
	}
	for _, ruleText := range []string{"conntrack", "lo", "ESTABLISHED"} {
		if strings.Contains(string(encoded), `"`+ruleText) {
			t.Errorf("report holds rule text %q", ruleText)
		}
	}
}

func TestReportJSONHidesChainNamesThatMayHoldAHardwareAddress(t *testing.T) {
	names := map[string]bool{
		"connman-INPUT":        false,
		"fw-0a1b2c3d4e5f":      true,
		"in-0A:1B:2C:3D:4E:5F": true,
		"chain-2026":           false,
	}
	for name, wantHidden := range names {
		status := Status{Families: []FamilyStatus{{
			Name:        "ipv4",
			Differences: []ChainDifference{{Key: ChainKey{"filter", name}, Live: &ChainState{"-", 1}}},
		}}}
		encoded, err := ReportJSON(status, true)
		if err != nil {
			t.Fatalf("ReportJSON: %v", err)
		}
		var report statusReport
		if err := json.Unmarshal(encoded, &report); err != nil {
			t.Fatal(err)
		}
		difference := report.Families[0].Differences[0]
		if difference.NameHidden != wantHidden || strings.Contains(string(encoded), name) == wantHidden {
			t.Errorf("chain %q: hidden = %v, in report = %v, want hidden %v", name, difference.NameHidden, strings.Contains(string(encoded), name), wantHidden)
		}
	}
}
