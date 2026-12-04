# Upstream

`sailsnitchd` is a fork of the OpenSnitch daemon.

| Item | Value |
|------|-------|
| Repository | https://github.com/evilsocket/opensnitch |
| Tag | `v1.8.0` |
| Commit | `b404c4c6316760fa7bc415509d3f8d747f7dc9cc` (2025-12-13) |
| Imported | `daemon/` and `proto/` only |
| License | GPL-3.0-or-later, unchanged |

## How the fork differs

### Module and names

- Module path `github.com/evilsocket/opensnitch/daemon` is renamed to `sailsnitch/daemon`. Rebasing onto a newer upstream needs the same rename in every import.
- Binary `sailsnitchd`, version `0.1.0`, syslog tag `sailsnitchd`.
- Paths move from `/etc/opensnitchd` to `/etc/sailsnitch`. The default UI socket is `unix:///run/sailsnitch/ui.sock`.
- `proto/ui.proto` keeps `package protocol`, so the gRPC service stays wire compatible with OpenSnitch UIs. Only `go_package` changes. The generated `ui.pb.go` and `ui_grpc.pb.go` are committed. Regenerate them with `make` in `proto/` (needs `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`).

### Netfilter queue (CGO-free)

- `netfilter/` is rewritten on the pure-Go `github.com/florianl/go-nfqueue/v2`. The cgo `libnetfilter_queue` binding (`queue.c`, `queue.h`) is removed. The daemon builds with `CGO_ENABLED=0`.
- The queue binds with `NFQA_CFG_F_UID_GID` only. The phone kernel lacks `CONFIG_NETFILTER_NETLINK_GLUE_CT`, so conntrack attributes are never requested.
- Verdicts are set asynchronously. The upstream callback blocked the queue until a worker decided, and the daemon worked around it with a second "repeat" queue (`queue-num + 1`). Both the blocking and the repeat queue are gone.
- A packet that no worker takes in time gets the configured default action. Upstream accepted it.
- The verdict write deadline is 2 s. go-nfqueue shares one deadline between all senders, and a 15 ms deadline made descheduled workers fail their verdicts on the phone.
- `netfilter.UnknownUID` replaces the `0xffffffff` literal in `conman`.

### Firewall

- Only the iptables backend remains, behind the upstream `firewall.Firewall` interface. The nftables backend and `google/nftables` are removed. `firewall.Init` picks a backend from a constructor table, so a new backend only has to implement the interface.
- Interception rules:
  - `mangle OUTPUT`, position 1: `! -o lo -m conntrack --ctstate NEW,RELATED -m owner ! --uid-owner 500000-699999 -j NFQUEUE --queue-num N --queue-bypass`. Android AppSupport uids pass unqueued (Phase 2).
  - `mangle INPUT`, position 1: `-p udp --sport 53 -j NFQUEUE --queue-num N --queue-bypass`. Upstream used `filter INPUT`, where an accept verdict skips the ConnMan input rules. Loopback stays included, because apps resolve through the systemd-resolved stub `127.0.0.53`.
- The rules checker now requires each interception rule to be the first rule of its chain, not only present.
- The conntrack table is no longer flushed when interception starts. Flushing can make ConnMan's `filter INPUT` drop packets of existing connections, including the SSH session. `Internal.FlushConnsOnStart` stays available and defaults to `false`.

### Sailfish identity (new)

- `procmon/sailfish` resolves each connection's process to an identity: a verified sandboxed app (`app:<desktop file id>`), a verified system service (`unit:<name>.service`), or an unverified binary path (`exe:<path>`).
- A sandbox claim is accepted only after checking the firejail sandbox registry, the desktop file `Exec` binary, and the process `exe` or its mapped app binary. Raw `firejail` runs cannot claim an app.
- `conman.Connection.Identity` holds the identity. The rule operand `app.identity` matches its key. The connection log line prints it.

### UI runs unprivileged (new)

The UI is `sailsnitch-agent`, running as the session user, while the daemon runs as root. Upstream trusted the UI with root actions. The fork does not.

- The daemon connects to the UI socket only if `SO_PEERCRED` shows a session uid (100000 to 499999).
- Rule names must match `^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$` in `rule.Deserialize`, `Loader.Add`, `Replace` and `Delete`. Upstream joined the name into `<rules dir>/<name>.json`, so `../` names wrote or deleted any file as root.
- The UI may only enable or disable interception, add, change, enable, disable or delete rules, and change the settings listed in "Settings from the UI". A full `CHANGE_CONFIG` (log file and rules paths), `TASK_START`, `TASK_STOP` and `RELOAD_FW_RULES` are refused. The UI-driven task packages `tasks/nodemonitor`, `tasks/pidmonitor` and `tasks/socketsmonitor` are removed.
- `Connection.Serialize` no longer sends the process environment or working directory, which the session user cannot read for other users' processes. It sends `app_identity`, `app_verified` and `app_permissions` (new `ui.proto` fields 15 to 17).
- New default rule `000-allow-system-services`: allow verified system services (`app.identity` matches `^unit:`).

