# Run the Agent Hub server in Blood

Accepted on 2026-12-24. The dotfiles owner prefers Blood over Go and chose to port the whole
server, not only its pages. This replaces [the Go server](0014-agent-hub-server-in-go.md).

## Decision

- The server is [`ai/agent-hub/server`](../../ai/agent-hub/server/package.blood), built to the same
  `~/.local/bin/agent-hub`. Commands, HTTP API, files and login services are unchanged.
- Its libraries (`http`, `toml`, `yaml`, `bsqlite`) are Blood's own, pinned in `package.lock`.
- HTTPS stays with `git` and the agents' own programs. Blood's TLS has not been audited.
- [tests/agenthub](../../tests/agenthub/world_test.go) builds the last Go server from Git history and plays
  the same requests against both, on two copies of a temporary home. Every reply and file must match.

## What differs on purpose

- Files that are not valid UTF-8 are refused instead of repaired, so no byte is lost.
- Requests with odd `Host`, `Origin` or percent escapes, and JSON nested over 1,000 levels, are refused earlier.
- A key written twice in a `vendor.json` counts once, with its last value. Go refused the file.
- The usage cache is rebuilt once after the switch.

## Trade-offs

- **Blood is pre-alpha**, and this service rewrites the configuration of every agent. The parity suite,
  the backups before each write and the crash journal are what makes that acceptable.
- **More memory after reports**: 173 MiB instead of 134. It starts with 10 instead of 29.
- **Pages load faster, reports do not.** See the
  [measurements](../performance/agent-hub-2026-12-24.md#go-to-blood).
- **Go is no longer needed** to install Agent Hub, only to test it.
