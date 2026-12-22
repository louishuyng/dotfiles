---
name: frontend-killer
description: The one skill for UI and frontend work inside an existing product. Use when a task builds, changes, fixes, polishes, or reviews a screen, component, or flow on web, React Native, Expo, iOS, or Android. It applies a UI baseline, accessibility rules, and motion performance rules to every change. When the ticket or request includes a Figma link or asks to match a design, it also runs the fidelity workflow. That workflow reads Figma, gates on tokens and components, and proves the match before it reports, with measured padding and text styles, a band-by-band pixel diff, long-content and small-device checks, scripted behaviour checks, a mismatch ledger, and a fresh-context reviewer. It ends with a Figma-vs-implementation report and PR evidence. Not for designing a brand-new page with no design system; use hallmark for that.
---

# Frontend killer

Two jobs, one skill.

1. **Every UI change** meets a quality floor: the UI baseline, accessibility, and motion performance rules in `references/`.
2. **A change with a design** (a Figma link, or "match the design") ships UI that a designer cannot tell apart from the Figma frame, built only from the repo's tokens and components, and that feels native on iPhone. Every claim must have evidence.

## Pick the mode

| The task | Do this |
| --- | --- |
| Any UI or frontend change, no design link | Read the quality references below, apply them, verify the rendered result, and capture the evidence (see Evidence). Skip the workflow section. |
| A Figma link, or a request to match a design | Read the quality references, then run the full workflow. The compare gate in step 7 is not optional. |
| A review of existing UI code | Check the changed files against the quality references and report violations with the line, the reason, and the fix. |

## Quality references

Read these before building and check them again before reporting. The slash commands named inside them do not exist; this skill is the entry point.

| File | Applies to | On React Native / native apps |
| --- | --- | --- |
| `references/baseline-ui.md` | Every screen and component | Apply the stack-neutral rules: accessible primitives, labelled icon-only buttons, a confirmation for destructive actions, errors next to the action, safe areas, one clear next action in empty states. Skip the Tailwind and CSS rules. |
| `references/accessibility.md` | Every interactive control, form, and dialog | Same rules through `accessibilityLabel`, `accessibilityRole`, and `accessibilityState`. `ios-native.md` covers VoiceOver and Dynamic Type; `android-native.md` covers TalkBack and font scale. |
| `references/motion-performance.md` | Any animation or transition | The equivalent rule is motion on the UI thread; see `ios-native.md` and `android-native.md`. |
| `references/web-quality.md` | Any web change: WCAG 2.2, measured contrast, layout shift and interaction speed, URL state and forms, right-to-left, browsers | Skip. The native references cover these. |

The repo's stack wins over a reference's stack defaults. On a web repo without Tailwind, skip the Stack section of `baseline-ui.md` and apply the rule behind each Tailwind class with the repo's own styling.

Order of precedence:

1. Figma and the repo's tokens decide every visual value. A skill's style default (no gradients, no letter-spacing changes, default shadows, no animation unless requested) never overrides a value the design specifies.
2. The quality references decide what the design leaves open: semantics, keyboard and focus behaviour, loading, empty and error states, and how motion is implemented.
3. If the design itself breaks an accessibility rule, such as low contrast, a touch target under 44pt, or no focus state, build it as designed only after you raise it. List it in the report as a design finding. Do not fix it silently and do not ignore it.

## Evidence

Every change to what a user sees ships with PR evidence, with or without a design link. Follow the [evidence](../evidence/SKILL.md) skill for what to capture and how, and the `implement` skill's [evidence.md](../implement/evidence.md) for the PR layout: capture a screenshot or video for each acceptance criterion while you verify it, and write one block per scenario in the PR body with numbered steps, an `Expected:` line, and the media URL on its own line. If you cannot capture it, say why in the PR body.

In the fidelity workflow, `references/report.md` "PR evidence" adds the Figma-vs-implementation rows. They sit beside the per-criterion blocks; they do not replace them.

## Workflow references (load when the step needs them)

