// SPDX-License-Identifier: GPL-3.0-or-later

package firewall

// RemoveLeftoverInterception deletes the interception rules that a stopped
// daemon with this queue configuration may have left behind.
func RemoveLeftoverInterception(fwType string, qNum uint16, bypassQueue bool) error {
	if fwType == "" {
		fwType = DefaultBackend
	}
	backend, err := newBackend(fwType)
	if err != nil {
		return err
	}
	backend.RemoveLeftoverInterception(qNum, bypassQueue)
	return nil
}
