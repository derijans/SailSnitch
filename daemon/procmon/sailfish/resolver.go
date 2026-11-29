// SPDX-License-Identifier: GPL-3.0-or-later

package sailfish

import (
	"fmt"
	"path"
	"strings"

	"sailsnitch/daemon/log"
)

const (
	firstSessionUID   = 100000
	hostInitPID       = 1
	boosterDir        = "/usr/libexec/mapplauncherd/"
	systemSlicePrefix = "/system.slice/"
	serviceSuffix     = ".service"
)

// Resolver resolves process identities from procfs, the firejail sandbox
// registry, and the installed desktop files.
type Resolver struct {
	proc      procFS
	sandboxes sandboxRegistry
	desktops  desktopFiles
}

// NewResolver returns a resolver for the running system.
func NewResolver() *Resolver {
	return newResolverAt("/proc", "/run/firejail/sandbox", "/usr/share/applications")
}

func newResolverAt(procRoot, sandboxDir, desktopDir string) *Resolver {
	proc := procFS{root: procRoot}
	return &Resolver{
		proc:      proc,
		sandboxes: sandboxRegistry{dir: sandboxDir, proc: proc},
		desktops:  desktopFiles{dir: desktopDir},
	}
}

// Resolve returns the identity of process pid, whose socket belongs to uid.
// It fails when the process no longer exists.
func (r *Resolver) Resolve(pid, uid int) (Identity, error) {
	namespace, err := r.proc.pidNamespace(pid)
	if err != nil {
		return Identity{}, fmt.Errorf("process %d: %w", pid, err)
	}
	if app, sandboxed := r.sandboxedApp(pid, namespace); sandboxed {
		return app, nil
	}
	if unit, isService := r.systemService(pid, uid); isService {
		return unit, nil
	}
	return r.userProcess(pid)
}

func (r *Resolver) sandboxedApp(pid int, namespace string) (Identity, bool) {
	hostNamespace, err := r.proc.pidNamespace(hostInitPID)
	if err != nil || namespace == hostNamespace {
		return Identity{}, false
	}
	outer, found := r.sandboxes.outerFirejailOf(namespace)
	if !found {
		return Identity{}, false
	}
	launch, err := r.verifiedLaunch(pid, outer)
	if err != nil {
		log.Warning("sailfish: sandbox claim of process %d rejected: %s", pid, err)
		return Identity{}, false
	}
	return Identity{Kind: SandboxedApp, Name: launch.desktopID, Permissions: launch.permissions}, true
}

func (r *Resolver) verifiedLaunch(pid, outerFirejail int) (sandboxLaunch, error) {
	arguments, err := r.proc.arguments(outerFirejail)
	if err != nil {
		return sandboxLaunch{}, err
	}
	launch, err := parseSandboxLaunch(arguments)
	if err != nil {
		return sandboxLaunch{}, err
	}
	appBinary, err := r.desktops.appBinary(launch.desktopID)
	if err != nil {
		return sandboxLaunch{}, err
	}
	if err := r.runsBinary(pid, appBinary); err != nil {
		return sandboxLaunch{}, fmt.Errorf("claims %s: %w", launch.desktopID, err)
	}
	return launch, nil
}

func (r *Resolver) runsBinary(pid int, appBinary string) error {
	executable, err := r.proc.executable(pid)
	if err != nil {
		return err
	}
	if executable == appBinary {
		return nil
	}
	if !strings.HasPrefix(executable, boosterDir) {
		return fmt.Errorf("runs %s instead of %s", executable, appBinary)
	}
	loaded, err := r.proc.mapsFile(pid, appBinary)
	if err != nil {
		return err
	}
	if !loaded {
		return fmt.Errorf("booster %s has not loaded %s", executable, appBinary)
	}
	return nil
}

func (r *Resolver) systemService(pid, uid int) (Identity, bool) {
	if uid < 0 || uid >= firstSessionUID {
		return Identity{}, false
	}
	cgroup, err := r.proc.unifiedCgroup(pid)
	if err != nil || !strings.HasPrefix(cgroup, systemSlicePrefix) {
		return Identity{}, false
	}
	unit := path.Base(cgroup)
	if !strings.HasSuffix(unit, serviceSuffix) {
		return Identity{}, false
	}
	return Identity{Kind: SystemService, Name: unit}, true
}

func (r *Resolver) userProcess(pid int) (Identity, error) {
	executable, err := r.proc.executable(pid)
	if err != nil {
		return Identity{}, fmt.Errorf("process %d: %w", pid, err)
	}
	if strings.HasPrefix(executable, boosterDir) {
		if launched, found := r.boostedBinary(pid); found {
			return Identity{Kind: UserProcess, Name: launched}, nil
		}
	}
	return Identity{Kind: UserProcess, Name: executable}, nil
}

func (r *Resolver) boostedBinary(pid int) (string, bool) {
	arguments, err := r.proc.arguments(pid)
	if err != nil || len(arguments) == 0 || !path.IsAbs(arguments[0]) {
		return "", false
	}
	return arguments[0], true
}
