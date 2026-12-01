// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	commandTimeout    = 20 * time.Second
	waitForXtables    = "-w"
	serviceManager    = "systemctl"
	connmanUnit       = "connman.service"
	restartUnitAction = "restart"
)

// Errors of a restore that is not allowed.
var (
	ErrOwnEntriesLive  = errors.New("SailSnitch is still in the firewall: remove it first")
	ErrOwnEntriesSaved = errors.New("the backup holds SailSnitch rules")
)

// Service reads the live firewall, compares it with the backup and restores it.
type Service struct {
	Dir      BackupDir
	Families []Family
	Commands Commands
}

// Status is the live firewall of each family, with its backup if there is one.
type Status struct {
	Origin     *Origin
	OwnEntries int
	Families   []FamilyStatus
}

// FamilyStatus is one family's live tables, and its saved tables and the
// differences when a backup exists.
type FamilyStatus struct {
	Name        string
	Live        Tables
	Saved       *Tables
	Differences []ChainDifference
}

// Status compares the live firewall with the backup.
func (s Service) Status(ctx context.Context, own OwnRules) (Status, error) {
	backup, err := s.Dir.Load(s.Families)
	hasBackup := err == nil
	if err != nil && !errors.Is(err, ErrNoBackup) {
		return Status{}, err
	}
	status := Status{}
	if hasBackup {
		status.Origin = &backup.Origin
	}
	for _, family := range s.Families {
		familyStatus, err := s.familyStatus(ctx, family, backup, own)
		if err != nil {
			return Status{}, err
		}
		status.OwnEntries += familyStatus.Live.OwnEntries
		status.Families = append(status.Families, familyStatus)
	}
	return status, nil
}

func (s Service) familyStatus(ctx context.Context, family Family, backup Backup, own OwnRules) (FamilyStatus, error) {
	live, err := s.liveTables(ctx, family, own)
	if err != nil {
		return FamilyStatus{}, err
	}
	status := FamilyStatus{Name: family.Name, Live: live}
	dump, hasBackup := backup.Dumps[family.Name]
	if !hasBackup {
		return status, nil
	}
	saved, err := ParseDump(dump, own)
	if err != nil {
		return FamilyStatus{}, fmt.Errorf("%s backup: %w", family.Name, err)
	}
	status.Saved = &saved
	status.Differences = Differences(saved, live)
	return status, nil
}

func (s Service) liveTables(ctx context.Context, family Family, own OwnRules) (Tables, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	dump, err := s.Commands.Run(ctx, nil, family.SaveCommand)
	if err != nil {
		return Tables{}, err
	}
	return ParseDump(dump, own)
}

// Restore loads the backup into the kernel and restarts ConnMan so that it
// builds its own chains again. It refuses while SailSnitch is in the
// firewall, and refuses a backup that holds SailSnitch rules.
func (s Service) Restore(ctx context.Context, own OwnRules) error {
	backup, err := s.Dir.Load(s.Families)
	if err != nil {
		return err
	}
	if err := s.checkRestorable(ctx, backup, own); err != nil {
		return err
	}
	for _, family := range s.Families {
		if err := s.run(ctx, backup.Dumps[family.Name], family.RestoreCommand, waitForXtables); err != nil {
			return err
		}
	}
	return s.run(ctx, nil, serviceManager, restartUnitAction, connmanUnit)
}

func (s Service) checkRestorable(ctx context.Context, backup Backup, own OwnRules) error {
	for _, family := range s.Families {
		saved, err := ParseDump(backup.Dumps[family.Name], own)
		if err != nil {
			return fmt.Errorf("%s backup: %w", family.Name, err)
		}
		if saved.OwnEntries > 0 {
			return ErrOwnEntriesSaved
		}
		live, err := s.liveTables(ctx, family, own)
		if err != nil {
			return err
		}
		if live.OwnEntries > 0 {
			return ErrOwnEntriesLive
		}
	}
	return nil
}

func (s Service) run(ctx context.Context, stdin []byte, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	_, err := s.Commands.Run(ctx, stdin, name, args...)
	return err
}
