// SPDX-License-Identifier: GPL-3.0-or-later

package firewall

// RemoveOwnRules switches interception off, deletes the interception rules
// and the system rules chains of the running backend, then every leftover
// copy of the interception rules.
func RemoveOwnRules(fwType string, qNum uint16, bypassQueue bool) error {
	KeepInterception(false)
	CleanRules(false)
	return RemoveLeftoverInterception(fwType, qNum, bypassQueue)
}