| File | When |
| --- | --- |
| `references/figma-access.md` | Step 2: MCP tools, limits, aside/REST fallback |
| `references/fidelity.md` | Steps 1, 3, 4: design-system map, **token gate**, text/layout checks |
| `references/ios-native.md` | Steps 4–5: any iOS / React Native screen |
| `references/android-native.md` | Steps 4–5: any Android / React Native screen, plus `adb` commands for capture and checks |
| `references/real-device.md` | Step 5: physical iPhone, mocking the backend |
| `references/storybook.md` | Step 6: only if the repo has Storybook |
| `references/compare.md` | Steps 4, 5 and 7: spec sheet, measured styles, pixel diff, stress matrix, behaviour checks, ledger, fresh reviewer |
| `references/report.md` | Steps 7–8: report layout, PR screenshots/videos, keeping evidence out of git |

## Hard rules

- **No guessed values.** Every color, size, spacing, radius, font, and string traces to a Figma node and a repo token or component. If Figma can't be read, stop and ask. See `figma-access.md` "When nothing works".
- **Token gate.** A missing token, a drifted token, or an unmatched raw value means STOP before UI code. Show the token table and ask whether to sync the token from Figma. Never hardcode to get past the gate. See `fidelity.md` §2.
- **No match without proof.** Never say a screen matches the design from a glance at two screenshots. Run the compare gate (`compare.md`) and report its numbers. If a check could not run, say which one.
- **A screenshot does not prove behaviour.** Keyboard, scroll, gestures, press states, and navigation are checked by performing them (`compare.md` §6), never inferred from a still.
- **Components before markup.** Use Code Connect snippets and core/shared components. A missing variant is a proposal to change the core component, not a local copy.
- **Nothing visual in git, everything visual in the PR.** Screenshots, recordings, diffs, and reports go to `.ui-review/` (excluded via `.git/info/exclude`). The PR description shows Figma-vs-implementation screenshots, and videos for any behaviour, uploaded as GitHub attachments. See `report.md` "PR evidence".
- **The repo's conventions win** over this skill's defaults. Follow its token naming, Storybook titles, i18n, and test setup.
- **A backend gap never blocks UI verification.** Use the repo's mocks or fixtures. Mock code never reaches production.

## Workflow

Track these as tasks. One step is in progress at a time.

### 1. Scope and map

- Read the ticket and acceptance criteria. Collect every Figma link: screens, states, flows, dark variants, and the prototype.
- List the frames you will implement, in flow order. Ask if the design is missing a state the ticket needs, such as error or empty.
- Map the design system and write `.ui-review/design-map.md`, as in `fidelity.md` §1.
- Detect the platform and stack: RN/Expo, SwiftUI, or web. Check whether Storybook exists, which mock layer the repo uses, and the test commands.
- Set up `.ui-review/` and the git exclude (see `report.md`).

### 2. Read Figma

- Prefer MCP, in this order: `get_metadata`, then `get_design_context` per section, `get_variable_defs`, `get_screenshot`. Check `get_code_connect_map` for components. Cache everything in `.ui-review/figma/`.
- If MCP is missing, rate-limited, or truncated, use aside (Dev Mode Inspect + export) and then REST with the user's token. Record which source you used.

### 3. Token and component gate

- Classify every value per `fidelity.md` §2. Map every Figma component to a repo component.
- If anything is DRIFT, MISSING, an unmatched raw value, or a missing component variant: **stop**. Show the table and ask the user to choose between syncing from Figma, treating it as a design error, or using the closest token with a note.
- Do a token sync only when the user approves it. Do it as its own step: use the repo's token tooling if it has any, check for any usages the change affects, and keep the commit separate.

### 4. Build

- Build the smallest complete change from tokens and components, following the repo's patterns for screens, navigation, and data.
- Work through `fidelity.md` §4 (text), §5 (layout), and §6 (behaviour) node by node.
- For iOS, follow `ios-native.md`: native stack, swipe-back, sheets, keyboard, haptics, motion on the UI thread, accessibility, and dark mode.
- For Android, follow `android-native.md`: edge-to-edge insets, system back, font padding, keyboard, elevation, and TalkBack. A React Native screen that ships on both platforms runs both checklists; a value that is right on iOS is not evidence for Android.
- Wire the data states (loading, empty, error, long text) to the repo's mock fixtures.
- Apply the quality references to what the design leaves open.
- Write the spec sheet for each frame before building it (`compare.md` §1).
- Compare early: once the first section of the first frame renders, run the compare gate on it before building the rest. A wrong token mapping or layout model found here is one fix, not ten.
- Run the repo's lint, typecheck, and tests for the touched area.

