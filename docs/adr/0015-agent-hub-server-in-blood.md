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

## Accepted update: the pages in Blood

On 2026-12-24 the owner chose to drop React, TypeScript, Vite, Tailwind and npm from Agent Hub. The
server renders the same seven pages itself, from [`server/pages`](../../ai/agent-hub/server/pages/shell.blood)
and one stylesheet, [`public/hub.css`](../../ai/agent-hub/public/hub.css). The JSON API is unchanged.

- **No script runs.** Filters are links and GET forms, actions are POST forms, and an editor, a
  review or a sync preview is a page of its own. Pages forbid scripts and inline styles in their
  `Content-Security-Policy`.
- **Forms have the guards of the API**: a local `Host`, the same `Origin`, 3 MB, a fixed list of
  actions, and the token, which a form carries as a hidden field. Pages send
  `Referrer-Policy: same-origin`, because `no-referrer` makes browsers post `Origin: null`.
- **A success answers 303.** The next page shows its message once, found by a random key, so an
  address cannot put words on a page.
- **A draft keeps the revision it started from** through its review, so a stale save is refused.

What this costs: no warning before leaving an unsaved text, no search while typing, and a filter
needs its **Apply** button. If one of these is missed, reconsider a small script for that page and
allow it by hash, instead of bringing the build back.
