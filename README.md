# SailSnitch

Interactive outbound / inbound application firewall for Sailfish OS 5 on the Jolla Phone 2026.

## Components

| Directory | Content |
|-----------|---------|
| `daemon/` | `sailsnitchd`, a fork of the OpenSnitch daemon. See [daemon/UPSTREAM.md](daemon/UPSTREAM.md) |
| `proto/` | gRPC protocol shared by the daemon and the agent |
| `tools/probe/` | Phase 0 device probe tools |

## License

SailSnitch is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version (`GPL-3.0-or-later`). See [LICENSE](LICENSE).

The daemon is derived from [OpenSnitch](https://github.com/evilsocket/opensnitch), which is licensed under the same terms.
