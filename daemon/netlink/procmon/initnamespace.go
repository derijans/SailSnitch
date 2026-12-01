// SPDX-License-Identifier: GPL-3.0-or-later

package procmon

import "github.com/vishvananda/netns"

func joinInitNetworkNamespace() error {
	initNamespace, err := netns.GetFromPid(1)
	if err != nil {
		return err
	}
	defer initNamespace.Close()
	current, err := netns.Get()
	if err != nil {
		return err
	}
	defer current.Close()
	if current.Equal(initNamespace) {
		return nil
	}
	return netns.Set(initNamespace)
}
