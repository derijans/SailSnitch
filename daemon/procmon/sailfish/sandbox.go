// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const firejailBinary = "/usr/bin/firejail"

type sandboxRegistry struct {
	dir  string
	proc procFS
}

func (r sandboxRegistry) outerFirejailOf(namespace string) (outerPID int, found bool) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return 0, false
	}
	for _, entry := range entries {
		outer, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		inner, err := r.innerFirejail(entry.Name())
		if err != nil {
			continue
		}
		if r.linked(outer, inner, namespace) {
			return outer, true
		}
	}
	return 0, false
}

func (r sandboxRegistry) innerFirejail(entryName string) (int, error) {
	content, err := os.ReadFile(filepath.Join(r.dir, entryName))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(content)))
}

func (r sandboxRegistry) linked(outer, inner int, namespace string) bool {
	innerNamespace, err := r.proc.pidNamespace(inner)
	if err != nil || innerNamespace != namespace {
		return false
	}
	parent, err := r.proc.parentPID(inner)
	if err != nil || parent != outer {
		return false
	}
	return r.isFirejail(outer) && r.isFirejail(inner)
}

func (r sandboxRegistry) isFirejail(pid int) bool {
	executable, err := r.proc.executable(pid)
	return err == nil && executable == firejailBinary
}
