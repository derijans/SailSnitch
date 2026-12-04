# SailSnitch

SailSnitch is an interactive outbound application firewall for Sailfish OS, in the spirit of [OpenSnitch](https://github.com/evilsocket/opensnitch). When an app opens a connection that no rule covers, you get a notification. Allow or deny it, once, for a while, or for good, and SailSnitch keeps the answer as a rule.

I wrote it for my own Jolla Phone 2026, where it works for native Sailfish apps. Android apps are not filtered yet.

## How it works

- **`sailsnitchd`** is a fork of the OpenSnitch daemon and runs as root. An NFQUEUE rule in iptables `mangle OUTPUT` sends the first packet of each new connection to it. The daemon finds the app behind the socket and checks the rules.
- **`sailsnitch-agent`** runs in your session. It shows the notification with Allow and Deny buttons and turns answers into rules.
- **The SailSnitch app** has Prompt, Rules, Connections, Settings and Setup pages. Tapping the notification opens the Prompt page with the full set of choices.

Apps are identified by their sailjail (firejail) sandbox, for example `app:sailfish-browser`. The daemon checks each sandbox against the app's desktop file, so a program cannot pass itself off as another app. System services show as `unit:connman.service`, and anything else as an unverified binary path such as `exe:/usr/bin/curl`.

## Requirements

- Jolla Phone 2026 with Sailfish OS 5.2.0.22 or later
- Developer mode, for root access with `devel-su`

## Build

You need a Linux host with the [Sailfish SDK](https://docs.sailfishos.org/Tools/Sailfish_SDK/) and its `SailfishOS-5.1.0.11-aarch64` target, Go 1.27.4 or later, `make`, `rpmbuild` and `aarch64-linux-gnu-strip`. In a checkout:

```sh
sh packaging/build-go-rpms.sh . "$HOME/rpmbuild-sailsnitch"
sfdk -c target=SailfishOS-5.1.0.11-aarch64 -c specfile=packaging/rpm/sailsnitch.spec build
```

This gives `sailsnitch-daemon` and `sailsnitch-agent` in `~/rpmbuild-sailsnitch/RPMS/aarch64/`, and the app in `RPMS/`.

## Install

Copy the three RPMs to the phone and install them as root:

```sh
devel-su
pkcon -y -p install-local sailsnitch-daemon-*.rpm sailsnitch-agent-*.rpm sailsnitch-0*.rpm
```

Restart the phone once, so that your session joins the new `sailsnitch` group. Then open SailSnitch. The Setup page walks you through the rest. The firewall stays off until you tap "Turn the firewall on" there.

Unanswered prompts get the defaults from Settings: deny, for 12 hours, for this app.

## Uninstall

```sh
devel-su
pkcon -y -p remove sailsnitch sailsnitch-agent sailsnitch-daemon
```

This removes every SailSnitch rule, file and setting.

## Firewall backup

The first install saves the phone's iptables and ip6tables state. The Setup page (also in the Settings pull-down menu) compares the live firewall with it, can remove SailSnitch from the firewall, and can restore the backup. A restore restarts ConnMan, so the network, an active VPN or tethering may drop for a moment.

## If the network stops working

Switch the firewall off in Settings. Without the app, run as root:

```sh
systemctl stop sailsnitchd
```

Stopping the daemon removes its rules. If the phone does not reach the home screen, hold volume up at the Jolla logo, choose Recovery Mode, and delete these links from the phone's root file system:

```
/etc/systemd/system/multi-user.target.wants/sailsnitchd.service
/etc/systemd/user/post-user-session.target.wants/sailsnitch-agent.service
```

## Roadmap

1. **Native apps.** Done in 0.1.0, tested on a Jolla Phone 2026 with Sailfish OS 5.2.0.22.
2. **Android apps.** AppSupport traffic passes unfiltered today. Planned: prompts and rules per Android package.
3. **Fail-closed mode.** Today connections pass while the daemon is stopped or still starting at boot.
4. **Wider testing.** VPNs, tethering, QUIC, DNS over HTTPS, IPv6-only networks, battery use, and more sandboxed apps.
5. **Packages.** Published RPMs.

## License

`GPL-3.0-or-later`, see [LICENSE](LICENSE).

The daemon and protocol are a fork of [OpenSnitch](https://github.com/evilsocket/opensnitch) v1.8.0 by Simone Margaritelli, Gustavo Iñiguez Goia and contributors, under the same license. Changes from upstream are listed in [daemon/UPSTREAM.md](daemon/UPSTREAM.md).
