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

The chrome is greys. Red stands in three places only: the title mark, a failing
case, and a budget line with what runs past it. It is for dots, lines, rules and
bars: as text it has only 4.05:1 on the ground, so words beside it keep the
normal text colours, and only a number of 24px or more may be red. Numbers,
bullets, disclosure arrows and API methods stay grey. Inside the diagrams, the pressed case
tab and the small keys that point at them, each hue has one meaning in
the whole report, and every coloured thing also has a cue that is not colour:
a name, a tag, a dash pattern or a label.

| Hue | Value | RGB for tints | Meaning |
| --- | --- | --- | --- |
| mint | `#9ff0d0` | `159,240,208` | The success case; a confirmed result |
| red | `#dc1f3a` | `220,31,58` | The failing case |
| gold | `#ffe6a3` | `255,230,163` | A degraded, slow, declined or retry case; a risk |
| sky | `#a8e0ff` | `168,224,255` | An external system; a fourth case takes it instead |
| pink | `#ff8fb1` | `255,143,177` | The part that broke: a `data-fault` node in the diagram, with its "fails" tag; the part that breaks in the scene; the trace span, bar, note or badge that says so; also the focus ring |
| paper | `#edece7` | `237,236,231` | The focal service |

Rules:

- **Cases take mint, red and gold first, then sky.** A report with five cases
  gives the fifth pink and marks no faults.
- **Two success cases never share mint.** The common path takes mint. The other
  takes gold when it is slower, degraded or a fallback, and sky when it is an
  equal alternative. When a case takes sky, draw external systems grey and say
  `external` in their sublabel.
- **A connector used by exactly one case takes that case's colour**; one used
  by several stays `muted`, and so does every label. While a case is active, the
  runtime draws its whole route, shared connectors included, in its colour.
- **Our own services stay grey**, so the focal node and the external system
  stand out. A store or a queue is grey and its sublabel says what it is; an
  async node is grey and dashed.
- **States differ by outline, never by a case's hue**: the table below.
- **Same meaning everywhere.** A hue never changes meaning between two
  diagrams of one report.
- **Key it.** Node kinds go in the diagram legend, but only kinds that look
  different. Case colours go on the dot before each
  case name in the case bar, the table head and the compared lanes, on the underline
  of the pressed tab, and on the left rule of each `.case-note`.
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
| goal state | `#141414` | paper, double: a second outline 4px inside |
| failure state | `#141414` | paper, width 1.5, solid, with a cross in the top right corner |
| waiting state | `#141414` | `#9e9e9e`, width 1.5, dotted `1.5,4` |

The cross is a letter, so the box still counts as a node. For a box that ends at
`x` = 440 and starts at `y` = 188 it stands 11 in and 16 down; in the legend it
is 12px in the middle of the swatch:

```html
<text class="cross" x="429" y="204" fill="#edece7" font-size="15" text-anchor="middle">×</text>
```

On a box, dashes mean async and dots mean waiting. No type chips: the sublabel says the type. While a case is active, the parts
outside it dim to 0.3 and keep only their names. Every node starts with an opaque `paper` mask rect. Outlines are at
least 3:1 on `paper`.

## Diagram text

| Text | Size | Colour |
| --- | --- | --- |
| Node name, `font-weight="500"` | 15, on two lines 18 apart when long | `ink` |
| Sublabel, 20 under the name | 12 | `muted` |
| Connector label, lowercase | 12, on a 14 high mask in the colour behind it | `muted` |
| Legend | 12 | `muted` |

12 is the floor, and the check enforces it. A node 64 high holds a name and a
sublabel. A character is 9.3 wide at 15 and 7.44 at 12: shorten the sublabel
before the node grows. The `<details>` holds what no longer fits. These sizes
override the vendored 12, 9, 8 and 7px.

## Fonts

Embedded in the `<style data-architect-fonts>` block, so a report needs no
network.

These rules override the vendored ones, wherever Diagram Design states them
(its `SKILL.md`, `style-guide.md` and the snippets):

- Its serif title, its node names in Geist sans and its Geist Mono labels: every
  SVG text is OpenMono Kinky.
- Its rule that mono is for technical content only: this skin is mono
  throughout, names and sentences included.
- Its hex values and its limit of one accent.

| Family | Weights | Use |
| --- | --- | --- |
| OpenMono Kinky | 400, 500 | All page text and every SVG label |
| Anton | 400 | The `h1` and `.stat-value` only |

Stacks: `"OpenMono Kinky", "IBM Plex Mono", ui-monospace, monospace` and
`"Anton", Impact, "Arial Narrow", sans-serif`. On each `<svg>` write,
once, `font-family="'OpenMono Kinky', 'IBM Plex Mono', ui-monospace, monospace"`;
the word "mono" makes the text-fit gate budget it as monospace. Names are
`font-weight="500"`.

## Type roles

| Role | Element | Size / line | Tracking | Weight |
| --- | --- | --- | --- | --- |
| Title | `h1`, Anton, lowercase | `clamp(48px, 8.5vw, 104px)` / 1.16 | -0.005em | 400 |
| Section | `h2`, as written, grey 14px number above it | 21 / 1.35 | 0.01em | 500 |
| Group | `h3` | body / 1.5 | 0 | 500 |
| Lede | `.lede` | `clamp(16px, 15px + 0.25vw, 18px)` / 1.6 | 0 | 400 |
| Body | `p`, `li`, tables, notes, details | `clamp(15px, 14px + 0.1vw, 16px)` / 1.65 | 0 | 400 |
| Compact | captions, controls, table heads, stat labels, code | 14 / 1.6 | 0 | 400, controls 500 |
| Metadata | `.meta`, axis labels, badges | 13 / 1.5 | 0 | 400, `--text-3` |
| Case tab | `.segmented .button` | 14 / 1.4, all capitals | 0.04em | 500 |
| Masthead | `.kicker` | 13 / 1.5, all capitals | 0.06em | 400 |
| Big number | `.stat-value`, Anton | `clamp(36px, 5.5vw, 56px)` / 1 | 0 | 400 |
| Emphasis | `strong` | inherits | 0 | 500 |

Use only these. At most about 15% of a page's text is 13px or smaller. Never set a font size or weight outside the table, and never
resize one peer because its text is longer.

## Space, shape, width

| Token | Value |
| --- | --- |
| Spacing | 4, 8, 12, 16, 20, 24, 32, 40, 48, 64px |
| Page padding | `clamp(18px, 4vw, 48px)` |
| Inside a group | 8 to 20px |
| Between groups | 32 to 48px |
| Between sections | `clamp(64px, 8vw, 112px)` |
| Radius | 2px on controls and surfaces; none on dots and bars |
| Width | The full window; prose at most 64ch |
| Hero | Title and lede 1.1fr, scene 1fr, from 760px |
| Section | Rail 336px, figure `minmax(960px, 1fr)`, 48px apart, from 1360px; stacked below |
| Control height | 40px, 44px on touch |
| Case table column | Equal widths, 10.5rem at least |
| Trace | Name `clamp(7rem, 26%, 15rem)`, track, status word and time 13rem; under 800px `clamp(6.5rem, 30%, 15rem)` and `clamp(10ch, 26%, 16ch)` |
| Components grid | Columns of 17.5rem or more; four items stand two by two |
