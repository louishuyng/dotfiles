# Skin: Hemo Broadsheet

The only skin of this skill. It replaces the colour tables in Diagram Design's
`references/style-guide.md`; that file's stroke, radius, spacing and label
rules still apply. Resolve every `{role}` placeholder in a Diagram Design
snippet against this file.

## Sources

Taken from Blood's site (<https://blood-lang.org>, source
[anomalyco/blood](https://github.com/anomalyco/blood) at commit
`5f7f56eba52d90930fcaed14f8f69a223786e7f2`, MIT): the palette in
`site/Halftone.ts`, the type in `site/vendor/landing-base`. The fonts are in
`assets/fonts` with their SIL Open Font Licences.

## Ground and greys

| Token | Value | Job |
| --- | --- | --- |
| `--ground` | `#0a0a0a` | Page ground and diagram paper |
| `--raised` | `#111111` | A raised surface: the inspector, a code block |
| `--fill` | `#141414` | Node fill; pressed fill on the ground |
| `--rule` | `#222222` | Hairlines between rows and sections |
| `--rule-strong` | `#333333` | Button edge, empty track of a gauge or progress bar |
| `--edge` | `#666666` | Field edge (3:1 on the ground); a person or client node |
| `--text-3` | `#8a8a8a` | Metadata, labels, connector labels, node outlines |
| `--text-2` | `#9e9e9e` | Secondary text, shared connectors, sublabels |
| `--paper` | `#edece7` | Primary text, the focal node |
| `--white` | `#ffffff` | Headings, strong text, text on red |

## Colour

The chrome is greys and one accent, red: the pressed case button, the section
numbers, list markers, the title mark and a budget line. Inside the diagrams,
the plate and the small keys that point at them, each hue has one meaning in
the whole report, and every coloured thing also has a cue that is not colour:
a name, a tag, a dash pattern or a label.

| Hue | Value | RGB for tints | Meaning |
| --- | --- | --- | --- |
| mint | `#9ff0d0` | `159,240,208` | The success case and a goal state |
| red | `#dc1f3a` | `220,31,58` | A failure case and a failure state |
| gold | `#ffe6a3` | `255,230,163` | A degraded, waiting or retry case and state |
| sky | `#a8e0ff` | `168,224,255` | An external system; a fourth case takes it instead |
| pink | `#ff8fb1` | `255,143,177` | Where a case fails: a `data-fault` node on the plate, the trace span that broke; also the focus ring |
| paper | `#edece7` | `237,236,231` | The focal service |

Rules:

- **Cases take mint, red and gold first, then sky.** A report with five cases
  gives the fifth pink and marks no faults.
- **A connector used by exactly one case takes that case's colour**; one used
  by several stays `muted`. Its label stays `soft`.
- **Our own services stay grey**, so the focal node and the external system
  stand out. A store or a queue is grey with its type tag; an async node is
  grey and dashed.
- **Same meaning everywhere.** A hue never changes meaning between two
  diagrams of one report.
- **Key it.** Node kinds go in the diagram legend, but only kinds that look
  different; a type tag keys the rest. Case colours go on the dot before each
  case name in the case bar and the table head, and on the left rule of each
  `.case-note`.
- **Do not colour for emphasis.** Something important is the focal node, not a
  new hue.

## Diagram roles

| Role | Value |
| --- | --- |
| `paper` | `#0a0a0a` |
| `ink` | `#edece7` |
| `muted` | `#9e9e9e` |
| `soft` | `#8a8a8a` |
| `rule` | `#222222` |
| `accent` | paper `#edece7`, with a 1.5 stroke as the second cue |
| `accent-tint` | `rgba(237,236,231,0.06)` |
| `link` | `#9e9e9e`; an external call is marked by its label and the sky node it reaches |

## Node treatments

| Type | Fill | Stroke |
| --- | --- | --- |
| `focal` (one or two) | paper at 0.06 | paper, width 1.5 |
| `backend`, `store`, a neutral state | `#141414` | `#8a8a8a` |
| `external` | sky at 0.10 | sky |
| `input` (a person or client) | `#0a0a0a` | `#666666` |
| `optional`, async | `#141414` | `#8a8a8a`, dashed `4,3` |
| goal state | mint at 0.12 | mint |
| failure state | red at 0.12 | red |
| waiting state | gold at 0.12 | gold |

A node's type tag uses its stroke colour: at 0.50 for the outline and full
strength for the text; a grey node's tag is `rgba(237,236,231,0.40)` with
paper text. Every node starts with an opaque `paper` mask rect. Outlines are at
least 3:1 on `paper`.

## Fonts

Embedded in the `<style data-architect-fonts>` block, so a report needs no
network. Diagram Design's Instrument Serif and Geist roles are not used.

| Family | Weights | Use |
| --- | --- | --- |
| OpenMono Kinky | 400, 500 | All page text and every SVG label |
| Anton | 400 | The `h1` and `.stat-value` only |

Stacks: `"OpenMono Kinky", "IBM Plex Mono", ui-monospace, monospace` and
`"Anton", Impact, "Arial Narrow", sans-serif`. In SVG write
`font-family="'OpenMono Kinky', 'IBM Plex Mono', ui-monospace, monospace"`;
the word "mono" makes the text-fit gate budget it as monospace. Names are
`font-weight="500"`.

## Type roles

| Role | Element | Size / line | Tracking | Weight |
| --- | --- | --- | --- | --- |
| Title | `h1`, Anton, lowercase | `clamp(48px, 8.5vw, 104px)` / 0.95 | -0.005em | 400 |
| Section | `h2`, lowercase, red 13px number before it | `clamp(20px, 3.2vw, 27px)` / 1.2 | 0.02em | 500 |
| Subsection | `h3` | 18 / 1.4 | 0 | 500 |
| Group | `h4` | body / 1.5 | 0 | 500 |
| Lede | `.lede` | `clamp(16px, 15px + 0.25vw, 18px)` / 1.6 | 0 | 400 |
| Body | `p`, `li` | `clamp(15px, 14px + 0.1vw, 16px)` / 1.65 | 0 | 400 |
| Compact | tables, captions, controls | 13 / 1.6 | 0 | 400, controls 500 |
| Metadata | `.meta`, field labels, table heads | 12 / 1.5 | 0 | 400, `--text-3` |
| Masthead | `.kicker` | 12 / 1.5, all capitals | 0.06em | 400 |
| Big number | `.stat-value`, Anton | `clamp(36px, 5.5vw, 56px)` / 1 | 0 | 400 |
| Emphasis | `strong` | inherits | 0 | 500 |

Use only these. Never set a font size or weight outside the table, and never
resize one peer because its text is longer.

## Space, shape, width

| Token | Value |
| --- | --- |
| Spacing | 4, 8, 12, 16, 20, 24, 32, 40, 48, 64px |
| Page padding | `clamp(18px, 4vw, 48px)` |
| Inside a group | 8 to 20px |
| Between groups | 32 to 48px |
| Between sections | 64px |
| Radius | 2px on controls and surfaces; none on dots and bars |
| Width | The full window; prose at most 64ch |
| Hero | Title and lede 1.25fr, plate 1fr, from 760px |
| Diagram and notes | `minmax(960px, 2.3fr)` and `minmax(14rem, 1fr)`, from 1320px; stacked below |
| Control height | 40px, 44px on touch |
