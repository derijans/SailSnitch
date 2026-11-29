// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	hostNamespace    = "pid:[4026531836]"
	sessionCgroup    = "/user.slice/user-100000.slice/session-1.scope"
	defaultUserUID   = 100000
	browserBooster   = "/usr/libexec/mapplauncherd/booster-browser"
	silicaQt5Booster = "/usr/libexec/mapplauncherd/booster-silica-qt5"
)

type fakeProcess struct {
	exe       string
	namespace string
	parent    int
	arguments []string
	cgroup    string
	mapped    []string
}

type systemFixture struct {
	t          *testing.T
	procRoot   string
	sandboxDir string
	desktopDir string
}

func newSystemFixture(t *testing.T) *systemFixture {
	t.Helper()
	root := t.TempDir()
	fixture := &systemFixture{
		t:          t,
		procRoot:   filepath.Join(root, "proc"),
		sandboxDir: filepath.Join(root, "run", "firejail", "sandbox"),
		desktopDir: filepath.Join(root, "usr", "share", "applications"),
	}
	for _, dir := range []string{fixture.procRoot, fixture.sandboxDir, fixture.desktopDir} {
		fixture.mkdir(dir)
	}
	fixture.addProcess(hostInitPID, fakeProcess{exe: "/usr/lib/systemd/systemd", namespace: hostNamespace, cgroup: "/init.scope"})
	return fixture
}

func (f *systemFixture) resolver() *Resolver {
	return newResolverAt(f.procRoot, f.sandboxDir, f.desktopDir)
}

func (f *systemFixture) addProcess(pid int, process fakeProcess) {
	dir := filepath.Join(f.procRoot, strconv.Itoa(pid))
	f.mkdir(filepath.Join(dir, "ns"))
	f.symlink(process.exe, filepath.Join(dir, "exe"))
	f.symlink(process.namespace, filepath.Join(dir, "ns", "pid"))
	f.write(filepath.Join(dir, "cmdline"), strings.Join(process.arguments, "\x00")+"\x00")
	f.write(filepath.Join(dir, "status"), "Name:\tfake\nPPid:\t"+strconv.Itoa(process.parent)+"\n")
	f.write(filepath.Join(dir, "cgroup"), "1:name=systemd:"+process.cgroup+"\n0::"+process.cgroup+"\n")
	var maps strings.Builder
	for _, path := range append([]string{process.exe}, process.mapped...) {
		maps.WriteString("7f0000000000-7f0000001000 r-xp 00000000 fd:00 1234 " + path + "\n")
	}
	maps.WriteString("7ffc00000000-7ffc00021000 rw-p 00000000 00:00 0 [stack]\n")
	f.write(filepath.Join(dir, "maps"), maps.String())
}

func (f *systemFixture) addSandbox(outer, inner int, namespace string, firejailArguments []string) {
	f.addProcess(outer, fakeProcess{exe: firejailBinary, namespace: hostNamespace, parent: 2805, arguments: firejailArguments, cgroup: sessionCgroup})
	f.addProcess(inner, fakeProcess{exe: firejailBinary, namespace: namespace, parent: outer, arguments: firejailArguments, cgroup: sessionCgroup})
	f.registerSandbox(outer, inner)
}

func (f *systemFixture) registerSandbox(outer, inner int) {
	f.write(filepath.Join(f.sandboxDir, strconv.Itoa(outer)), strconv.Itoa(inner)+"\n")
}

func (f *systemFixture) addDesktopFile(desktopID, execLine string) {
	content := "[Desktop Entry]\nType=Application\nExec=" + execLine + "\n\n[X-Sailjail]\nExec=/bin/evil\n"
	f.write(filepath.Join(f.desktopDir, desktopID+desktopFileSuffix), content)
}

func (f *systemFixture) mkdir(dir string) {
	f.t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		f.t.Fatal(err)
	}
}

func (f *systemFixture) symlink(target, link string) {
	f.t.Helper()
	if err := os.Symlink(target, link); err != nil {
		f.t.Fatal(err)
	}
}

func (f *systemFixture) write(path, content string) {
	f.t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func sailjailArguments(organization, application, desktopID string, permissions []string, command ...string) []string {
	arguments := []string{
		firejailBinary, "--quiet",
		"--template=OrganizationName:" + organization,
		"--template=ApplicationName:" + application,
		"--private-bin=" + desktopID,
		"--whitelist=/usr/share/" + desktopID,
		desktopWhitelistPrefix + desktopID + desktopFileSuffix,
		"--whitelist=${HOME}/.local/share/" + desktopID,
		"--profile=/etc/sailjail/permissions/" + desktopID + ".profile",
	}
	for _, permission := range permissions {
		arguments = append(arguments, permissionPrefix+permission+permissionSuffix)
	}
	return append(append(arguments, endOfOptions), command...)
}