### Settings from the UI (new)

The SailSnitch app's Settings page changes a few daemon settings through the agent. The UI is still unprivileged, so only these changes are accepted:

- `CHANGE_CONFIG` is accepted again in a restricted form (`ui/settings_change.go`). `Data` must be one JSON object with only these keys:
  - `DefaultAction` (`allow`, `deny` or `reject`): the action while no UI is connected. Saved.
  - `LogLevel` (0 to 4, debug to error). Saved.
  - `ConnectedDefaultAction` (`allow`, `deny` or `reject`): the action while the UI is connected but gives no answer, for example over the question limits. Applied, not saved. Upstream sets this value only from the Subscribe reply.
  - Unknown keys, repeated keys, an empty object, data after the object, and more than 1 KiB are refused. Upstream replaced the whole configuration, including the log file and rules paths, so a UI could make the root daemon write anywhere.
- Saved keys are merged into the configuration file by `config.SaveFields`. Every other key stays as it is. The file is written to a temporary file in the same directory, keeps its mode, and is renamed over the old file. The new configuration applies before the reply.
- **Firewall off persists.** `ENABLE_INTERCEPTION` and `DISABLE_INTERCEPTION` save the new configuration key `InterceptionDisabled`. `firewall.KeepInterception` keeps the choice for every later `Init` and `Reload`, so a daemon restart or reboot leaves interception off. In upstream, interception came back on with every firewall start.
- The iptables backend remembers whether interception is on. Its rules checker and system-rules reload no longer add the interception rules back while interception is off. `CleanRules` removes the rules without changing that state.
- `ClientConfig.IsFirewallRunning` reports whether interception is on. Upstream reported only that the backend was started, so it stayed true after the UI stopped interception.
- `firewall.EnableInterception` and `firewall.DisableInterception` are replaced by `firewall.KeepInterception`.
- The permitted UI actions are a `switch` in `permittedNotification` instead of a map, because the map built an initialisation cycle through the configuration reload.

### Concurrent questions (new)

Upstream asked the UI one question at a time. While a question was open, every other connection without a matching rule got the default action without a question (`uiClient.GetIsAsking()` in `acceptOrDeny`). One app that kept retrying starved the questions of every other app. The fork replaces this with the `asking` package:

- A question is keyed by app identity, protocol, destination (host, else IP) and port. The agent coalesces its prompts by the same fields.
- Questions with different keys are open at the same time. Each runs in its own goroutine, so a worker never waits for the UI and the verdict path never blocks.
- A connection with the key of an open question is held, and gets that question's verdict when the answer arrives. It never gets the default action while its question is open. An unanswered question gives the default action to every connection it holds.
- Limits (`asking.DefaultLimits`): 32 open questions, 4 per app, 16 held connections per question, and remembered decisions for 1024 sockets. Over the question limits, a connection gets the default action, as upstream did while busy. Over the hold limit, the repeat is dropped without a log line; the held connection still gets the answer, and the app retries.
- Every held packet gets its verdict when `ui.Client.Ask` returns, which is at most `questionTimeout` (120 s) after the question opened.
- Each settled socket (protocol, source IP and port, destination IP and port) keeps its decision for 2 minutes, so the SYN retransmissions of an answered connection get the same verdict without a new question. This includes "once" answers and the default action of an unanswered question. A new socket is asked again.
- The answer rule is kept (added, and saved when it lasts always) before the held connections are released. The socket decisions are remembered before the question closes. A question that opens after another settled checks the rules again first, so a rule kept meanwhile answers it without a new prompt.
- `acceptOrDeny`, `GetIsAsking` and `SetIsAsking` are removed. The packet decision code moved from `main.go` to `packet_decision.go` and `questions.go`.
- `ui.Client.Ask` reads the gRPC client under the client lock and `connect` sets it under the lock, because questions now run concurrently with the reconnect poller.

### Removed subsystems

These cannot run on Sailfish OS 5.2 and were dead code there:

| Removed | Reason |
|---------|--------|
| `procmon/ebpf`, `core/ebpf.go` | Needs the OpenSnitch eBPF objects, which are not built or shipped |
| `dns/ebpfhook.go` | Same, and it used cgo for `dlinfo` |
| `procmon/audit` | No `auditd` on the phone |
| `dns/systemd` | Uses the `io.systemd.Resolve.Monitor` varlink API from systemd 252; the phone runs systemd 238 |
| `tasks/iocscanner` | Runs yara and dpkg based scanners; not applicable and a large attack surface |
| `data/init` | Packaging moves to `packaging/` (M5) |

