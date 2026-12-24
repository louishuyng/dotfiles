---
name: diagram-design
description: Shared diagram skill. Render Mermaid flows with VI/EN playback, semantic icons, branch colors and a follow camera. Also handle static SVG, PNG and standalone diagrams. Use it for build pipelines, checkout, cache and code execution paths.
---

# Diagram Design

## Interactive flows

Use this skill as the common entry point for process diagrams. Choose Mermaid for build pipelines, checkout, cache and other directed flows. Keep plain Mermaid in Markdown. For interactive HTML, use the player here rather than writing a new renderer. For file and diff inspection, use the original Google viewer in [pr-walkthrough](../pr-walkthrough/SKILL.md#interactive-map) instead.

1. Pin the evidence. Identify the observable input, decision and outcome. Distinguish an observed path from a proposed change.
2. Start from [build](examples/build.json), [checkout](examples/checkout.json) or [cache](examples/cache.json). Use one plain flowchart TD, TB or LR, short unquoted labels and directed --> edges. No scripts, markup or Mermaid directives. Limit to nine nodes and twelve arrows. Apply the [layout budget](../../vendor/diagram-design/skills/diagram-design/references/layout-budget.md) and [connector rules](../../vendor/diagram-design/skills/diagram-design/references/primitives-core.md).
3. Provide title and route names in vi and en. Each node ID needs a concise description in both languages and an [icon](icons.json). Keep code identifiers unchanged. List the ordered node IDs for each path, no repeats. Cover every node. Set defaultLanguage to en for English readers, otherwise vi.
4. **Show the state, not only the steps.** When the steps change something the reader must track, such as a register, a stack slot, a counter, a lock or a queue, add `watch`: up to two groups of up to five cells, shown beside the flow. Without it the reader sees boxes light up and learns nothing. See the example below.
5. Run `node render.mjs /absolute/input.json /fresh/output.html` from this skill. Requires Node 22+ and the existing Pretty Mermaid dependencies. The result is offline HTML with its source inside. A missing dependency is a setup issue, not a reason to draw substitute HTML boxes.
6. Open it and play every route. Check the step controls, language switching, node selection, a narrow window and reduced motion. Use `node --test render.test.mjs` when changing the renderer.

```json
"watch": [
  { "vi": "Thanh ghi", "en": "Registers", "cells": [
    { "id": "ra", "label": "ra", "note": { "vi": "đường về", "en": "way back" }, "start": "0014" }] },
  { "vi": "Stack", "en": "Stack", "cells": [{ "id": "m8", "label": "0ff8" }] }],
"nodes": { "B": { "vi": "…", "en": "…", "icon": "store", "set": { "m8": { "value": "0014", "from": "ra" } } },
           "C": { "vi": "…", "en": "…", "icon": "request", "set": { "ra": "0058" } } }
```

`set` is what the step writes, as text of at most 12 characters. `from` names the cell a value is copied from, so the blood runs from that cell. Values carry on along the route, so two routes over the same nodes can end differently. Take them from a run or a debugger, or label them as examples.

The player lays out Mermaid's rows with its own boxes. Blood fills the current box, runs down the vein into the next one and sprays into the cells the step writes; visited veins stay red, other branches are dashed rose. Labels are IBM Plex Mono and titles Anton (both OFL, in `fonts/`). `veins.js` is ported from [bloodyframes](https://github.com/tuancookiez-hub/bloodyframes) (MIT, notice inside).

For a lesson, embed the generated player in the single HTML artifact. For reports, preserve case comparisons and reuse the verified trace.

## Static diagrams

The rules, references, templates and check scripts are
[Diagram Design](https://github.com/cathrynlavery/diagram-design), vendored at
`~/.dotfiles/ai/vendor/diagram-design/skills/diagram-design` (source and pinned
commit in `vendor.json` two folders up).

1. Read `SKILL.md` in that folder and follow it from §0.
2. Resolve every path it names (`references/`, `scripts/`, `assets/`) against
   that folder, not against this one.
3. Before you deliver, run its `scripts/self_check.py` and
   `scripts/verify_geometry.py` on the diagram and fix what they report.

If the vendored folder is missing, say so and stop. Do not draw from memory of
the rules.

## Limits of the vendored copy

- Do not file upstream issues. Skip its section 13: `scripts/report_issue.py`
  is not vendored, because it posts to a public repository from the user's
  GitHub account. Tell the user what failed instead.
- Only `template.html`, `template-dark.html` and `template-full.html` are
  vendored. The shared interactive flow player does not use those templates.

## When another skill fits better

| The diagram goes | Use |
| --- | --- |
| Interactive source map with file inspection | [pr-walkthrough](../pr-walkthrough/SKILL.md#source-map-without-a-diff) |
| In a Markdown document, an ADR, a README or a PR body | Mermaid, by `write-doc` §3. It diffs in review and GitHub renders it. |
| Out of Mermaid source, as an image or terminal text | `pretty-mermaid` |
| In a report with several diagrams and cases to switch between | `architect-report` |
| In an interactive lesson | [learn](../learn/SKILL.md) |
