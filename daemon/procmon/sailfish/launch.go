// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	desktopWhitelistPrefix = "--whitelist=/usr/share/applications/"
	desktopFileSuffix      = ".desktop"
	permissionPrefix       = "--profile=/etc/sailjail/permissions/"
	permissionSuffix       = ".permission"
	endOfOptions           = "--"
)

var (
	errNoDesktopClaim       = errors.New("sandbox names no desktop file")
	errSeveralDesktopClaims = errors.New("sandbox names more than one desktop file")
	errInvalidDesktopFileID = errors.New("sandbox names an invalid desktop file id")
	errEmptyFirejailCommand = errors.New("firejail command line is empty")
)

type sandboxLaunch struct {
	desktopID   string
	permissions []string
}

func parseSandboxLaunch(firejailArguments []string) (sandboxLaunch, error) {
	if len(firejailArguments) == 0 {
		return sandboxLaunch{}, errEmptyFirejailCommand
	}
	var launch sandboxLaunch
	var desktopIDs []string
	for _, argument := range firejailArguments[1:] {
		if argument == endOfOptions {
			break
		}
		if id, claimed := desktopClaim(argument); claimed {
			desktopIDs = append(desktopIDs, id)
		}
		if permission, granted := grantedPermission(argument); granted {
			launch.permissions = append(launch.permissions, permission)
		}
	}
	switch {
	case len(desktopIDs) == 0:
		return sandboxLaunch{}, errNoDesktopClaim
	case len(desktopIDs) > 1:
		return sandboxLaunch{}, errSeveralDesktopClaims
	case !isPlainFileName(desktopIDs[0]):
		return sandboxLaunch{}, errInvalidDesktopFileID
	}
	launch.desktopID = desktopIDs[0]
	return launch, nil
}

func desktopClaim(argument string) (string, bool) {
	fileName, whitelisted := strings.CutPrefix(argument, desktopWhitelistPrefix)
	if !whitelisted {
		return "", false
	}
	return strings.CutSuffix(fileName, desktopFileSuffix)
}

func grantedPermission(argument string) (string, bool) {
	fileName, isPermission := strings.CutPrefix(argument, permissionPrefix)
	if !isPermission {
		return "", false
	}
	return strings.CutSuffix(fileName, permissionSuffix)
}

func isPlainFileName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name
}
