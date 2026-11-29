// SPDX-License-Identifier: GPL-3.0-or-later

// Package sailfish resolves the Sailfish OS identity of a process: the
// sandboxed app, the system service, or the binary of an unsandboxed process.
package sailfish

// Kind tells which source an identity comes from.
type Kind string

// Identity kinds. Only SandboxedApp and SystemService are verified.
const (
	SandboxedApp  Kind = "app"
	SystemService Kind = "unit"
	UserProcess   Kind = "exe"
	Unknown       Kind = "unknown"
)

// Identity is what rules match a process by.
type Identity struct {
	Kind Kind
	// Name is the desktop file id, the systemd unit, or the binary path.
	Name string
	// Permissions are the sailjail permissions granted to a sandboxed app.
	Permissions []string
}

// Key is the rule key of the identity, unique across kinds.
func (i Identity) Key() string {
	return string(i.Kind) + ":" + i.Name
}

// Verified reports whether the process cannot forge this identity.
func (i Identity) Verified() bool {
	return i.Kind == SandboxedApp || i.Kind == SystemService
}
