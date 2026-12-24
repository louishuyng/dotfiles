# Write native helpers in Blood

Proposed on 2026-12-24 for the dotfiles owner, who asked for Blood wherever it can
replace something, with Rust or Go as the other choices over shell, JavaScript,
TypeScript and Swift.

## Context

`dotbin`, the status helper that tmux and SketchyBar fork every few seconds, was
written in Rust, with shell copies of four commands as a fallback. Scripts and shell
configs called `jq`, `fd`, `rg --files` and `du`.

## Decision

- `dotbin` lives in `blood/dotbin`, pinned to toolchain 0.0.21. Its shell copies and
  the light theme's `cpu.sh` and `ram.sh` are gone.
- Configs call `bjq`, `bfd`, `bgrep --files` and `bdu`. Text search stays on ripgrep
  and scripts keep awk; the [measurements](../performance/blood-2026-12-24.md) say why.
- `dotbin` keeps calling `/usr/bin/curl` for usage APIs. Blood's own TLS has not been
  audited, and those requests carry OAuth tokens.
- Bootstrap stays in Bash. It runs before any compiler exists on a new machine.

## Trade-offs

- **Blood is pre-alpha.** Releases before 1.0 may break source, so an upgrade means
  changing the pin and running `blood test`. Rust would not have this cost, and ran at
  the same speed.
- **No fallback.** Without `dotbin`, tmux status segments stay empty. The `tmux` and
  `desktop` bootstrap tasks build it.
- **Debian has no packages for the tools.** Bootstrap links the original commands under
  the Blood names there.
