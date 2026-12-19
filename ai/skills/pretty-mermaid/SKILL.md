---
name: pretty-mermaid
description: Render Mermaid source to a themed SVG or PNG file, or to Unicode/ASCII text for a terminal, with the vendored Pretty Mermaid renderer. Use when a Mermaid diagram must leave Markdown, for a chat message, a ticket, a slide, an HTML page or a terminal preview, when the user asks to render, export, theme or beautify a Mermaid diagram, or names Pretty Mermaid. Not for a diagram inside a Markdown document or a PR body, where the host renders the Mermaid block; write that by write-doc. Not for a diagram Mermaid cannot express; use diagram-design.
---

# Pretty Mermaid

This skill is a pointer. The renderer, references and examples are
[Pretty Mermaid](https://github.com/imxv/Pretty-mermaid-skills), vendored at
`~/.dotfiles/ai/vendor/pretty-mermaid` (source and pinned commit in its
`vendor.json`).

1. Read `SKILL.md` in that folder and follow it. That folder is its
   `<skill-root>`; resolve `scripts/`, `references/` and `assets/` against it.
2. Write the Mermaid source by `write-doc` §3 first: direction set, short
   labels, nine nodes at most. A renderer does not fix a crowded diagram.
3. Keep the `.mmd` source beside every image you save in a repository, so the
   next change is a text diff and a re-render.
4. Look at the output before you deliver it: open the PNG, or read the text.

For animated flowcharts, use [diagram-design](../diagram-design/SKILL.md#interactive-flows). It consumes this renderer's installed library directly. Keep static exports here.

## Limits

- Six diagram types: flowchart, sequence, state, class, ER and XY chart. A
  `gantt`, `pie` or `mindmap` fails with `Invalid mermaid header`. Leave those
  as a Mermaid block for the host to render.
- The vendored copy has no theme gallery. Choose a theme from
  `references/THEMES.md` or `node scripts/themes.mjs`.
- If `node_modules` is missing, the scripts run `npm install` themselves. Run
  `npm ci --ignore-scripts` in the vendored folder instead; an update of the
  vendored folder removes `node_modules`.
- If the vendored folder is missing, say so and stop.
