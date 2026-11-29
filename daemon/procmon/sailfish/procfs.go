// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	unifiedCgroupPrefix = "0::"
	parentPIDField      = "PPid:"
	mapsPathField       = 5
)

type procFS struct {
	root string
}

func (p procFS) entry(pid int, name string) string {
	return filepath.Join(p.root, strconv.Itoa(pid), name)
}

func (p procFS) executable(pid int) (string, error) {
	return os.Readlink(p.entry(pid, "exe"))
}

func (p procFS) pidNamespace(pid int) (string, error) {
	return os.Readlink(p.entry(pid, filepath.Join("ns", "pid")))
}

func (p procFS) arguments(pid int) ([]string, error) {
	raw, err := os.ReadFile(p.entry(pid, "cmdline"))
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimSuffix(raw, []byte{0})
	if len(raw) == 0 {
		return nil, nil
	}
	return strings.Split(string(raw), "\x00"), nil
}

func (p procFS) parentPID(pid int) (int, error) {
	value, err := p.lineValue(pid, "status", parentPIDField)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(value))
}

func (p procFS) unifiedCgroup(pid int) (string, error) {
	return p.lineValue(pid, "cgroup", unifiedCgroupPrefix)
}

func (p procFS) lineValue(pid int, name, prefix string) (string, error) {
	file, err := os.Open(p.entry(pid, name))
	if err != nil {
		return "", err
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		if value, found := strings.CutPrefix(lines.Text(), prefix); found {
			return value, nil
		}
	}
	if err := lines.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no %q line in %s of process %d", prefix, name, pid)
}

func (p procFS) mapsFile(pid int, path string) (bool, error) {
	file, err := os.Open(p.entry(pid, "maps"))
	if err != nil {
		return false, err
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) > mapsPathField && fields[mapsPathField] == path {
			return true, nil
		}
	}
	return false, lines.Err()
}
