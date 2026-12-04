# SailSnitch

SailSnitch is an interactive outbound application firewall for Sailfish OS, in the spirit of [OpenSnitch](https://github.com/evilsocket/opensnitch). When an app opens a connection that no rule covers, the phone shows a notification. You allow or deny it, once, for a while, or for good, and SailSnitch remembers the answer as a rule.

I wrote it for my own Jolla Phone 2026. It works there for native Sailfish apps. It is early software, it has been tested on exactly one phone, and Android apps are not handled yet. Read the limits below before you install it.

## How it works

SailSnitch has three parts, each in its own RPM.

- **`sailsnitchd`** (package `sailsnitch-daemon`) is a fork of the OpenSnitch daemon. It runs as root under systemd. It puts an NFQUEUE rule at the top of the iptables `mangle OUTPUT` chain, so the first packet of every new outbound connection goes to the daemon before it leaves the phone. The daemon finds the process behind the socket, works out which app it belongs to, and checks the rules. A second NFQUEUE rule in `mangle INPUT` passes DNS replies through the daemon as well, so connections can be shown with host names instead of bare IP addresses.
- **`sailsnitch-agent`** (package `sailsnitch-agent`) runs in your user session. The daemon asks it about connections that no rule covers, over a Unix socket in `/run/sailsnitch` that only the `sailsnitch` group can open, and each side checks who is at the other end. The agent shows a notification with Allow and Deny buttons, and turns answers into rules.
- **The SailSnitch app** (package `sailsnitch`) is a Silica app with Prompt, Rules, Connections, Settings and Setup pages. Tapping the notification opens the Prompt page, where you choose the action, the duration and what the rule applies to (this app, a host, a domain, an IP address, a port and so on).

SailSnitch keeps its rules out of ConnMan's own `connman-*` chains, so ConnMan's firewall works as before.

### App identity

On Sailfish OS 5.2 most apps run in a sailjail (firejail) sandbox. SailSnitch uses that sandbox to tell apps apart:

- **Sandboxed app**, for example `app:sailfish-browser`. The daemon finds the process's sandbox and reads the app's desktop file id from it. It then checks the claim: the sandbox must be a real firejail sandbox, the desktop file's `Exec` binary must exist, and the process must run that binary. A program that starts its own firejail and pretends to be the Browser does not pass and gets an unverified identity.
- **System service**, for example `unit:connman.service`. Verified system services are allowed by a default rule.
- **Anything else**, for example `exe:/usr/bin/curl`. These are marked unverified. A rule for an unverified program trusts the binary path and nothing more.

## What works

Native Sailfish apps and system services are covered. All of the following was checked on a Jolla Phone 2026 running Sailfish OS 5.2.0.22:

- Prompts as notifications, and the full Prompt page with allow, deny or reject; once, 30 seconds to 24 hours, until restart, or always; and rules for an app, a host, a domain, an IP address, a port or a user id.
- Several apps asking at the same time. Each app gets one prompt at a time; its other questions wait in a queue.
- Rules list grouped by app, with search, editing and delete.
- Recent connections log.
- Settings: prompt defaults, time to answer, firewall on or off, the action while SailSnitch is not running, and the daemon log level.
- Install, reboot and uninstall. After uninstall no SailSnitch rule, file or group is left behind.

## What does not work yet

- **Android apps (AppSupport) are not filtered at all.** Their traffic (uids 500000 to 699999) passes without a prompt and without rules. See the roadmap below.
- **Inbound traffic is not filtered.** ConnMan's own firewall rules still apply as usual.
- **SailSnitch fails open.** If the daemon is stopped or crashes, connections pass (`--queue-bypass`). Connections made during boot, before the daemon has started, are not filtered either.
- **One phone, one OS version.** Only the Jolla Phone 2026 with Sailfish OS 5.2.0.22 has been tested, and the Browser is the only sandboxed app with network access that was tried. Apps whose desktop file names their binary without an absolute path cannot be verified and show up as unverified programs.
- **Not tested yet:** VPNs, tethering, QUIC, DNS over HTTPS, IPv6-only mobile networks, and battery drain.
- **The `*.domain` choices** on the Prompt page do not know public suffixes, so a host under `co.uk` can offer `*.co.uk`.
- **Users added after install** are not put in the `sailsnitch` group. Reinstalling the daemon package adds them.
- **No published packages.** You have to build the RPMs yourself.

## Requirements

| What | Needed |
|------|--------|
| Phone | Jolla Phone 2026 (aarch64). Other aarch64 phones with Sailfish OS 5.2 may work, but nobody has tried |
| Sailfish OS | 5.2.0.22 or later |
| Developer mode | On, so that you can run commands as root with `devel-su` |

## Build

You need a Linux build host with:

- the [Sailfish SDK](https://docs.sailfishos.org/Tools/Sailfish_SDK/) (`sfdk`, tested with 3.13.5 and the Docker build engine) and its `SailfishOS-5.1.0.11-aarch64` target
- Go 1.27.4 or later
- `make`, `rpmbuild`, and `aarch64-linux-gnu-strip` (Debian package `binutils-aarch64-linux-gnu`)

There is no public Sailfish OS 5.2 build target yet. The app built for 5.1 runs fine on 5.2.

The daemon and the agent are static Go programs (`CGO_ENABLED=0`). They build with the host Go and `rpmbuild`, because the Sailfish SDK has no Go package. The app builds with `sfdk`. Run both from the root of a checkout on the build host:

```sh
sh packaging/build-go-rpms.sh . "$HOME/rpmbuild-sailsnitch"
sfdk -c target=SailfishOS-5.1.0.11-aarch64 -c specfile=packaging/rpm/sailsnitch.spec build
```

The first command runs the Go tests and writes `sailsnitch-daemon` and `sailsnitch-agent` to `~/rpmbuild-sailsnitch/RPMS/aarch64/`. The second runs the app tests and writes `RPMS/sailsnitch-0.1.0-1.aarch64.rpm`.

For development, `make` in `daemon/` or `agent/` runs `gofmt`, `go vet`, `staticcheck` and the tests, then builds the arm64 binary.

## Install

Copy the three RPMs to the phone, then install them as root:

```sh
devel-su
pkcon -y -p install-local sailsnitch-daemon-0.1.0-1.aarch64.rpm sailsnitch-agent-0.1.0-1.aarch64.rpm sailsnitch-0.1.0-1.aarch64.rpm
```

Nothing is filtered yet at this point. The install saves a backup of the current firewall, starts the daemon with the firewall off, and adds your user to the new `sailsnitch` group.

**Restart the phone once.** Your session gets the new group only after a restart, and until then the agent cannot reach the daemon.

Then open SailSnitch. sailjail asks you to allow the app's permission on the first start. The Setup page opens and explains how things fit together. It shows the firewall backup and how the live firewall compares to it. Its last step is the "Turn the firewall on" button, and nothing is filtered until you tap it. Tap Done when you are finished. You can open the page again later from the pull-down menu in Settings ("Setup and firewall backup").

The standard prompt defaults are deny, 12 hours, this app, with 30 seconds to answer. A prompt you do not answer gets these defaults. Change them in Settings before you turn the firewall on if you prefer something else.

## Uninstall

```sh
devel-su
pkcon -y -p remove sailsnitch sailsnitch-agent sailsnitch-daemon
```

This removes the interception rules, the daemon configuration and rules, the group, the agent settings, the app data and the firewall backup. Close the app yourself if it is still open.

## Firewall backup and restore

The daemon package saves `iptables-save` and `ip6tables-save` output once, at the first install, in `/var/lib/sailsnitch/vanilla-firewall/`. The Setup page compares the live firewall with this backup, by chain names, policies and rule counts only. It offers two separate steps:

1. **Remove SailSnitch from the firewall.** This turns the firewall off and removes every SailSnitch rule and chain. Your SailSnitch rules stay saved.
2. **Restore the backup.** This replaces the whole firewall with the backup and restarts ConnMan, so that it rebuilds its own chains. The network drops for a moment, and an active VPN or tethering may disconnect and need to be reconnected.

You rarely need step 2. ConnMan changes its own chains when the network changes, so some differences are normal.

## If the network stops working

As long as the phone is usable, any of these brings the network back, from the least to the most drastic:

- Switch the firewall off in Settings, or use "Remove SailSnitch from the firewall" on the Setup page.
- As root, stop the daemon. Stopping it removes its interception rules:

  ```sh
  systemctl stop sailsnitchd
  ```

- If rules are still there after the daemon has stopped, remove them directly as root:

  ```sh
  sailsnitchd -remove-interception-rules
  ```

- Uninstall the packages.

SailSnitch keeps its systemd units simple so that it cannot hold up the boot. If the phone still does not reach the home screen, hold volume up at the Jolla logo to get the boot menu and choose Recovery Mode. Recovery Mode gives a root shell over USB. Mount the phone's root file system there and delete these two links in it, then boot normally and uninstall:

```
/etc/systemd/system/multi-user.target.wants/sailsnitchd.service
/etc/systemd/user/post-user-session.target.wants/sailsnitch-agent.service
```

## Repository layout

| Directory | Content |
|-----------|---------|
| `daemon/` | `sailsnitchd`, the OpenSnitch daemon fork. [daemon/UPSTREAM.md](daemon/UPSTREAM.md) lists every change from upstream |
| `agent/` | `sailsnitch-agent`, the session agent |
| `app/` | The Silica app |
| `proto/` | The gRPC protocol between daemon and agent, kept wire compatible with OpenSnitch |
| `packaging/` | RPM specs, systemd units, install helpers and the Go RPM build script |
| `tools/` | Device probe tools and a `clang-tidy` wrapper for the app |

## Status

Version 0.1.0. Early, and tested on one phone. Expect rough edges, and keep the recovery steps above at hand the first time you turn the firewall on.

## Roadmap

1. **Native apps.** Done in 0.1.0.
2. **Android apps.** Prompts and rules for AppSupport apps, named by their Android package. Not started.
3. **Hardening and release.** An optional fail-closed mode, tests with VPNs, tethering, QUIC, DNS over HTTPS and IPv6-only networks, battery measurements, and published packages.

## License and credits

SailSnitch is free software under the GNU General Public License, version 3 or (at your option) any later version (`GPL-3.0-or-later`). See [LICENSE](LICENSE).

The daemon and the protocol are a fork of [OpenSnitch](https://github.com/evilsocket/opensnitch) v1.8.0 by Simone Margaritelli, Gustavo Iñiguez Goia and the OpenSnitch contributors, which is licensed under the same terms. Their copyright notices stay in the files they wrote. SailSnitch reuses their rule engine, DNS handling and protocol, which is a large part of the hard work.
