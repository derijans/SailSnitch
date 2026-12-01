// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

// Family is one address family with its backup file and iptables tools.
type Family struct {
	Name           string
	DumpFile       string
	SaveCommand    string
	RestoreCommand string
}

// The address families SailSnitch saves and restores.
var (
	IPv4 = Family{Name: "ipv4", DumpFile: "iptables.rules", SaveCommand: "iptables-save", RestoreCommand: "iptables-restore"}
	IPv6 = Family{Name: "ipv6", DumpFile: "ip6tables.rules", SaveCommand: "ip6tables-save", RestoreCommand: "ip6tables-restore"}
)

// SystemFamilies returns IPv4, plus IPv6 when the kernel has it.
func SystemFamilies(ipv6Enabled bool) []Family {
	if ipv6Enabled {
		return []Family{IPv4, IPv6}
	}
	return []Family{IPv4}
}
