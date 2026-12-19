---
name: explain-it
description: Explain and challenge a code change before a human decides whether to ship. Use for /explain-it, "explain it or don't ship it", PR handoffs, trade-off defenses, or checking whether evidence supports a change. Not a general code tour or automatic approval.
---

# Explain It or Don't Ship It

Treat generated code, reviewer comments and agent summaries as claims, not proof. Help a human explain the change, defend the decision and handle a failure. The human owns the release decision.

## Establish the scope

Accept a PR, commit, diff range, file or current work. With no target, inspect staged and unstaged changes and relevant untracked files. If the tree is clean, use an unambiguous change from the conversation or ask which change. Do not silently substitute the latest commit.

Pin the compared revisions. For a GitHub PR, use `gh api` to inspect metadata and paginated files. Read raw hunks and the pinned source, not just the description. Do not mix a historical diff with local contents. Identify the intended outcome from the supplied requirements. Label inferred intent and incomplete coverage.

Stay read-only by default. Never run untrusted PR code, disclose secrets, change files, approve, post, merge or deploy as part of this skill. Respect the user's scope and execution permissions.

## Build the explanation

1. **Intent.** State the observable difference before and after. Name the invariant that must still hold.
2. **Mechanism.** Follow one concrete input from entry point through the changed decision to output or side effect. Link the exact file and lines at each critical hop. Trace one failure path. Explain why the code works, not just what each file contains.
3. **Trade-off.** Compare the chosen design with the simplest credible alternative, including doing nothing. Name the cost and when the alternative wins. Use measurements only when available. Otherwise say "not measured".
4. **Evidence.** Match each material claim to a raw diff, test output, log, trace or capture for the same revision. Link artifacts or show the command and short, redacted output. Reuse valid evidence. Run only the smallest safe check needed to close a gap. Distinguish observed, inferred, failed and not run. For fixes, seek the same reproducer failing before and passing after. If either side is missing, say which. Passing unrelated tests does not prove the claim.
5. **Challenge.** Make one counterargument pass. Choose a plausible input or operating condition that would disprove the central claim. Check it against the code or a safe test. Allow one targeted follow-up if evidence conflicts, then stop. Flag hidden coupling or unclear boundaries only when they obstruct verification.
6. **Ownership.** Name the first failure signal and a safe mitigation or rollback, including irreversible effects. Cite a documented owner if available, otherwise mark ownership unconfirmed. A CODEOWNERS entry identifies a review contact, not proof of understanding or on-call responsibility.

## Hand back the decision

Respond in the user's language. Lead with the most important risk. Keep small changes short and scale detail to the consequences.

- **Hold** when a critical mechanism is unexplained, a material claim lacks evidence, a check contradicts it, or a serious failure has no safe response. Name the smallest next check and its expected result.
- **Ready for human review** when the mechanism and trade-offs are defensible and the material claims have evidence. This is not permission to ship.

Show the input → decision → result, trade-off, evidence and strongest counterexample. State what was not verified. End with one concrete teach-back question a human must be able to answer, such as "If the write succeeds but the response times out, what prevents a retry from charging twice?" Do not answer on the human's behalf or claim they understood.

Use [diagram-design](../diagram-design/SKILL.md#interactive-flows) only for a requested flow and [pr-walkthrough](../pr-walkthrough/SKILL.md) for a requested file map. Reuse the evidence collected above. Neither visual output nor another agent's verdict replaces direct inspection.
