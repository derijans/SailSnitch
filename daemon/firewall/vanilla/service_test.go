// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

type commandCall struct {
	line  string
	stdin string
}

type fakeCommands struct {
	outputs map[string]string
	failing string
	calls   []commandCall
}

func (f *fakeCommands) Run(_ context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, commandCall{line: line, stdin: string(stdin)})
	if line == f.failing {
		return nil, errors.New("command failed")
	}
	return []byte(f.outputs[line]), nil
}

func (f *fakeCommands) lines() []string {
	lines := make([]string, 0, len(f.calls))
	for _, call := range f.calls {
		lines = append(lines, call.line)
	}
	return lines
}

func liveFirewall(ipv4, ipv6 string) *fakeCommands {
	return &fakeCommands{outputs: map[string]string{"iptables-save": ipv4, "ip6tables-save": ipv6}}
}

func newTestService(t *testing.T, commands *fakeCommands) Service {
	return Service{Dir: writeBackup(t, completeBackupFiles()), Families: []Family{IPv4, IPv6}, Commands: commands}
}

func TestStatusComparesEachFamilyWithItsBackup(t *testing.T) {
	changedIPv6 := strings.Replace(vanillaDump, "-A connman-OUTPUT -j ACCEPT\n", "", 1)
	service := newTestService(t, liveFirewall(vanillaDump, changedIPv6))

	status, err := service.Status(context.Background(), queueZero)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.Origin == nil || status.Origin.OSVersion != "5.2.0.22" {
		t.Fatalf("origin = %+v", status.Origin)
	}
	if len(status.Families[0].Differences) != 0 {
		t.Errorf("IPv4 differences = %+v, want none", status.Families[0].Differences)
	}
	ipv6 := status.Families[1].Differences
	if len(ipv6) != 1 || ipv6[0].Key.Chain != "connman-OUTPUT" || ipv6[0].Live.Rules != 0 {
		t.Errorf("IPv6 differences = %+v, want connman-OUTPUT with 0 rules", ipv6)
	}
}

func TestStatusWithoutBackupShowsTheLiveFirewall(t *testing.T) {
	service := newTestService(t, liveFirewall(interceptingDump, vanillaDump))
	service.Dir.Path += "-absent"

	status, err := service.Status(context.Background(), queueZero)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.Origin != nil || status.Families[0].Saved != nil {
		t.Error("status has a backup that does not exist")
	}
	if status.OwnEntries != 4 {
		t.Errorf("own entries = %d, want 4", status.OwnEntries)
	}
}

func TestRestoreLoadsEachFamilyThenRestartsConnMan(t *testing.T) {
	commands := liveFirewall(vanillaDump, vanillaDump)
	service := newTestService(t, commands)

	if err := service.Restore(context.Background(), queueZero); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	restoring := slices.DeleteFunc(slices.Clone(commands.calls), func(call commandCall) bool {
		return strings.HasSuffix(call.line, "-save")
	})
	want := []commandCall{
		{line: "iptables-restore -w", stdin: vanillaDump},
		{line: "ip6tables-restore -w", stdin: vanillaDump},
		{line: "systemctl restart connman.service"},
	}
	if !slices.Equal(restoring, want) {
		t.Errorf("restore commands = %+v, want %+v", restoring, want)
	}
}

func TestRestoreRefusesWhileSailSnitchIsInTheFirewall(t *testing.T) {
	commands := liveFirewall(vanillaDump, interceptingDump)
	service := newTestService(t, commands)

	if err := service.Restore(context.Background(), queueZero); !errors.Is(err, ErrOwnEntriesLive) {
		t.Fatalf("Restore error = %v, want ErrOwnEntriesLive", err)
	}
	assertNothingRestored(t, commands)
}

func TestRestoreRefusesABackupWithSailSnitchRules(t *testing.T) {
	commands := liveFirewall(vanillaDump, vanillaDump)
	files := completeBackupFiles()
	files[IPv6.DumpFile] = interceptingDump
	service := Service{Dir: writeBackup(t, files), Families: []Family{IPv4, IPv6}, Commands: commands}

	if err := service.Restore(context.Background(), queueZero); !errors.Is(err, ErrOwnEntriesSaved) {
		t.Fatalf("Restore error = %v, want ErrOwnEntriesSaved", err)
	}
	assertNothingRestored(t, commands)
}

func TestRestoreStopsAtTheFirstFailure(t *testing.T) {
	commands := liveFirewall(vanillaDump, vanillaDump)
	commands.failing = "iptables-restore -w"
	service := newTestService(t, commands)

	if err := service.Restore(context.Background(), queueZero); err == nil {
		t.Fatal("Restore succeeded although iptables-restore failed")
	}
	for _, line := range commands.lines() {
		if line == "ip6tables-restore -w" || strings.HasPrefix(line, "systemctl") {
			t.Errorf("%q ran after the failure", line)
		}
	}
}

func assertNothingRestored(t *testing.T, commands *fakeCommands) {
	t.Helper()
	for _, line := range commands.lines() {
		if !strings.HasSuffix(line, "-save") {
			t.Errorf("%q ran, want only reads", line)
		}
	}
}
