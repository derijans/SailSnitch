// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"encoding/json"
	"regexp"
	"time"
)

var hardwareAddressPattern = regexp.MustCompile(`(?i)[0-9a-f]{12}|[0-9a-f]{2}([:._-][0-9a-f]{2}){5}`)

type statusReport struct {
	Backup            *backupReport  `json:"backup"`
	Intercepting      bool           `json:"intercepting"`
	SailSnitchEntries int            `json:"sailSnitchEntries"`
	Families          []familyReport `json:"families"`
}

type backupReport struct {
	SavedUTC  string `json:"savedUtc"`
	OSVersion string `json:"osVersion"`
}

type familyReport struct {
	Family      string             `json:"family"`
	Live        totalsReport       `json:"live"`
	Saved       *totalsReport      `json:"saved"`
	Differences []differenceReport `json:"differences"`
}

type totalsReport struct {
	Chains int `json:"chains"`
	Rules  int `json:"rules"`
}

type differenceReport struct {
	Table      string       `json:"table"`
	Chain      string       `json:"chain"`
	NameHidden bool         `json:"nameHidden"`
	Saved      *chainReport `json:"saved"`
	Live       *chainReport `json:"live"`
}

type chainReport struct {
	Policy string `json:"policy,omitempty"`
	Rules  int    `json:"rules"`
}

// ReportJSON encodes the status for the UI: chain names, policies and rule
// counts only. A chain name that may hold a hardware address is left out.
func ReportJSON(status Status, intercepting bool) ([]byte, error) {
	report := statusReport{
		Intercepting:      intercepting,
		SailSnitchEntries: status.OwnEntries,
		Families:          make([]familyReport, 0, len(status.Families)),
	}
	if status.Origin != nil {
		report.Backup = &backupReport{
			SavedUTC:  status.Origin.SavedAt.Format(time.RFC3339),
			OSVersion: status.Origin.OSVersion,
		}
	}
	for _, family := range status.Families {
		report.Families = append(report.Families, newFamilyReport(family))
	}
	return json.Marshal(report)
}

func newFamilyReport(family FamilyStatus) familyReport {
	report := familyReport{
		Family:      family.Name,
		Live:        totalsOf(family.Live),
		Differences: make([]differenceReport, 0, len(family.Differences)),
	}
	if family.Saved != nil {
		saved := totalsOf(*family.Saved)
		report.Saved = &saved
	}
	for _, difference := range family.Differences {
		report.Differences = append(report.Differences, newDifferenceReport(difference))
	}
	return report
}

func totalsOf(tables Tables) totalsReport {
	return totalsReport{Chains: len(tables.Chains), Rules: tables.RuleCount()}
}

func newDifferenceReport(difference ChainDifference) differenceReport {
	nameHidden := hardwareAddressPattern.MatchString(difference.Key.Chain)
	report := differenceReport{
		Table:      difference.Key.Table,
		NameHidden: nameHidden,
		Saved:      newChainReport(difference.Saved),
		Live:       newChainReport(difference.Live),
	}
	if !nameHidden {
		report.Chain = difference.Key.Chain
	}
	return report
}

func newChainReport(state *ChainState) *chainReport {
	if state == nil {
		return nil
	}
	report := &chainReport{Rules: state.Rules}
	if state.Policy != userChainPolicy {
		report.Policy = state.Policy
	}
	return report
}