### 5. Verify on device

- Simulator: work through the stress matrix in `compare.md` §5 (smallest device, frame width, largest device; long content; AX5 type size), plus light and dark, VoiceOver, and Reduce Motion.
- Android: run the same matrix on an emulator or device, with gesture and three-button navigation (`android-native.md`). If the app ships on Android and no Android device or emulator is available, say so under "Not checked"; do not sign off Android from the iOS run.
- Behaviour: run every row of the behaviour table in `compare.md` §6 by performing the action, and record the evidence.
- Physical iPhone (`real-device.md`): release build, mock mode on. Test motion and gestures, haptics, keyboard and autofill, and performance. Record swipe-back, sheet dismiss, and large-title collapse into `.ui-review/device/`.
- If the device or signing needs the human, ask for that single action. If it can't be done, list it under "Not checked". Never claim it passed.

### 6. Storybook (if present)

- Organize stories per `storybook.md`: Foundations, then Core/Shared, then `Features/<Feature>/<n>. Step` in Figma flow order, with states in a fixed order. Link each story to its Figma frame and feed it from the shared fixtures.
- Check that the sidebar order matches the flow, every step has a story, and Storybook loads with no errors.

### 7. Compare and report

- Capture each story or screen at the Figma frame size and scale into `.ui-review/impl/`.
- Run the compare gate (`compare.md`) on every frame and state: the measured padding and text styles, `compare.sh` per frame, and the mismatch ledger.
- Loop: fix every open ledger row, re-capture, re-run. Stop when every check passes or each remaining difference is waiting on the human or accepted by them. After three rounds with open rows, stop and report them.
- Run the fresh reviewer (`compare.md` §9) once the loop is clean, and feed its findings back into the ledger.
- Review the changed files against the quality references. Fix violations, and list design findings in the report.
- Build `.ui-review/report.html` (`report.md`). It holds the side-by-side views and diffs plus the ledger, token table, text audit, stress matrix, behaviour results, Storybook tree, assumptions, and a "Not checked" list.
- Open the report, then give the human its absolute path and a short summary of what matches, what deviates and why, and any open decisions.

### 8. PR evidence

- Export PR images and videos per `report.md` "PR evidence": @3x PNG, one phone per cell, Figma and implementation side by side at the same size.
- Record a short video for every behaviour a still can't show: transitions, gestures, sheets, keyboard, loading-to-content.
- Add one block per acceptance criterion in the `evidence.md` format (see Evidence): steps, `Expected:`, media. Failing or partly passing scenarios go first.
- Upload them as GitHub attachments in the PR description, never as repo files. Size each image with `<img width>` so it's readable without zooming and two fit side by side.
- If uploading needs the human (no browser session, no PR yet), hand them the exact files from `.ui-review/pr/` and the ready-to-paste body.

## Done means

- Every implemented frame has a side-by-side row with no unexplained deviation, measured padding and text styles that equal the spec sheet, a `compare.sh` run with every band passing or explained in the ledger, and a fresh-reviewer result.
- The stress matrix and the behaviour table have a result and evidence in every row, or the row is listed under "Not checked" with its reason.
- The token gate is clean, or the human made a decision on each item.
- Text audit: every string matches in content, case, style, weight, and size.
- iOS checklist: passed on the simulator matrix and on a physical iPhone, or each skipped item is listed with its reason.
- Android checklist, when the app ships on Android: passed on the device matrix, or each skipped item is listed with its reason.
- The quality references show no open violation, and each design finding is in the report.
- Storybook (if present) mirrors the flow in order.
- Lint, typecheck, and tests pass. `git status` shows no images, videos, or `.ui-review/`.
- The PR description has a side-by-side screenshot row for every frame, a video for every changed behaviour, and an `evidence.md` block for every acceptance criterion, all as GitHub attachments that render at a readable size.
- PR creation follows the repo's or user's ship workflow. This skill never pushes on its own.
