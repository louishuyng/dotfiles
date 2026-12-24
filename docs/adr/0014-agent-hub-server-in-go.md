# Run the Agent Hub server in Go

Superseded on 2026-12-24 by [the Blood server](0015-agent-hub-server-in-blood.md).

Accepted on 2026-12-24. The dotfiles owner asked for the port, preferring Blood, Rust or
Go over shell, JavaScript, TypeScript and Swift. It replaces the Node server in
[ADR 0003](0003-local-agent-hub.md).

## Decision

- One binary, `~/.local/bin/agent-hub`, is the web server, the setup and service
  commands, the vendor updater, and the program behind every native context hook.
- The HTTP API, the files under `~/.local/share/agent-hub` and the login service labels
  are unchanged, so the UI and an existing installation carry over.
- The UI stays in React. The Pi, omp and OpenCode extensions stay in JavaScript or
  TypeScript because their hosts load nothing else; they ask the binary for the text.
- Three libraries: TOML, YAML and SQLite (`modernc.org/sqlite`, which needs no C
  compiler). Comment-preserving JSON edits are our own code, because no Go library
  matched the edits the UI already makes.

## Why Go

Blood is pre-alpha, and this service rewrites the configuration of every agent. Rust
would work too, but the job is files, HTTP and child processes, which Go's standard
library covers with fewer dependencies.

## Trade-offs

- **Faster and smaller.** As a login service, usage reports take 14 to 18% of the time
  and memory after them falls from 884 to 220 MiB.
  See the [measurements](../performance/agent-hub-2026-12-24.md).
- **A build step.** Source changes need `go build` and a service restart, and Bootstrap
  now needs Go as well as Node.
- **Hooks depend on the binary.** If it is missing, agents start without the shared
  context. The `agent_hub` bootstrap task builds it.
