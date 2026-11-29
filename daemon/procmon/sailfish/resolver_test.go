// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"slices"
	"testing"
)

const (
	browserNamespace    = "pid:[4026535999]"
	clockNamespace      = "pid:[4026535648]"
	cameraNamespace     = "pid:[4026535740]"
	lockscreenNamespace = "pid:[4026535912]"
	spoofNamespace      = "pid:[4026536221]"
)

var browserPermissions = []string{"WebView", "Internet", "Base"}

func withBrowserSandbox(f *systemFixture) {
	f.addDesktopFile("sailfish-browser", "/usr/bin/invoker --type=browser,silica-qt5 -A -- /usr/bin/sailfish-browser %U")
	f.addSandbox(3381, 3639, browserNamespace, sailjailArguments("org.sailfishos", "browser", "sailfish-browser", browserPermissions,
		browserBooster, "--application=sailfish-browser"))
}

func resolve(t *testing.T, f *systemFixture, pid, uid int) Identity {
	t.Helper()
	identity, err := f.resolver().Resolve(pid, uid)
	if err != nil {
		t.Fatalf("Resolve(%d) error: %v", pid, err)
	}
	return identity
}

func expectIdentity(t *testing.T, got Identity, wantKey string, wantVerified bool) {
	t.Helper()
	if got.Key() != wantKey || got.Verified() != wantVerified {
		t.Fatalf("identity = %s (verified %v), want %s (verified %v)", got.Key(), got.Verified(), wantKey, wantVerified)
	}
}

func TestBoostedSandboxedAppIsItsDesktopID(t *testing.T) {
	f := newSystemFixture(t)
	withBrowserSandbox(f)
	f.addProcess(9165, fakeProcess{exe: browserBooster, namespace: browserNamespace, parent: 3844,
		arguments: []string{"/usr/bin/sailfish-browser", "-prestart"}, mapped: []string{"/usr/bin/sailfish-browser"}})

	identity := resolve(t, f, 9165, defaultUserUID)

	expectIdentity(t, identity, "app:sailfish-browser", true)
	if !slices.Equal(identity.Permissions, browserPermissions) {
		t.Fatalf("permissions = %v, want %v", identity.Permissions, browserPermissions)
	}
}

func TestUnboostedSandboxedAppIsItsDesktopID(t *testing.T) {
	f := newSystemFixture(t)
	f.addDesktopFile("jolla-clock", "/usr/bin/sailjail -p jolla-clock.desktop /usr/bin/jolla-clock")
	f.addSandbox(5703, 9597, clockNamespace, sailjailArguments("com.jolla", "clock", "jolla-clock", []string{"Base"},
		"/usr/bin/jolla-clock", "-prestart"))
	f.addProcess(9630, fakeProcess{exe: "/usr/bin/jolla-clock", namespace: clockNamespace, parent: 9597,
		arguments: []string{"/usr/bin/jolla-clock", "-prestart"}})

	expectIdentity(t, resolve(t, f, 9630, defaultUserUID), "app:jolla-clock", true)
}

func TestSandboxesWithSameApplicationNameStayDistinct(t *testing.T) {
	f := newSystemFixture(t)
	f.addDesktopFile("jolla-camera", "/usr/bin/invoker --type=silica-media,silica-qt5 -A -- /usr/bin/jolla-camera")
	f.addDesktopFile("jolla-camera-lockscreen", "/usr/bin/invoker --type=silica-media,silica-qt5 -A -- /usr/bin/jolla-camera")
	cameraBooster := "/usr/libexec/mapplauncherd/booster-silica-media"
	f.addSandbox(3584, 3642, cameraNamespace, sailjailArguments("com.jolla", "camera", "jolla-camera", nil,
		cameraBooster, "--application=jolla-camera"))
	f.addSandbox(3575, 3644, lockscreenNamespace, sailjailArguments("com.jolla", "camera", "jolla-camera-lockscreen", nil,
		cameraBooster, "--application=jolla-camera-lockscreen"))
	f.addProcess(4100, fakeProcess{exe: cameraBooster, namespace: cameraNamespace, parent: 3820, mapped: []string{"/usr/bin/jolla-camera"}})
	f.addProcess(4200, fakeProcess{exe: cameraBooster, namespace: lockscreenNamespace, parent: 3822, mapped: []string{"/usr/bin/jolla-camera"}})

	expectIdentity(t, resolve(t, f, 4100, defaultUserUID), "app:jolla-camera", true)
	expectIdentity(t, resolve(t, f, 4200, defaultUserUID), "app:jolla-camera-lockscreen", true)
}

