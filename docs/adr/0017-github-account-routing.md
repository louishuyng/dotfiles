# Route GitHub Commands by Origin

Agents can inherit a read-only token without running Fish. Folder rules also miss worktrees. Use the [ghx launcher](../../scripts/ghx) and [dotbin router](../../blood/dotbin/ghx.blood) instead of changing the active gh account across concurrent sessions.

Run `ghx doctor` inside the checkout. It checks the single origin push URL, API login, repository role and, for SSH, the greeting from the configured host. It does not push or check branch protection. HTTPS pushes use gh as the credential helper for that invocation. SSH pushes keep their existing keys.

Muỗi and Raycast launch the same [Approve PRs command](../../raycast/approve-prs.sh). Like `ghx approve URL...`, it accepts a message containing multiple HTTPS pull request links. It ignores prose and unrelated links, strips suffixes such as `/changes`, and sends one real review per distinct PR in order. Each PR uses its repository’s account, not the current folder. A failed review does not stop later reviews. A failed batch or a message with no PR links returns a nonzero status.

The git bootstrap task links `tools/ghx` at `~/.config/ghx`. On first setup, copy [config.example.toml](../../tools/ghx/config.example.toml) to `~/.config/ghx/config.toml` and edit that ignored file. Keep organization names, SSH aliases and account names there. Use one double-quoted value per line and whole-line comments. Exact repository routes take priority over `host/owner/*`, then `host/*/*`. Owner and repository routes ignore case. SSH aliases match exactly. A missing token file or wrong login stops that operation without trying another account.

For a separate project token, add an account above `[routes]` and the corresponding line inside the existing routes table. Store only the file path in Git. Keep the token outside the checkout, readable only by your user. Omit `token_file` to use the named gh login. This selects API and HTTPS credentials, not SSH keys.

```toml
[accounts.project]
host = "github.com"
user = "example-user"
token_file = "~/.secrets/project"

[routes]
"github.com/example-team/project" = "project"
```

For custom SSH addresses, map `"user@alias/owner"` to the API hostname under `[ssh]`. Standard `git@github.com` and `git@*.ghe.com` addresses need no alias.

Use `ghx gh repo view --json viewerPermission` or `ghx gh pr list` to read. After approval, `ghx git push -u origin HEAD` pushes the current branch under its own name. Use `ghx gh pr create` after pushing. Unknown destinations and multiple push URLs stop the command.

The [shared instructions](../../ai/AGENTS.md) guide agents that load them. This does not intercept plain git, gh, or a host's own GitHub integration. Rebuild [dotbin](../../blood/README.md) after changes.
