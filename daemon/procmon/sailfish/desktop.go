// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	desktopEntryGroup = "[Desktop Entry]"
	execKeyPrefix     = "Exec="
)

var (
	errNoExecLine       = errors.New("desktop file has no Exec line")
	errNoAbsoluteBinary = errors.New("desktop Exec line names no absolute app binary")
)

var launchWrapperValueOptions = map[string]map[string]bool{
	"invoker":  {"-t": true, "-d": true, "-r": true, "-S": true, "-L": true, "-F": true, "-a": true},
	"sailjail": {"-p": true, "-a": true, "-o": true},
}

type desktopFiles struct {
	dir string
}

func (d desktopFiles) appBinary(desktopID string) (string, error) {
	execLine, err := d.execLine(desktopID)
	if err != nil {
		return "", err
	}
	return execBinary(execLine)
}

func (d desktopFiles) execLine(desktopID string) (string, error) {
	file, err := os.Open(filepath.Join(d.dir, desktopID+desktopFileSuffix))
	if err != nil {
		return "", err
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
		if execLine, found := strings.CutPrefix(line, execKeyPrefix); found && inDesktopEntry {
			return execLine, nil
		}
	}
	if err := lines.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("%s: %w", desktopID, errNoExecLine)
}

func execBinary(execLine string) (string, error) {
	tokens := strings.Fields(execLine)
	for len(tokens) > 0 {
		valueOptions, isWrapper := launchWrapperValueOptions[filepath.Base(tokens[0])]
		if !isWrapper {
			break
		}
		tokens = skipWrapperOptions(tokens[1:], valueOptions)
	}
	if len(tokens) == 0 || !filepath.IsAbs(tokens[0]) {
		return "", errNoAbsoluteBinary
	}
	return tokens[0], nil
}

func skipWrapperOptions(tokens []string, valueOptions map[string]bool) []string {
	for len(tokens) > 0 && strings.HasPrefix(tokens[0], "-") {
		option := tokens[0]
		tokens = tokens[1:]
		if option == endOfOptions {
			break
		}
		if valueOptions[option] && len(tokens) > 0 {
			tokens = tokens[1:]
		}
	}
	return tokens
}