func TestBoostedUnsandboxedAppIsUnverifiedLaunchedBinary(t *testing.T) {
	f := newSystemFixture(t)
	f.addProcess(7000, fakeProcess{exe: silicaQt5Booster, namespace: hostNamespace, parent: 2900,
		arguments: []string{"/usr/bin/jolla-settings"}, cgroup: sessionCgroup})

	expectIdentity(t, resolve(t, f, 7000, defaultUserUID), "exe:/usr/bin/jolla-settings", false)
}

func TestSystemDaemonIsItsUnit(t *testing.T) {
	f := newSystemFixture(t)
	f.addProcess(3154, fakeProcess{exe: "/usr/sbin/connmand", namespace: hostNamespace, parent: 1,
		arguments: []string{"/usr/sbin/connmand", "-n"}, cgroup: "/system.slice/connman.service"})

	expectIdentity(t, resolve(t, f, 3154, 0), "unit:connman.service", true)
}

func TestRootShellInSessionIsNotASystemService(t *testing.T) {
	f := newSystemFixture(t)
	f.addProcess(25364, fakeProcess{exe: "/usr/bin/busybox", namespace: hostNamespace, parent: 25360,
		arguments: []string{"-sh"}, cgroup: "/user.slice/user-0.slice/session-c92.scope"})

	expectIdentity(t, resolve(t, f, 25364, 0), "exe:/usr/bin/busybox", false)
}

func TestSessionUIDInSystemSliceIsNotASystemService(t *testing.T) {
	f := newSystemFixture(t)
	f.addProcess(8000, fakeProcess{exe: "/usr/bin/curl", namespace: hostNamespace, parent: 1,
		cgroup: "/system.slice/fake.service"})

	expectIdentity(t, resolve(t, f, 8000, defaultUserUID), "exe:/usr/bin/curl", false)
}

func TestExitedProcessIsAnError(t *testing.T) {
	f := newSystemFixture(t)

	if identity, err := f.resolver().Resolve(4242, defaultUserUID); err == nil {
		t.Fatalf("Resolve of an exited process = %s, want an error", identity.Key())
	}
}

func TestSandboxedProcessCannotRenameItself(t *testing.T) {
	f := newSystemFixture(t)
	withBrowserSandbox(f)
	f.addProcess(9165, fakeProcess{exe: browserBooster, namespace: browserNamespace, parent: 3844,
		arguments: []string{"/usr/bin/jolla-clock"}, mapped: []string{"/usr/bin/sailfish-browser"}})

	expectIdentity(t, resolve(t, f, 9165, defaultUserUID), "app:sailfish-browser", true)
}

func TestRawFirejailCannotClaimAnApp(t *testing.T) {
	f := newSystemFixture(t)
	withBrowserSandbox(f)
	f.addSandbox(25162, 25164, spoofNamespace, []string{"firejail", "--quiet", "--noprofile",
		desktopWhitelistPrefix + "sailfish-browser.desktop", endOfOptions, "/bin/sleep", "20"})
	f.addProcess(25167, fakeProcess{exe: "/bin/sleep", namespace: spoofNamespace, parent: 25164,
		arguments: []string{"/bin/sleep", "20"}})

	expectIdentity(t, resolve(t, f, 25167, defaultUserUID), "exe:/bin/sleep", false)
}

func TestBoosterWithoutTheAppBinaryCannotClaimTheApp(t *testing.T) {
	f := newSystemFixture(t)
	withBrowserSandbox(f)
	f.addProcess(9396, fakeProcess{exe: browserBooster, namespace: browserNamespace, parent: 3844,
		arguments: []string{"booster [browser]"}, mapped: []string{"/home/defaultuser/.local/share/sailfish-browser/evil"}})

	expectIdentity(t, resolve(t, f, 9396, defaultUserUID), "exe:"+browserBooster, false)
}

func TestStaleSandboxEntryIsIgnored(t *testing.T) {
	f := newSystemFixture(t)
	f.addDesktopFile("sailfish-browser", "/usr/bin/invoker -A -- /usr/bin/sailfish-browser %U")
	browserLaunch := sailjailArguments("org.sailfishos", "browser", "sailfish-browser", nil, browserBooster, "--application=sailfish-browser")
	f.addProcess(3381, fakeProcess{exe: firejailBinary, namespace: hostNamespace, parent: 2805, arguments: browserLaunch})
	f.addProcess(3639, fakeProcess{exe: firejailBinary, namespace: browserNamespace, parent: 1})
	f.registerSandbox(3381, 3639)
	f.addProcess(9165, fakeProcess{exe: browserBooster, namespace: browserNamespace, parent: 3844,
		arguments: []string{"/usr/bin/sailfish-browser"}, mapped: []string{"/usr/bin/sailfish-browser"}})

	expectIdentity(t, resolve(t, f, 9165, defaultUserUID), "exe:/usr/bin/sailfish-browser", false)
}
