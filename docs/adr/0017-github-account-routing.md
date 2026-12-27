# Route GitHub Commands by Origin

Agents can inherit a read-only token without running Fish. Folder rules also miss worktrees. Use the [ghx launcher](../../scripts/ghx) and [dotbin router](../../blood/dotbin/ghx.blood) instead of changing the active gh account across concurrent sessions.

Run `ghx doctor` inside the checkout. It checks the single origin push URL, API login, repository role and, for SSH, the greeting from the configured host. It does not push or check branch protection. HTTPS pushes use gh as the credential helper for that invocation. SSH pushes keep their existing keys.

| Host and owner | Expected login | Source |
| --- | --- | --- |
| github.com/louishuyng | louishuyng | gh account |
| github.com/regask, including the github.com-regask SSH alias | louishuyng-regask | ~/.github_token |
| omniyatgroup.ghe.com/omniyat-collection or louis-consult | louis-consult | gh account |

Use `ghx gh repo view --json viewerPermission` or `ghx gh pr list` to read. After approval, `ghx git push -u origin HEAD` pushes the current branch under its own name. Use `ghx gh pr create` after pushing. Unknown destinations and multiple push URLs stop the command.

The [shared instructions](../../ai/AGENTS.md) guide agents that load them. This does not intercept plain git, gh, or a host's own GitHub integration. Rebuild [dotbin](../../blood/README.md) after changes.
