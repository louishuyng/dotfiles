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
4. Run `node render.mjs /absolute/input.json /fresh/output.html` from this skill. Requires Node 22+ and the existing Pretty Mermaid dependencies. The result is offline HTML with its source inside. A missing dependency is a setup issue, not a reason to draw substitute HTML boxes.
5. Verify each branch, step controls, language switching, node selection and camera. Blue marks the current step, green the visited path and dashed orange an alternative. Check labels at narrow widths, check reduced motion, and run the vendored geometry verifier. Use `node --test render.test.mjs` when changing the renderer.

When a book or report needs playback, reuse its verified trace in a companion. Never replace native chapter steps or the report's case comparisons. Respect single-file requirements.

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
| In a book that teaches how a tool works inside | `under-the-hood` |
