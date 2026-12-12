---
name: update-vendor
description: Update the third-party skills vendored in ~/.dotfiles/ai/vendor (diagram-design, egm, pretty-mermaid) to a newer upstream commit, review what changed, and run each vendor's checks. Use when the user asks to update, bump or refresh a vendored skill or plugin, or asks whether a vendor is behind upstream.
disable-model-invocation: true
---

# Update vendor

Vendored prompts and scripts run in every agent. An update is a code review of
someone else's change, then a check that the skills built on it still work.
Never commit; the user reviews first.

Work in `~/.dotfiles`. Each folder in `ai/vendor` has a `vendor.json`: `repo`,
tracked `ref`, pinned `commit`, the `include` list, and the library `skill`
that points at it.

## Steps

1. **See what is behind.** For each vendor, or the one the user named:

   ```sh
   git ls-remote -- <repo> <ref>
   ```

   Compare with `commit` in `vendor.json`. Report the vendors that are current
   and stop if none is behind.

2. **Start clean.** `git status --short ai/vendor` must be empty for the vendor
   you update, so the diff in step 4 is only upstream's change. If it is not,
   stop and say what is there.

3. **Update one vendor at a time.** From `ai/agent-hub`:

   ```sh
   node scripts/vendor.mjs update <name> [ref]
   ```

   It clones upstream, lists added, changed and removed files, swaps the
   folder and rewrites `vendor.json`. It does not commit. `Upstream no longer
   has <item>` means the `include` list or the wrapper skill is out of date:
   stop and report it.

4. **Review the diff.** Read `git diff ai/vendor/<name>` and every new file in
   full. Report, in this order:
   - new or changed instructions to the agent: what it is told to do, ask,
     install or send, and anything that widens when the skill triggers;
   - scripts: new network calls, shell commands, installs, or writes outside
     the output path;
   - changes that break what our skills rely on: a renamed file, section
     number, script or flag that a wrapper or a skill in `ai/skills` names.
     Search `ai/skills` for the vendor's path to find them.

   If anything in the first two looks unsafe, roll back (below) and report.

5. **Run the vendor's checks.**

   | Vendor | Check |
   | --- | --- |
   | `diagram-design` | `python3 ai/skills/architect-report/scripts/check_report.py ai/skills/architect-report/assets/report.html`. Confirm `references/primitives-core.md` and `references/layout-budget.md` still exist; `under-the-hood` reads them. |
   | `pretty-mermaid` | In the vendored folder: `npm ci --ignore-scripts`, because the update removed `node_modules`. Then render `assets/example_diagrams/flowchart.mmd` to SVG and to `--format ascii` in a temporary folder; both must succeed. |
   | `egm` | No script. Confirm the `agents/`, `resources/` and `docs/` paths the wrapper names still exist. Native Claude and Grok plugins are separate: they install upstream's latest, so leave them unless the user asks. |

6. **Fix the wrappers** if step 4 or 5 found a broken reference, and update
   the vendor's section in `ai/agent-hub/README.md` if a command or limit
   changed.

7. **Report**: old and new commit, files changed, what the review found, each
   check with its result, and what you did not check. Leave the changes
   unstaged.

## Roll back

```sh
git checkout -- ai/vendor/<name> && git clean -fd ai/vendor/<name>
```

`git clean` deletes untracked files in that folder, `node_modules` excluded
only because it is ignored. Run it only on the vendor you just updated, after
step 2 confirmed the folder was clean.

## Add a vendor

Not this skill's job, but the path is short: write `ai/vendor/<name>/vendor.json`
by hand with an empty `commit`, run step 3 with a reviewed commit as `ref`,
then add a wrapper skill in `ai/skills` and its name to `ai/skills/manifest.json`.