`proc` is the only process monitor method. Any other configured method logs a warning and falls back to `proc`.

### Fixes in upstream code

- `go vet` and `staticcheck` are clean. This includes deprecated APIs (`io/ioutil`, `golang.org/x/net/context`, `github.com/golang/protobuf/jsonpb`, `grpc.Dial`, `grpc.WithInsecure`), capitalised error strings, and unused code.
- Dependencies are current: gRPC 1.85, protobuf 1.36, Go 1.27.
- `ui/alerts.go`: kernel event alerts with a process panicked on a wrong type assertion; alerts are no longer copied by value.
- `rule.Create` copies only the operator definition, so rules no longer share a compiled operator and its lock.
- `procmon`: the events cache stores `*Process` and really updates `LastSeen` on lookup.
- `procmon.GetInodeFromNetstat` no longer takes an entry argument that it overwrote.
- A connection log line at INFO level for every new connection: protocol, pid, uid, executable, destination, action, and rule. Command lines and environment are not logged.
- Flaky tests: `procmon` cache test state leaked between runs; the task manager test logged after it finished.
- The `ui` client tests started the real iptables backend. Where iptables was installed but the tests did not run as root, the interception rule failed and `log.Fatal` ended the whole test binary; as root, the tests would have changed the host firewall. Their configurations now name a backend that does not exist (`test-no-firewall`), so the firewall reload only logs an error.

### Packaging and the hardened unit (new, M5)

- **`-remove-interception-rules`** (`leftover_interception.go`, `firewall/leftovers.go`, `firewall/iptables/leftovers.go`): deletes every copy of the two interception rules for the configured queue in both families, then exits. `sailsnitchd.service` runs it as `ExecStopPost`, and the package runs it in `%preun`, so no NFQUEUE rule survives a crash or an uninstall. If the configuration cannot be read, it uses the shipped queue 0 with bypass.
- **Shipped configuration:** `InterceptionDisabled: true` (the user's decision: the firewall stays off until it is switched on in the app) and `DefaultAction: allow`.
- **Process event monitor:** upstream always called `setns` into the network namespace of pid 1. The hardened unit has no `CAP_SYS_ADMIN` and sets `RestrictNamespaces=yes`, so this failed with `operation not permitted`. `netlink/procmon/initnamespace.go` now switches only when the daemon is in another namespace. The monitor still does not start on the Jolla Phone 2026: its kernel has `CONFIG_CONNECTOR` unset, so the proc connector socket fails with `protocol not supported` with or without hardening. The connector is optional: the daemon falls back to `/proc` scanning, and identity resolution uses sock_diag and `/proc`.

### Vanilla firewall backup and restore (new, M5b)

The daemon package saves `iptables-save` and `ip6tables-save` at first install in `/var/lib/sailsnitch/vanilla-firewall/`. The app's setup page compares the live firewall with this backup and can restore it. Three new UI actions do this (`proto/ui.proto` values 15 to 17), and they join the allowlist in `permittedNotification`:

- `FIREWALL_BACKUP_STATUS`: replies with a JSON report.
- `REMOVE_FROM_FIREWALL`: switches interception off and saves that (`InterceptionDisabled`). It then deletes the interception rules, the system rules chains, and every leftover copy of the interception rules (`firewall.RemoveOwnRules`). It replies with the report.
- `RESTORE_FIREWALL_BACKUP`: refused while interception is on, while any SailSnitch rule or chain is live, and when the backup holds a SailSnitch rule. It runs `iptables-restore -w` and `ip6tables-restore -w` with the backup on stdin, then `systemctl restart connman.service`, so that ConnMan builds its own `connman-*` chains again. It replies with the report.

Package `firewall/vanilla`:

- **`ParseDump`** reads an iptables-save dump strictly (tables, chain declarations, `-A` rules, `COMMIT`; anything else is refused; at most 1 MiB). It keeps only the chain names, policies and rule counts, and counts SailSnitch entries: `opensnitch-filter*` chains, rules in or jumping to them, and NFQUEUE rules for the configured queue.
- **`BackupDir.Load`** reads the backup only if the directory and files are owned by root, not writable by group or others, regular files (opened with `O_NOFOLLOW`), and within the size limits. The origin file must hold a valid save time and OS version.
- **`ReportJSON`** sends the UI the backup's save time and OS version, the interception state, the number of SailSnitch entries, totals per family, and the chains that differ (table, chain name, policy, rule count on each side). It never sends rule text. A chain name with 12 hex digits in a row, or 6 hex pairs with separators, is replaced by `nameHidden: true`, because it may hold a hardware address.
- The tools' error output is not passed on, because iptables may quote rule text.
