// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const testOrigin = "saved_utc=2026-12-01T09:30:00Z\nVERSION_ID=5.2.0.22\n"

func writeBackup(t *testing.T, files map[string]string) BackupDir {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "vanilla-firewall")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return BackupDir{Path: dir, OwnerUID: uint32(os.Getuid())}
}

func completeBackupFiles() map[string]string {
	return map[string]string{originFileName: testOrigin, IPv4.DumpFile: vanillaDump, IPv6.DumpFile: vanillaDump}
}

func TestLoadReadsOriginAndDumps(t *testing.T) {
	dir := writeBackup(t, completeBackupFiles())

	backup, err := dir.Load([]Family{IPv4, IPv6})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	wantSaved := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	if !backup.Origin.SavedAt.Equal(wantSaved) || backup.Origin.OSVersion != "5.2.0.22" {
		t.Errorf("origin = %+v", backup.Origin)
	}
	if string(backup.Dumps[IPv6.Name]) != vanillaDump {
		t.Error("IPv6 dump not read")
	}
}

func TestLoadReportsAMissingBackup(t *testing.T) {
	dir := BackupDir{Path: filepath.Join(t.TempDir(), "absent"), OwnerUID: uint32(os.Getuid())}
	if _, err := dir.Load([]Family{IPv4}); !errors.Is(err, ErrNoBackup) {
		t.Errorf("Load error = %v, want ErrNoBackup", err)
	}
}

func TestLoadRefusesFilesOthersCouldHaveWritten(t *testing.T) {
	dir := writeBackup(t, completeBackupFiles())
	if err := os.Chmod(filepath.Join(dir.Path, IPv4.DumpFile), 0o620); err != nil {
		t.Fatal(err)
	}
	if _, err := dir.Load([]Family{IPv4}); err == nil {
		t.Error("Load accepted a group-writable dump")
	}
}

func TestLoadRefusesAnotherOwner(t *testing.T) {
	dir := writeBackup(t, completeBackupFiles())
	dir.OwnerUID++
	if _, err := dir.Load([]Family{IPv4}); err == nil {
		t.Error("Load accepted a backup of another owner")
	}
}

func TestLoadRefusesASymlinkedDump(t *testing.T) {
	dir := writeBackup(t, map[string]string{originFileName: testOrigin})
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(target, []byte(vanillaDump), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir.Path, IPv4.DumpFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := dir.Load([]Family{IPv4}); err == nil {
		t.Error("Load followed a symlinked dump")
	}
}

func TestLoadRefusesAnInvalidOrigin(t *testing.T) {
	cases := map[string]string{
		"no time":        "VERSION_ID=5.2.0.22\n",
		"no version":     "saved_utc=2026-12-01T09:30:00Z\n",
		"unsafe version": "saved_utc=2026-12-01T09:30:00Z\nVERSION_ID=5.2 <b>\n",
		"malformed time": "saved_utc=yesterday\nVERSION_ID=5.2.0.22\n",
	}
	for name, origin := range cases {
		t.Run(name, func(t *testing.T) {
			files := completeBackupFiles()
			files[originFileName] = origin
			if _, err := writeBackup(t, files).Load([]Family{IPv4}); err == nil {
				t.Error("Load accepted the origin")
			}
		})
	}
}
