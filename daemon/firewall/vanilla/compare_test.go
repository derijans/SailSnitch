// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"reflect"
	"testing"
)

func TestDifferencesListsChangedMissingAndAddedChains(t *testing.T) {
	saved := Tables{Chains: map[ChainKey]ChainState{
		{"filter", "INPUT"}:          {Policy: "DROP", Rules: 1},
		{"filter", "OUTPUT"}:         {Policy: "ACCEPT", Rules: 1},
		{"filter", "connman-INPUT"}:  {Policy: "-", Rules: 14},
		{"filter", "connman-OUTPUT"}: {Policy: "-", Rules: 3},
	}}
	live := Tables{Chains: map[ChainKey]ChainState{
		{"filter", "INPUT"}:         {Policy: "ACCEPT", Rules: 1},
		{"filter", "OUTPUT"}:        {Policy: "ACCEPT", Rules: 1},
		{"filter", "connman-INPUT"}: {Policy: "-", Rules: 16},
		{"mangle", "custom"}:        {Policy: "-", Rules: 2},
	}}

	want := []ChainDifference{
		{Key: ChainKey{"filter", "INPUT"}, Saved: &ChainState{"DROP", 1}, Live: &ChainState{"ACCEPT", 1}},
		{Key: ChainKey{"filter", "connman-INPUT"}, Saved: &ChainState{"-", 14}, Live: &ChainState{"-", 16}},
		{Key: ChainKey{"filter", "connman-OUTPUT"}, Saved: &ChainState{"-", 3}},
		{Key: ChainKey{"mangle", "custom"}, Live: &ChainState{"-", 2}},
	}
	if got := Differences(saved, live); !reflect.DeepEqual(got, want) {
		t.Errorf("Differences = %+v, want %+v", got, want)
	}
}

func TestDifferencesIsEmptyForEqualTables(t *testing.T) {
	tables := Tables{Chains: map[ChainKey]ChainState{{"filter", "INPUT"}: {Policy: "DROP", Rules: 1}}}
	if got := Differences(tables, tables); len(got) != 0 {
		t.Errorf("Differences = %+v, want none", got)
	}
}
