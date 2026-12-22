---
name: implement
description: "Implement a piece of work based on a spec or set of tickets."
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets.

If the user passes a ticket reference, fetch it from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [TDD.md](TDD.md) in this skill folder, at pre-agreed seams. Where no seam exists, prove each acceptance criterion with a command you run (e2e, curl, script) and keep its output for the PR.

Turn each acceptance criterion into a test named `<ticket key> ACn: …`, as [acceptance-criteria.md](../to-tickets/acceptance-criteria.md) says. Write them all first. Mark the ones this ticket has not made work yet as `known_failure`, and remove the mark in the same commit that makes one pass. Run each criterion's `Run:` command before you report it done.

In the PR body, list the commands you ran and paste the last lines of their real output in one fenced block. A bug fix shows the red run before the fix and the green run after. "Tests pass" is not evidence; the command and the count are.

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

When the work is about speed or load, follow [performance.md](../diagnosing-bugs/performance.md) before you change anything: measure a baseline first.

When the change reads a feature flag, check the flag exists and what each environment serves before you test. Ask the user before turning a flag on for testing.

When the work changes what a user sees, test each acceptance criterion once, with the tool that captures the evidence: Aside or Playwright for web, the iOS Simulator or Android emulator for a mobile app. Do not test in a browser pane that returns scaled-down screenshots first: the run would have to be repeated for the PR. Read *Choose the format* and *Capture* in the [evidence](../evidence/SKILL.md) skill before the first check, and save the screenshot or video right after each criterion passes. [evidence.md](evidence.md) has the PR layout and the upload.

Once done, call the Skill tool with "code-review" to review the work.

Commit your work to the current branch.
