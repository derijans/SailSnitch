// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// DefaultBackupDir is where the daemon package saves the vanilla firewall.
const DefaultBackupDir = "/var/lib/sailsnitch/vanilla-firewall"

const (
	originFileName    = "origin"
	maxOriginBytes    = 4096
	othersWritePerms  = 0o022
	rootUID           = 0
	openReadNoSymlink = os.O_RDONLY | syscall.O_NOFOLLOW
)

// ErrNoBackup means the vanilla firewall backup does not exist.
var ErrNoBackup = errors.New("no vanilla firewall backup")

// Backup is the vanilla firewall saved at first install.
type Backup struct {
	Origin Origin
	Dumps  map[string][]byte
}

// BackupDir reads a backup that only its owner can have written.
type BackupDir struct {
	Path     string
	OwnerUID uint32
}

// SystemBackupDir is the backup directory of the installed package.
func SystemBackupDir() BackupDir {
	return BackupDir{Path: DefaultBackupDir, OwnerUID: rootUID}
}

// Load reads the origin and the dump of each family.
func (d BackupDir) Load(families []Family) (Backup, error) {
	if err := d.checkDirectory(); err != nil {
		return Backup{}, err
	}
	originText, err := d.readFile(originFileName, maxOriginBytes)
	if err != nil {
		return Backup{}, err
	}
	origin, err := parseOrigin(originText)
	if err != nil {
		return Backup{}, err
	}
	backup := Backup{Origin: origin, Dumps: make(map[string][]byte, len(families))}
	for _, family := range families {
		if backup.Dumps[family.Name], err = d.readFile(family.DumpFile, maxDumpBytes); err != nil {
			return Backup{}, err
		}
	}
	return backup, nil
}

func (d BackupDir) checkDirectory() error {
	info, err := os.Lstat(d.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNoBackup
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", d.Path)
	}
	return d.checkOwnership(d.Path, info)
}

func (d BackupDir) readFile(name string, limit int64) (data []byte, err error) {
	path := filepath.Join(d.Path, name)
	file, err := os.OpenFile(path, openReadNoSymlink, 0)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("%s is not a regular file of at most %d bytes", path, limit)
	}
	if err := d.checkOwnership(path, info); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(file, limit))
}

func (d BackupDir) checkOwnership(path string, info fs.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != d.OwnerUID {
		return fmt.Errorf("%s is not owned by uid %d", path, d.OwnerUID)
	}
	if info.Mode().Perm()&othersWritePerms != 0 {
		return fmt.Errorf("%s is writable by group or others", path)
	}
	return nil
}
