---
name: diagram-design
description: Draw one standalone diagram as a self-contained HTML file with inline SVG, by the vendored Diagram Design rules. Use when the user asks for a diagram on its own (architecture, flow, sequence, state, data model, timeline, quadrant, layer stack and the like) as an HTML page, SVG or PNG, or names Diagram Design. For a diagram inside a Markdown document or a PR, use Mermaid by write-doc. For a report with several diagrams and cases, use architect-report.
---

# Diagram Design

This skill is a pointer. The rules, references, templates and check scripts are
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
  vendored. For motion or an interactive document, say that
  `template-motion.html` and `template-explore.html` are not installed.

## When another skill fits better

| The diagram goes | Use |
| --- | --- |
| In a Markdown document, an ADR, a README or a PR body | Mermaid, by `write-doc` §3. It diffs in review and GitHub renders it. |
| Out of Mermaid source, as an image or terminal text | `pretty-mermaid` |
| In a report with several diagrams and cases to switch between | `architect-report` |
| In a book that teaches how a tool works inside | `under-the-hood` |
