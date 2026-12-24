---
name: learn
description: Teach one technical mechanism from first principles in one standalone Vietnamese lesson. Use for /learn or a hands-on explanation.
---

# Learn

Read [Learn](references/learn.md) and [Teach](references/teach.md) before writing. Use Learn's prerequisite order and problem-first arc. Apply Teach's practice and feedback to the same input. These are teaching references, not separate commands. Keep the default lesson self-contained. Use Teach's workspace and tracking only when explicitly requested.

Pick one task the reader should be able to do. Use one concrete input throughout. Verify the mechanism against primary sources.

1. Show the input, expected result and shortest useful answer first.
2. Explain only the terms needed to trace the input. Show intermediate values, not just component names.
3. Let the reader change one thing. Show what changes, what stays fixed and why.
4. End with one boundary where the model breaks and links to the evidence.

Choose one format: a worked example for foundations, a live comparison for alternatives, or a tiny runnable experiment for implementation. Honor an explicit choice. Run examples when possible. Label simulations and untested claims.

Deliver one self-contained HTML artifact in Vietnamese. Keep code and identifiers in English. Aim for under 350 words. No server, shelf, progress files, forced quiz or second edition. Do not wait for answers.

## Shared visualization

Load [diagram-design](../diagram-design/SKILL.md#interactive-flows) for every lesson. Trace the example from input to result with the shared Mermaid player. Use routes for alternatives, not separate diagrams. When the steps change values, such as registers, memory, counters or locks, put them in the flow's `watch` cells so each step shows what it changed; do not leave them to the caption or a table. Follow the shared schema and validation. Render with its render.mjs into fresh scratch space, then embed the generated player unchanged in the lesson using escaped iframe srcdoc with a descriptive title. Keep the explanation and accessible text trace outside the player. For spatial layouts use the shared static SVG workflow instead. Never fork the renderer or substitute custom boxes.

When the mechanism is something that happens over time, open the lesson with one [scene](../scene-art/SKILL.md) drawn for it, captions in Vietnamese. Build it with the `page` command and embed it the same way.

[Learn](https://github.com/mattpocock/skills/blob/6634aff3416b6cd9cc6ac825ab68349096ff35eb/skills/in-progress/perfect-docs/learn.md) and [Teach](https://github.com/mattpocock/skills/blob/6634aff3416b6cd9cc6ac825ab68349096ff35eb/skills/productivity/teach/SKILL.md) are unmodified references from Matt Pocock's skills at the same revision. See [MIT license](references/LICENSE).
