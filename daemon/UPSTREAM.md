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
