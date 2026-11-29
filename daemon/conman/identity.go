// SPDX-License-Identifier: GPL-3.0-or-later

package conman

import (
	"sailsnitch/daemon/procmon/sailfish"
)

var identities = sailfish.NewResolver()

func (c *Connection) resolveIdentity(pid, uid int) error {
	if pid < 0 {
		c.Identity = sailfish.Identity{Kind: sailfish.Unknown}
		return nil
	}
	identity, err := identities.Resolve(pid, uid)
	if err != nil {
		return err
	}
	c.Identity = identity
	return nil
}
