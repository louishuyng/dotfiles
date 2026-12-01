---
name: implement
description: "Implement a piece of work based on a spec or set of tickets."
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets.

If the user passes a ticket reference, fetch it from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [TDD.md](TDD.md) in this skill folder where possible, at pre-agreed seams.

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

When the work changes what a user sees, capture a screenshot or video for each acceptance criterion while you verify it. Put them in the PR body; see [evidence.md](evidence.md).

Once done, call the Skill tool with "code-review" to review the work.

Commit your work to the current branch.
