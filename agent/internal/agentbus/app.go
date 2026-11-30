// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import "sailsnitch/agent/internal/nemo"

// Bus address of the SailSnitch app. sailjail lets the sandboxed app own
// this name (OrganizationName.ApplicationName) and starts it on demand.
const (
	appServiceName = "org.sailsnitch.App"
	appObjectPath  = "/org/sailsnitch/App"
	appInterface   = "org.sailsnitch.App"
)

// AppTarget is where tapping a notification sends the question token.
func AppTarget() nemo.ActionTarget {
	return nemo.ActionTarget{Service: appServiceName, Path: appObjectPath, Interface: appInterface}
}
