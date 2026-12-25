# Agent Hub: manage LX14-AI-Skills locally

Open **http://agent-hub.localhost:1355** to manage this Mac's agent setup. This runbook is for the dotfiles owner: use it to rebuild the app, inspect its background services, and restore configuration.

**LX14-AI-Skills** is the repository library at [`ai/skills`](../skills). Its [`manifest.json`](../skills/manifest.json) defines the enabled set. Codex Desktop consumes this library; its discovered catalogue does not define the shared source.

A [Blood](https://blood-lang.org) server, one binary at `~/.local/bin/agent-hub`, reads and writes the agent files and renders the pages, which run no script. There are seven: **Dashboard** (recorded activity), **Agents** (detected tools and their capabilities), **Skills**, **Hooks**, **MCP servers**, **Plugins**, and **Instructions**. Daily and Monday-based weekly metrics come from Codex, Claude Code, OpenCode v2, and Pi history. The Agents page lists installed tools first; the rest of the 21-tool catalogue is collapsed below it.

## Run and update

Requires macOS, the Blood toolchain that [`server/package.blood`](server/package.blood) pins, Node 24+ (for Portless), Portless, and Codex CLI with app-server support.

```sh
cd ~/.dotfiles/ai/agent-hub/server
blood pkg fetch
blood build hub.main --release -o ~/.local/bin/agent-hub.new
mv -f ~/.local/bin/agent-hub.new ~/.local/bin/agent-hub
agent-hub setup
agent-hub service install
agent-hub service status
```

Two user LaunchAgents start the isolated Portless proxy and compiled application at login. Both restart after failures. The proxy binds loopback on port 1355 and uses its own state directory; other Portless apps retain their settings. Rebuild after source changes, then run `agent-hub service restart`. Every command takes the repository from `-root`, which defaults to `~/.dotfiles`; `agent-hub -h` lists them.

To use **http://agent-hub.localhost** without a port, run `agent-hub service clean-url` in Terminal and enter your macOS administrator password when Portless requests it. This installs Portless's system startup service on loopback HTTP port 80, replaces the user proxy, and keeps the application running under your user at login. It requires an available port 80 and refuses to replace a system Portless service using another state directory. Subsequent installs preserve the clean URL. Uninstalling this system proxy also requires administrator authorization. No TLS certificate is installed.

Setup reads the repository manifest and applies its global enabled set before installing the service. The dotfiles bootstrap runs the same build/setup/service sequence with `bash bootstrap/bootstrap.sh --tasks agent_hub` (use the wrapper's `--help` for platform/preview flags).

The pages are in [`server/pages`](server/pages/shell.blood). Style, fonts, icons and logo are in
[`public`](public/hub.css), which the server reads from the repository: a change there needs only
`agent-hub service restart`. To try a build beside the running service, start it on a temporary home:

```sh
blood build hub.main --release -o /tmp/agent-hub
trial=$(mktemp -d)
mkdir -p "$trial/.dotfiles/ai/agent-hub"
cp -R ~/.dotfiles/ai/skills "$trial/.dotfiles/ai/"
cp -R ~/.dotfiles/ai/agent-hub/public "$trial/.dotfiles/ai/agent-hub/"
HOME="$trial" PORT=4399 /tmp/agent-hub serve
```

## Shared skills and configuration

Use **MCP servers** and **Hooks** to add, edit, enable, disable, or remove shared
MCP servers and shared hooks. The source of truth is
[`ai/config/shared-setup.json`](../config/shared-setup.json). The page links to
the existing shared skill library and shows per-agent MCP/hook sync results.
Cursor joins through `~/.cursor` detection; installing its CLI is unnecessary.

Saves sync immediately. Startup and the 60-second maintenance loop apply source
edits and include newly detected supported agents. New skills and enablement
changes also activate skill sharing automatically. Native conflicts remain
untouched and appear as blocked targets. Additional native servers prevent a
verified shared set; import compatible entries explicitly from the page.

Computer control comes from the shared `cua-driver` stdio server ([Cua Driver](https://cua.ai/docs/cua-driver)). The **Agents** page shows **Computer control: On** for an agent when that server is enabled and the agent's MCP sync is verified. The bootstrap `agent_hub` task installs `/Applications/CuaDriver.app`; run `cua-driver permissions grant` once to switch on Accessibility and Screen Recording.

Shared servers support stdio commands and Streamable HTTP endpoints. Native-only
options and environment interpolation require manual setup and appear as
incomplete parity. Shared command hooks map supported tool-use and completion
events; prompt-submit exists for Claude, Codex, and Grok Build. Approval-request events exist for Claude and Codex only. Grok ignores hook stdout, so context policies are also written to `~/.grok/rules/agent-hub.md`. ADHD, Ponytail, and the conditional `ui-frontend` workflow default
on. The Hooks workspace stores global defaults and per-agent opt-outs while
keeping one shared body for each hook.
Context hooks run in Codex, Claude, Gemini, Cursor, OpenCode, Pi, omp, and Grok Build, and each one calls the `agent-hub` binary: without it, agents start without the shared context. Commands receive native JSON; they
must handle each runtime's payload and output contract. Unsupported agents and
events remain visible. Restart agents after configuration changes and use their
native tools to check connections, OAuth, and project overrides.

Do not put secrets in repository-owned MCP definitions or hook commands.
Private backups and interrupted-write journals live under
`~/.local/share/agent-hub/shared-backups/` and `shared-pending.json`.
Restart Agent Hub to recover interrupted writes. If recovery reports an external
change, preserve the journal and affected files before repairing the conflict.
Backups contain `changes` entries with each file's `before` and `after` content;
restore only the intended managed section after comparing the current file.
See [the shared setup decision](../../docs/adr/0006-shared-agent-setup.md).

Native Codex plugins remain managed through the app server. Skill creation, edits, and enablement use the repository library and manifest.

The current manifest enables nineteen skills: architect-report, aside-browser, caveman, code-review, diagnosing-bugs, flow, frontend-killer, grill-with-docs, hallmark, i-have-adhd, implement, ponytail, research, retro, to-spec, to-tickets, typesafe-ai, wait-what, and write-doc. Setup moves inactive source folders out of the active library into `~/.local/share/agent-hub/disabled-skills/<timestamp>/` and prints that private recovery path. Future toggles change the manifest; consult it instead of assuming the count stays nineteen.

Use **Skills → Review sync** to preview and apply shared links. Codex's `~/.agents/skills`, Claude's `~/.claude/skills`, OpenCode's `~/.config/opencode/skills`, and configured compatible targets receive exports of the same enabled repository folders. Scripts and relative references stay with each skill. Source edits happen in `ai/skills`, not a tool's plugin cache. Exports use skill names; ambiguous names fail before writing. Sync stages targets, reverses failed swaps, journals interrupted changes, and refreshes managed exports after library changes. Displaced roots are backed up. Bootstrap preserves active Agent Hub links.

A check is **synced** when every enabled skill resolves to the shared library folder and nothing extra is exported there. Native caveats (plugin-bundled skills, missing inventory adapters, native-only MCP options, events an agent cannot run) are listed as notes under the check and do not count as drift; plugin notes offer a one-click disable. An equal export count does not prove an equal runtime skill set. Inspect each enabled-set check, its issues, and its notes after refreshing. Missing, extra, unreadable, or differently resolved folders cause drift. Unsupported native skill sources prevent a verified total. Selected projects can introduce additional skills and require a separate project audit. Restart affected agents after changes, then inspect their native catalogues before claiming exact parity.

Setup suppresses competing global skill sources where supported. OpenCode's explicit vendor roots can override shared files; their configuration is backed up before removal. Pi package registrations use `skills: []`, and old global skill roots are excluded while extensions remain enabled. Claude plugins can bundle skills and hooks: disabling those plugins to remove extra skills also removes their hooks. Obtain owner agreement for that trade-off; keep exact Claude parity unverified while approval or audit remains incomplete.

After the owner accepts the coupled Claude hook removal, `agent-hub setup --strict-plugins` records that consent and disables skill-providing Claude plugins. Without that flag or recorded consent, setup preserves those plugins and reports any resulting mismatch.

Native plugins and hook formats remain separate from the library. Sharing instructions does not provide an unavailable connector or lifecycle runtime. SuperGrok web has no local skill or subscription-usage bridge. Catalogue-only tools use their native application until an adapter exists.

An editor first shows its text, then a review of the changed lines, then saves. Saves validate syntax, reject a file or setup that changed since the editor opened, and preserve symlink targets. A file that mixes line ends or holds a zero byte is read-only, because a browser would change it. Native enablement toggles use supported Codex RPCs or the existing tool's configuration. Restart Claude/OpenCode after plugin changes. Configuration projections expose hooks/registrations instead of whole credential-bearing settings.

## Side questions: Pi and Pitago

After `/reload` or restarting Pi/Pitago, use `/btw:ask <question>` for a
read-only side conversation. [`pi-btw` v0.8.0](https://github.com/dbachelder/pi-btw)
is pinned in [`native-pi-packages.json`](../config/native-pi-packages.json).
Restore the package with `pi install npm:pi-btw@0.8.0`; keep its registration in
object form with `"skills": []` so its bundled skill does not bypass the shared
library. The extension still loads.

Native Pi supports `/btw` with an interactive overlay. Pitago uses the same Pi
backend but requires an inline question, such as `/btw:ask explain this error`;
completed answers appear as transcript notes, not a native Pi overlay. BTW
answers are excluded from future main-agent context unless explicitly injected
with `/btw:inject`. `/btw:clear` resets the side thread.

**`/btw` permits shell commands and file edits.** Use `/btw:ask` for the
structurally restricted read-only tool set. Side questions use the selected
model and credentials and can incur usage charges.

This is a Pi extension, not an Agent Hub-wide command adapter. OMP already
includes a native `/btw` command; do not install a second implementation there.
Other agents need their own native side-question support. Shared skills and
hooks alone cannot provide an isolated parallel conversation.

Verified locally: Pi RPC command discovery and a real model answer as a visible
note; native Pi overlay open/dismiss; Pitago inline answer rendering, 80-column
redraw, and exit 0. Parallel execution during an active main run was not tested.

## Metrics and privacy

Metrics are recorded activity, not a subscription bill. Input totals include cache reads/writes; cache and reasoning are subsets, not extra tokens. Streaming/cumulative records and duplicate response IDs are deduplicated. Subagents stay identifiable. Context shows latest/peak recorded request input as a proxy; it does not claim measured context occupancy. Cost is unavailable unless the source records it, and coverage is shown separately.

The incremental SQLite cache stores metric metadata and file offsets, not prompts or responses. OpenCode's database is opened read-only. Dates use the machine timezone; weeks start Monday. Unsupported schemas, missing history, malformed records, and records above the 16 MB streaming limit produce visible warnings.

The server binds loopback, checks Host and Origin, and requires an in-memory token for writes. A restart makes a new token: a form opened before it is refused, so go back, copy the text and reload. Runtime data lives under `~/.local/share/agent-hub/`: `state.json`, `cache/usage.sqlite`, `skills/`, `backups/`, and `logs/`. Backups contain original configuration and are private local files; do not commit or share them.

## Sweep temporary folders

`agent-hub sweep` lists heavy leftovers directly in `/private/tmp` and this user's macOS temporary folder, and removes nothing. `agent-hub sweep on` lets the running service remove them every hour, and `agent-hub sweep off` stops that. It is off until you switch it on. Removals are permanent and appear in `dev.agent-hub.log`.

An item goes only when it holds 10 MB or more, nothing inside changed for 24 hours, and no process of yours has it open. Items stay when they hold a Git repository, another volume or something unreadable, when they start with `raycast_` (folders of Raycast threads) or `com.apple.`, and when the open files cannot be listed. It is not an agent hook: a stop hook runs after every reply, and agents share these folders, so one agent would remove files another still uses.

## Inspect, restore, and remove

```sh
(cd server && blood test)
go -C ../../tests/agenthub test .
agent-hub service status
agent-hub service restart
```

Inspect `~/.local/share/agent-hub/logs/dev.agent-hub.error.log` and `dev.agent-hub.proxy.error.log` if the URL fails. To restore a document, open it, expand **Backups** under the text, and check the target and time before you confirm.

To undo skill-root sharing, stop the background jobs first, then restore preserved roots:

```sh
agent-hub service uninstall
agent-hub service restore-skills
```

Uninstall removes only the two login services. Configuration, skill sources, backups, and usage data remain. `restore-skills` recovers an interrupted sync journal and refuses to overwrite a root changed outside Agent Hub. It restores shared roots; separately restore native-source suppression settings from their configuration backups and removed repository folders from the private recovery backup. Review those changes before restarting agents.

Login configuration and immediate restart are tested without ending the desktop session. A real logout/login remains an owner check. The usage cache is rebuildable.

See [the accepted architecture decision](../../docs/adr/0003-local-agent-hub.md), [why the server is Blood](../../docs/adr/0015-agent-hub-server-in-blood.md), [its measurements](../../docs/performance/agent-hub-2026-12-24.md#go-to-blood), and [icon attribution](public/icons/ATTRIBUTION.md).

## Repository-owned global configuration

All global settings edited in Agent Hub live under `ai/`: the shared
`ai/AGENTS.md`, hooks in `ai/hooks/<tool>.json`, managed settings in
`ai/config/`, and editable OpenCode plugin implementations in
`ai/plugins/opencode/`. Existing OpenCode paths are compatibility symlinks.
Explicitly selected project instruction files remain in their projects.

Bootstrap and application startup link standalone instruction/hook files and
apply managed JSON sections to native settings. Background reconciliation runs
every 60 seconds. UI saves update both source and runtime immediately, reject
stale revisions, and preserve unrelated native fields. Full native settings and
credentials remain private; only the managed sections enter the repository.
Native plugin packages and vendor-owned hook executables remain in their native
installations. Displaced global files are preserved in the private
`original-global-files/` backup directory.

## Vendored plugins

Manage vendored plugins in **Plugins → Vendored plugins**. Each folder under
`ai/vendor` with a `vendor.json` (repo, tracked ref, pinned commit, copied
folders, linked skill, native plugin IDs) appears there with its linked skill
and native plugin versions. The maintenance loop checks upstream once a day and
only updates the badge. **Update…** clones the chosen branch, tag, or commit
into a temporary folder and lists added, changed, and removed files; nothing
changes until **Apply update**, which swaps the folder and keeps the tracked
ref. **Sync native** installs or updates the Claude and Grok plugins from
upstream's latest version, not the reviewed vendored commit, so it asks first. Preview
rejects upstream symlinks, because agents follow vendored paths. Agent Hub
never commits: review `git diff ai/vendor` first, because vendored prompts run
in every agent. `agent-hub vendor update <name> [ref]` runs the preview and
apply steps from Terminal; it leaves native plugins alone. The `update-vendor`
library skill wraps that command with a review of the diff and each vendor's
checks.
Adding a new vendor still needs a hand-written `vendor.json` and wrapper skill.

## Architecture reports with Diagram Design

The `architect-report` library skill builds one self-contained HTML report:
diagrams, report prose, and a case switcher that dims the parts of each diagram
a scenario does not touch. The diagram rules and check scripts come from
[Diagram Design](https://github.com/cathrynlavery/diagram-design), vendored in
[`ai/vendor/diagram-design`](../vendor/diagram-design) with the pinned commit in
`vendor.json`. Only the skill's `SKILL.md`, `references/`, `scripts/`, three
templates, and the licences are vendored; the example gallery is left out.
`scripts/report_issue.py` is excluded in `vendor.json`: it files issues upstream
from the owner's GitHub account.
Update it from **Plugins → Vendored plugins** or with
`agent-hub vendor update diagram-design [ref]`, then run
`python3 ai/skills/architect-report/scripts/check_report.py ai/skills/architect-report/assets/report.html`
to confirm the shipped template still passes the updated gates.

The `diagram-design` library skill is a pointer to the same vendored folder, so
an agent asked for one standalone diagram reads the vendored `SKILL.md` and
runs its checks. Diagrams inside Markdown stay Mermaid, by `write-doc`.

## Rendered Mermaid with Pretty Mermaid

The `pretty-mermaid` library skill renders Mermaid source to themed SVG, PNG,
or terminal text, for a diagram that must leave Markdown. The renderer is
[Pretty Mermaid](https://github.com/imxv/Pretty-mermaid-skills), vendored in
[`ai/vendor/pretty-mermaid`](../vendor/pretty-mermaid) without its theme
gallery. It needs its npm dependencies: after a fresh clone or an update, run
`npm ci --ignore-scripts` in that folder, then
`node scripts/render.mjs --input assets/example_diagrams/flowchart.mmd --output /tmp/flowchart.svg`
to confirm it renders. `node_modules` is ignored by Git. It supports six
diagram types; a `gantt` stays a Mermaid block.

## Scenes drawn for one page

The [scene-art](../skills/scene-art/SKILL.md) library skill draws one animated
halftone scene for a page's own claim. `architect-report` opens with one, and
`explain-it` and `learn` embed one when the mechanism happens over time. Its
`scene.go` needs Go and Google Chrome to check the frames:
`go run ai/skills/scene-art/scene.go frames ai/skills/scene-art/examples/tank.js /tmp/tank.png`.

## Interactive lessons

[Learn](../skills/learn/SKILL.md) combines the original Learn and Teach references with [Diagram Design](../skills/diagram-design/SKILL.md). Each lesson is one standalone HTML file.

## Shared hook sources and cleanup

In **Hooks → Add hook**, choose **Context text**, **Skill reference**, or
**Command**. Text hooks store instructions in shared configuration. Skill hooks
reference a name from the shared library and load its current `SKILL.md` body,
without running its scripts. Both inject context at session start. Command hooks
run at the selected native event. Review the diff before saving; supported
agents receive the hook and can opt out individually. Expanding a hook shows
its per-agent switches and the exact injected text; **Edit context** edits that
source.

ADHD reads `ai/skills/i-have-adhd/SKILL.md`; Ponytail reads
`ai/skills/ponytail/SKILL.md`. Their global
enabled state and `disabledAgents` lists live in `ai/config/shared-setup.json`.
The shared instructions in `ai/AGENTS.md` contain neither an always-on ADHD output
policy nor a mandatory review rule.

`ui-frontend` is a context-text hook in `ai/config/shared-setup.json`. Its workflow
activates only for tasks that design, build, change, or review UI/frontend work.
It requires the installed `frontend-killer` skill (UI baseline, accessibility,
and motion performance references) and relevant design/stack skills,
then applies the relevant [Front-End Checklist](https://github.com/thedaviddias/front-end-checklist)
rules to frontend changes. Existing checklist skills/MCP tools can supply rules;
otherwise agents read the checklist directly. It does not install integrations,
upload private code, or start a site-wide audit automatically.

Backend-only, database, infrastructure, and unrelated documentation/script tasks
skip design-skill loading and checklist retrieval. Mixed tasks apply the workflow
only to their UI/frontend portion. The short conditional requirement also lives
in `ai/AGENTS.md` for instruction consumers without hook support. Disabling the
hook removes its detailed workflow, not that shared instruction. Context text is
delivered at session start; task scoping is an agent instruction, not runtime
task detection or an enforcement gate.

Copilot CLI and Droid receive the conditional requirement through personal
instructions instead of a shared context hook:
[`~/.copilot/copilot-instructions.md`](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions)
and [`~/.factory/AGENTS.md`](https://docs.factory.com/harness/agents-md).
Agent Hub links both to `ai/AGENTS.md` when their configuration directories
exist, using the existing global-file backup and reconciliation flow.
Their unsupported hook status does not mean those instruction links are absent.
SuperGrok web still has no local instruction-sync bridge.

The shared context runner generates each native output shape. OpenCode uses the
repository `shared-hooks` plugin; Pi uses `ai/hooks/pi-extension.ts`, registered
through `ai/config/native-pi-extensions.json`. omp uses `ai/hooks/omp-extension.ts`,
registered in `ai/config/native-omp.yml`, linked to
`~/.omp/agent/config.yml` by the bootstrap `ai` task. The same task links OMP's
keybindings, MCP config, shared instructions, and skills; it preserves an
existing Agent Hub skills link. Restart omp after restoring a missing extension;
modules absent at startup cannot be loaded into an existing session.

OMP's project-focused `Ctrl+G` and Vim draft editor on `Ctrl+E` also require
`ai/config/native-omp-keybindings.yml` at `~/.omp/agent/keybindings.yml`. It
rebinds the built-in draft editor to `Ctrl+E`, leaving `Ctrl+G` for the shared
extension's Zed project action. See [the OMP keybindings](../README.md#omp-keybindings).

Legacy Superset, Herdr, RTK,
Caveman, and duplicate Crit registrations were removed from the managed native
hook sources. Duplicate Ponytail/ADHD plugin providers are disabled so their
hooks cannot bypass the workspace switches. Pi's old notification
extension is excluded; its file remains available for recovery.
