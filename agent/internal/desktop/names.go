// SPDX-License-Identifier: GPL-3.0-or-later

// Package desktop reads app names from installed desktop files.
package desktop

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	applicationsDir   = "/usr/share/applications"
	desktopEntryGroup = "[Desktop Entry]"
	nameKeyPrefix     = "Name="
	appPrefix         = "app:"
	unitPrefix        = "unit:"
	exePrefix         = "exe:"
)

// Names resolves app identities to display names.
type Names struct {
	dir string
}

// NewNames reads desktop files from the system applications directory.
func NewNames() Names {
	return Names{dir: applicationsDir}
}

// DisplayName returns the desktop file name of an app, the unit name of a
// service, or the base name of a binary.
func (n Names) DisplayName(identity string) string {
	if desktopID, isApp := strings.CutPrefix(identity, appPrefix); isApp {
		if name, found := n.appName(desktopID); found {
			return name
		}
		return desktopID
	}
	if unit, isUnit := strings.CutPrefix(identity, unitPrefix); isUnit {
		return unit
	}
	if binary, isExe := strings.CutPrefix(identity, exePrefix); isExe {
		return path.Base(binary)
	}
	return identity
}

func (n Names) appName(desktopID string) (string, bool) {
	if desktopID == "" || filepath.Base(desktopID) != desktopID {
		return "", false
	}
	file, err := os.Open(filepath.Join(n.dir, desktopID+".desktop"))
	if err != nil {
		return "", false
	}
	defer file.Close()
	inDesktopEntry := false
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "[") {
			inDesktopEntry = line == desktopEntryGroup
			continue
		}
		if name, found := strings.CutPrefix(line, nameKeyPrefix); found && inDesktopEntry && name != "" {
			return name, true
		}
	}
	return "", false
}
