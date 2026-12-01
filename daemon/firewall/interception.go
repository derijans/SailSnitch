// SPDX-License-Identifier: GPL-3.0-or-later

package firewall

import "sync"

var interception struct {
	sync.Mutex
	off bool
}

// KeepInterception switches the interception of new connections on or off.
func KeepInterception(on bool) {
	interception.Lock()
	defer interception.Unlock()
	if interception.off == !on {
		return
	}
	interception.off = !on
	if !IsRunning() {
		return
	}
	if on {
		fw.EnableInterception()
	} else {
		fw.DisableInterception(true)
	}
}

// IsIntercepting reports whether new connections are queued to the daemon.
func IsIntercepting() bool {
	interception.Lock()
	defer interception.Unlock()
	return IsRunning() && !interception.off
}

func keepInterceptionOffAfterInit() {
	interception.Lock()
	defer interception.Unlock()
	if interception.off {
		fw.DisableInterception(true)
	}
}
