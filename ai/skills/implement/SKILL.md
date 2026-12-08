---
name: implement
description: "Implement a piece of work based on a spec or set of tickets."
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets.

If the user passes a ticket reference, fetch it from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [TDD.md](TDD.md) in this skill folder where possible, at pre-agreed seams.

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

When the work is about speed or load, follow [performance.md](../diagnosing-bugs/performance.md) before you change anything: measure a baseline first.

When the change reads a feature flag, check the flag exists and what each environment serves before you test. Ask the user before turning a flag on for testing.

When the work changes what a user sees, test each acceptance criterion once, with the tool that captures the evidence: Aside or Playwright for web, the iOS Simulator or Android emulator for a mobile app. Do not test in a browser pane that returns scaled-down screenshots first: the run would have to be repeated for the PR. Read the *Choose the format* and *Capture* sections of [evidence.md](evidence.md) before the first check, and save the screenshot or video right after each criterion passes.

Once done, call the Skill tool with "code-review" to review the work.

Commit your work to the current branch.
