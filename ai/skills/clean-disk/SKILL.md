---
name: clean-disk
description: Find what fills this Mac and nobody uses any more, such as old agent worktrees, heavy leftovers of coding-agent sessions, logs that were never switched off, build caches and Docker leftovers, then delete only what the user picks. Use when the user asks to clean the disk, free space or remove old worktrees or logs, or arrives from the bar's `clean` button.
---

# Clean disk

Measure, show, ask, delete, measure again. **Delete nothing before the user has
picked it from your list in this conversation.** A request to "clean everything"
means "show me everything": still show the list and wait for the answer.

## 1. Measure

Only read in this step. Start with the space that is free, and keep the number:

```sh
diskutil info / | grep -E 'Container (Total|Free) Space'
```

Look in each group. Skip a path that does not exist, and size folders with
`du -sh`. For anything not listed here, run
`du -xhd 1 ~ ~/Library "$HOME/Library/Application Support" 2>/dev/null | sort -rh | head -30`
and follow what is large and unexplained.

| Group | Where | It is unused when |
| --- | --- | --- |
| Worktrees | `~/.raycast-agents/worktrees`, `~/.cursor/worktrees`, `~/.codex/worktrees`, and `git worktree list` in every repository they belong to | It passes all the checks in step 2 |
| Agent sessions | `~/.claude/projects`, `~/.codex/sessions`, `~/.cursor/projects`, `~/.pi/agent/sessions`, `~/.omp`, `~/.grok`, `~/.local/share/opencode`, `~/Library/Application Support/com.raycast.agents/ai` | Nothing in the session changed for 30 days and no process has it open |
| Agent scratch files | `/private/tmp`, `$TMPDIR` | `agent-hub sweep` lists it. That command only prints; the hourly sweep removes these by itself when it is on |
| Logs | `~/Library/Logs`, `/opt/homebrew/var/log`, `~/.local/share/agent-hub/logs`, and `*.log` over 50 MB in the home folder | See step 3 |
| Build output | `node_modules`, `target`, `.next`, `dist`, `.venv` in projects with no commit and no changed file for 60 days | The project can make it again |
| Tool caches | `~/.cache`, `~/Library/Caches`, `brew cleanup -n`, `npm`, `pnpm`, `uv`, `go`, and old toolchains in `~/.blood`, `~/.rustup`, `mise ls` | The tool downloads it again |
| Docker | `docker system df -v` | An image that no container uses, or build cache |
| Downloads and Trash | `~/Downloads`, `~/.Trash` | Never your call: name the largest files |

## 2. Check each worktree

A worktree can hold the only copy of someone's work. Offer one for removal only
if all of these hold, and list the others as "kept" with the reason:

```sh
git -C "$path" status --porcelain                         # prints nothing
git -C "$path" log --oneline HEAD --not --remotes         # prints nothing: every commit is on a remote
git -C "$path" stash list                                 # shared by the repository: report it, never drop it
lsof +D "$path" 2>/dev/null | head                        # prints nothing: no process works there
```

Also keep a worktree whose thread is still open or pinned, or that changed in the
last 7 days. Ignored files are not in `git status`: run
`git -C "$path" status --porcelain --ignored` and name any `.env` or data file.

## 3. Check each log

For a log that is large or still grows, find who writes it with `lsof "$file"`,
and the setting that turned it on, such as a debug flag or a launchd
`StandardOutPath`. Deleting a file that a process has open frees nothing. Offer
to switch the logging off first, then to empty the file in place with
`: > "$file"`.

## 4. Show the list and ask

Give one table, largest first, numbered: what it is, its size, when it was last
used, and what is lost when it goes. Put it in three groups:

1. **Safe**: comes back by itself, such as caches, build output and unused images.
2. **Gone for good**: sessions, worktrees, logs. Say what each one holds.
3. **Kept**: what looked unused and is not, with the reason in a few words.

Then ask which numbers to delete, and stop until the user answers.

## 5. Delete only what was picked

Check again right before each removal: agents may have started since.

- Worktree: `git worktree remove "$path"`, never `--force`. When Git refuses,
  report it and leave the worktree. Leave its branch.
- Files that cannot be made again: move them to the Trash with
  `/usr/bin/trash "$path"`. Tell the user that the space is free only once they
  empty the Trash.
- Caches: use the tool's own command, such as `brew cleanup`, `go clean -cache`
  or `pnpm store prune`.
- Docker: `docker image rm` by ID, or `docker builder prune`. **Never** remove a
  volume, and never run `docker system prune`: volumes hold databases.

Never touch these, even when they are large: credentials and `.env` files, agent
settings, memory and skills, `.git` folders, the session you run in, files of the
thread that asked, `com.apple.*`, and anything that needs `sudo`.

## 6. Report

Say how much is free now against step 1, what was removed, what refused, and what
the user has to do, such as emptying the Trash. If one source keeps filling the
disk, name it and the setting that would stop it.
