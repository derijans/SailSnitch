// SPDX-License-Identifier: GPL-3.0-or-later

package conman

import (
	"net"
	"testing"

	"sailsnitch/daemon/netstat"
	"sailsnitch/daemon/procmon"
	"sailsnitch/daemon/procmon/sailfish"
)

func TestSerializeKeepsProcessSecretsInTheDaemon(t *testing.T) {
	process := procmon.NewProcessEmpty(4242, "")
	process.Path = "/usr/sbin/connmand"
	process.Env["API_TOKEN"] = "secret"
	process.CWD = "/root/private"
	con := &Connection{
		Process:  process,
		Entry:    &netstat.Entry{UserId: 0},
		Identity: sailfish.Identity{Kind: sailfish.SystemService, Name: "connman.service"},
		SrcIP:    net.IPv4(192, 168, 2, 15),
		DstIP:    net.IPv4(198, 51, 100, 7),
	}

	serialized := con.Serialize()

	if len(serialized.ProcessEnv) != 0 || serialized.ProcessCwd != "" {
		t.Fatalf("serialized env %v and cwd %q, want neither sent to the session user", serialized.ProcessEnv, serialized.ProcessCwd)
	}
	if serialized.AppIdentity != "unit:connman.service" || !serialized.AppVerified {
		t.Fatalf("serialized identity %q verified %v, want unit:connman.service verified", serialized.AppIdentity, serialized.AppVerified)
	}
}
