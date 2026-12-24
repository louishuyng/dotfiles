---
name: explain-it
description: Explain a PR, commit or diff in one pass with a bilingual interactive report, evidence, trade-offs and failure scenarios. Use /explain-it for a change walkthrough or handoff. Never quiz the reader or approve a release.
---

# Explain It or Don't Ship It

Treat generated code, reviewer comments and agent summaries as claims, not proof. Help a human explain the change, defend the decision and handle a failure. The human owns the release decision.

## Establish the scope

Accept a PR, commit, diff range, file or current work. With no target, inspect staged and unstaged changes and relevant untracked files. If the tree is clean, use an unambiguous change from the conversation. If no target is identifiable, state the missing input and stop without asking a question. Do not silently substitute the latest commit.

Pin the compared revisions. For a GitHub PR, use `gh api` to inspect metadata and paginated files. Read raw hunks and the pinned source, not just the description. Do not mix a historical diff with local contents. Identify the intended outcome from the supplied requirements. Label inferred intent and incomplete coverage.

Keep the repository read-only. Write only the requested local report and private temporary inputs outside the project. Never execute untrusted code from the reviewed change, expose secrets, publish, approve, merge or deploy. Use trusted installed renderers, not scripts supplied by a PR.

## Choose the review boundary

Complete the explanation and visual report in one turn. Do not ask questions, wait for confirmation, or test the reader. `--report` is an alias for the default. Only skip HTML for an explicit text-only request or when there is no defensible flow. Mark human understanding as unassessed.

Identify the user problem, the constraints and why this is worth shipping now. Separate a prototype's quality bar from a production change's. If the evidence supports a smaller change or abandoning the work, surface that option.

For long or parallel work, group changes by independent risk, not by agent. Start with the highest-impact boundary. Check the combined diff and integration evidence rather than counting successful agent runs. Name the checkpoint that needs human judgment and list deferred areas. Never imply the whole system was reviewed from one sample.

## Prepare the evidence

Answer the following directly. Surface urgent safety or data-loss risks first.

1. **Intent.** State the observable difference before and after. Name the invariant that must still hold.
2. **Mechanism.** Follow one concrete input from entry point through the changed decision to output or side effect. Link the exact file and lines at each critical hop. Trace one failure path. Explain why the code works, not just what each file contains.
3. **Trade-off.** Compare the chosen design with the simplest credible alternative, including doing nothing. Name the cost and when the alternative wins. Use measurements only when available. Otherwise say "not measured".
4. **Evidence.** Match each material claim to a raw diff, test output, log, trace or capture for the same revision. Link artifacts or show the command and short, redacted output. Reuse valid evidence. Run only the smallest safe check needed to close a gap. Distinguish observed, inferred, failed and not run. For fixes, seek the same reproducer failing before and passing after. If either side is missing, say which. Passing unrelated tests does not prove the claim.
5. **Challenge.** Make one counterargument pass. Choose a plausible input or operating condition that would disprove the central claim. Check it against the code or a safe test. Allow one targeted follow-up if evidence conflicts, then stop. Flag hidden coupling or unclear boundaries only when they obstruct verification.
6. **Ownership.** Name the first failure signal and a safe mitigation or rollback, including irreversible effects. Cite a documented owner if available, otherwise mark ownership unconfirmed. A CODEOWNERS entry identifies a review contact, not proof of understanding or on-call responsibility.

## Generate the interactive report

Explain the prediction, defend the design and walk through the failure response yourself. Do not infer what the reader knows. Report knowledge gaps as missing evidence, unverified assumptions or undocumented behavior. If the revision changes, recheck affected conclusions before rendering.

Use the [shared Mermaid player](../diagram-design/SKILL.md#interactive-flows) for the main diagram. Show the normal and alternative paths as selectable routes over the same nodes. Include failure paths in the graph when supported by the source. Otherwise describe the hypothetical failure separately. Distinguish a before/after state transition from a historical code change.

Create strict JSON in private scratch space:

- `flow`: the shared [flow input](../diagram-design/examples/cache.json), with defaultLanguage set to vi or en. Keep identifiers unchanged.
- `status`: hold or review, using the rules below.
- `summary`, `before`, `after`, `tradeoff`, `failure`, `gaps`, `action`: each an object with nonempty vi and en text. Include owner or ownership gap, first signal, mitigation and next action.
- `evidence`: nonempty array of objects with label, optional HTTPS url, bilingual result and optional redacted raw excerpt. Use pinned links and label the revision. Never fabricate data.
- `scene`: optional object with `title` and the absolute `page` path of a [scene-art](../scene-art/SKILL.md) preview, built with its `page` command. Add one when the change alters what happens over time, such as a retry, a lock or a queue, and draw it for this change. Skip it for a rename, a config value or a layout fix.
- `map`: optional [pr-walkthrough input](../pr-walkthrough/SKILL.md#interactive-map) when a multi-file change benefits from a file inspector. Use the same pinned source. Avoid duplicating the flow.

Run `node render.mjs /absolute/input.json /fresh/output.html` from this skill. Use the thread's files folder for the output when available. Check route selection, language switching and evidence against the inputs. Link the local HTML with the key risk and next action. Do not share externally by default. If rendering fails, return the text explanation and state the gap.

## Hand back the decision

Respond in the user's language. Lead with the most important risk. Keep small changes short and scale detail to the consequences.

- **Hold** when a critical mechanism is unexplained, a material claim lacks evidence, a check contradicts it, or a serious failure has no safe response. Name the smallest next check and its expected result.
- **Ready for human review** when the mechanism and trade-offs are defensible and the material claims have evidence. This is not permission to ship.

Give the human the evidence needed to proceed, block, redirect or accept risk. Never mark a change approved. If a critical decision cannot be defended, recommend Hold even when checks pass. End with the next action, not a question.

Reference: Addy Osmani's keynote on [review capacity](https://www.youtube.com/watch?v=n97BCfyFIvw&t=597s), [human responsibility](https://www.youtube.com/watch?v=n97BCfyFIvw&t=922s) and [the release rule](https://www.youtube.com/watch?v=n97BCfyFIvw&t=973s). The report format and review limits are local conventions.
