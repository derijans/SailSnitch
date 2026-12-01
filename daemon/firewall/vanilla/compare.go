// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"cmp"
	"slices"
)

// ChainDifference is a chain whose policy or rule count differs between the
// backup and the live firewall. A nil side means the chain is missing there.
type ChainDifference struct {
	Key   ChainKey
	Saved *ChainState
	Live  *ChainState
}

// Differences lists the chains that differ, ordered by table and chain.
func Differences(saved, live Tables) []ChainDifference {
	var differences []ChainDifference
	for _, key := range chainKeysOf(saved, live) {
		savedState, inSaved := saved.Chains[key]
		liveState, inLive := live.Chains[key]
		if inSaved && inLive && savedState == liveState {
			continue
		}
		differences = append(differences, ChainDifference{
			Key:   key,
			Saved: presentState(savedState, inSaved),
			Live:  presentState(liveState, inLive),
		})
	}
	return differences
}

func chainKeysOf(saved, live Tables) []ChainKey {
	keys := make([]ChainKey, 0, len(saved.Chains)+len(live.Chains))
	for key := range saved.Chains {
		keys = append(keys, key)
	}
	for key := range live.Chains {
		if _, inSaved := saved.Chains[key]; !inSaved {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b ChainKey) int {
		return cmp.Or(cmp.Compare(a.Table, b.Table), cmp.Compare(a.Chain, b.Chain))
	})
	return keys
}

func presentState(state ChainState, present bool) *ChainState {
	if !present {
		return nil
	}
	return &state
}
