// SPDX-License-Identifier: GPL-3.0-or-later

// Package vanilla compares the live iptables state with the vanilla backup
// saved at first install, and restores that backup.
package vanilla

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const maxDumpBytes = 1 << 20

var (
	tableNamePattern = regexp.MustCompile(`^[a-z]{1,16}$`)
	chainNamePattern = regexp.MustCompile(`^[!-~]{1,30}$`)
	builtinPolicies  = map[string]bool{"ACCEPT": true, "DROP": true}
)

const userChainPolicy = "-"

// ChainKey names one chain of one table.
type ChainKey struct {
	Table string
	Chain string
}

// ChainState is what the comparison keeps of a chain: never a rule body.
type ChainState struct {
	Policy string
	Rules  int
}

// Tables is the summary of one iptables-save dump. OwnEntries counts the
// SailSnitch chains and rules in it.
type Tables struct {
	Chains     map[ChainKey]ChainState
	OwnEntries int
}

// RuleCount returns the number of rules in every chain.
func (t Tables) RuleCount() int {
	total := 0
	for _, state := range t.Chains {
		total += state.Rules
	}
	return total
}

type dumpParser struct {
	own    OwnRules
	tables Tables
	table  string
}

// ParseDump summarises an iptables-save or ip6tables-save dump.
func ParseDump(dump []byte, own OwnRules) (Tables, error) {
	if len(dump) > maxDumpBytes {
		return Tables{}, fmt.Errorf("firewall dump is longer than %d bytes", maxDumpBytes)
	}
	parser := &dumpParser{own: own, tables: Tables{Chains: make(map[ChainKey]ChainState)}}
	scanner := bufio.NewScanner(bytes.NewReader(dump))
	scanner.Buffer(make([]byte, 0, 4096), maxDumpBytes)
	for line := 1; scanner.Scan(); line++ {
		if err := parser.parseLine(scanner.Text()); err != nil {
			return Tables{}, fmt.Errorf("firewall dump line %d: %w", line, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return Tables{}, err
	}
	if parser.table != "" {
		return Tables{}, errors.New("firewall dump ends without COMMIT")
	}
	return parser.tables, nil
}

func (p *dumpParser) parseLine(line string) error {
	switch {
	case line == "" || strings.HasPrefix(line, "#"):
		return nil
	case strings.HasPrefix(line, "*"):
		return p.openTable(strings.TrimPrefix(line, "*"))
	case line == "COMMIT":
		return p.commitTable()
	case strings.HasPrefix(line, ":"):
		return p.declareChain(strings.Fields(strings.TrimPrefix(line, ":")))
	case strings.HasPrefix(line, "-A "):
		return p.appendRule(strings.Fields(strings.TrimPrefix(line, "-A ")))
	}
	return errors.New("unknown line")
}

func (p *dumpParser) openTable(name string) error {
	if p.table != "" {
		return errors.New("table opened before COMMIT")
	}
	if !tableNamePattern.MatchString(name) {
		return errors.New("invalid table name")
	}
	p.table = name
	return nil
}

func (p *dumpParser) commitTable() error {
	if p.table == "" {
		return errors.New("COMMIT outside a table")
	}
	p.table = ""
	return nil
}

func (p *dumpParser) declareChain(fields []string) error {
	if p.table == "" {
		return errors.New("chain outside a table")
	}
	if len(fields) < 2 || !chainNamePattern.MatchString(fields[0]) {
		return errors.New("invalid chain declaration")
	}
	policy := fields[1]
	if policy != userChainPolicy && !builtinPolicies[policy] {
		return errors.New("invalid chain policy")
	}
	key := ChainKey{Table: p.table, Chain: fields[0]}
	if _, declared := p.tables.Chains[key]; declared {
		return errors.New("chain declared twice")
	}
	p.tables.Chains[key] = ChainState{Policy: policy}
	if p.own.IsOwnChain(fields[0]) {
		p.tables.OwnEntries++
	}
	return nil
}

func (p *dumpParser) appendRule(fields []string) error {
	if len(fields) == 0 {
		return errors.New("rule without a chain")
	}
	key := ChainKey{Table: p.table, Chain: fields[0]}
	state, declared := p.tables.Chains[key]
	if !declared {
		return errors.New("rule in an undeclared chain")
	}
	state.Rules++
	p.tables.Chains[key] = state
	if p.own.IsOwnRule(fields[0], fields[1:]) {
		p.tables.OwnEntries++
	}
	return nil
}
