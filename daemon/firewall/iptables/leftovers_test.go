// SPDX-License-Identifier: GPL-3.0-or-later

package iptables

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const fakeIptablesScript = `#!/bin/sh
copies="$(dirname "$0")/$(basename "$0")-$2"
count=$(cat "$copies")
[ "$1" = "-D" ] && [ "$count" -gt 0 ] || exit 1
echo $((count - 1)) > "$copies"
`

type fakeIptables struct {
	directory string
}

func newFakeIptables(t *testing.T) fakeIptables {
	t.Helper()
	fake := fakeIptables{directory: t.TempDir()}
	for _, binary := range []string{"iptables", "ip6tables"} {
		if err := os.WriteFile(fake.binary(binary), []byte(fakeIptablesScript), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return fake
}

func (f fakeIptables) binary(name string) string {
	return filepath.Join(f.directory, name)
}

func (f fakeIptables) setCopies(t *testing.T, binary, chain string, copies int) {
	t.Helper()
	path := f.binary(binary) + "-" + chain
	if err := os.WriteFile(path, []byte(strconv.Itoa(copies)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (f fakeIptables) copies(t *testing.T, binary, chain string) int {
	t.Helper()
	raw, err := os.ReadFile(f.binary(binary) + "-" + chain)
	if err != nil {
		t.Fatal(err)
	}
	count, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestRemoveLeftoverInterceptionDeletesEveryCopyInBothFamilies(t *testing.T) {
	fake := newFakeIptables(t)
	fake.setCopies(t, "iptables", connectionsChain, 3)
	fake.setCopies(t, "iptables", dnsResponsesChain, 1)
	fake.setCopies(t, "ip6tables", connectionsChain, 2)
	fake.setCopies(t, "ip6tables", dnsResponsesChain, 0)
	ipt := &Iptables{bin: fake.binary("iptables"), bin6: fake.binary("ip6tables")}

	ipt.RemoveLeftoverInterception(0, true)

	for _, binary := range []string{"iptables", "ip6tables"} {
		for _, chain := range []string{connectionsChain, dnsResponsesChain} {
			if left := fake.copies(t, binary, chain); left != 0 {
				t.Errorf("%s %s keeps %d interception rules, want 0", binary, chain, left)
			}
		}
	}
}
