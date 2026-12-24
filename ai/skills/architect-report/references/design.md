# Design: how the report should look and read

The look is Hemo Broadsheet, after Blood's site (<https://blood-lang.org>): a
near-black page set like a newspaper, mono text, one huge condensed title, a
red accent, and art that is drawn from the report's own data. The values are
in `skin.md`; this file is how to compose, word and move the page.

- **The report is the user's.** No Blood or Anomaly name or mark. The
  masthead names the user's team or the report.
- **Dark only**, with the stylesheet in `assets/report.html`.
- **Colour carries meaning, not mood.** The chrome is greys and red. Hue lives
  in the diagrams, the plate and the small keys that point at them, under the
  rules in `skin.md`.

## Start from the reader

Before any layout, answer four questions:

1. Who opens this, and to decide or understand what?
2. What is the strongest answer the material supports?
3. Which diagram or comparison makes that answer credible?
4. Which limit or open question could change it?

The page then serves two reading speeds. Someone who reads only the title, the
headings, the captions and the last section gets the argument. Someone who
audits finds the exact table, the component details and the open questions.

## Compose the page

- **The first screen is the argument.** The title with one marked word and the
  lede on the left, the plate of the main diagram on the right, up to three
  stats under them, then the case bar and the top of the main diagram, all
  visible at 1440 by 900. No cover, no summary cards, no metadata block before
  the evidence.
- **One continuous black canvas.** Separate things with space, alignment and
  type. A rule or a surface must be earned by interaction, selection, a
  warning, or a grouping that space cannot express. In this template only the
  masthead, the case bar, table and trace rows, disclosure rows, code blocks
  and the inspector have one.
- **No frame around a diagram.** The diagram paper is the page ground. It needs
  no card, no rounded rectangle and no header strip.
- **One focal thing per section.** The diagram, or the table. Everything else
  in the section supports it and is quieter.
- **Width follows content.** The page uses the full window. Prose stays inside
  64ch. Diagrams, tables, bars and traces take the full width; a diagram's case
  notes sit beside it when the window has room and below it otherwise. Do not
  strand a table in a narrow column.
- **Every gap has one owner.** A wrapper sets the space between its children;
  the children add no margins of their own. Close inside a group, clearly
  larger between sections.
- **End on the decision.** The last section says what is decided and what is
  open. The footer is one quiet line.

## Write the words

- **A heading states the claim**, in sentence case: "Every case diverges after
  the charge call", not "System context". The title says what the reader should
  conclude, not the genre of the document.
- **A caption states what to notice** and, when it matters, what the diagram
  does not show.
- **Plain words first.** Define an unfamiliar term once, then keep using that
  exact term. Keep exact names and units in tables and details.
- **Simplify the language, never the claim.** Keep every qualifier, condition
  and unit that changes the meaning.
- Write headings in sentence case and without numbers: the stylesheet sets
  them lowercase and numbers the sections. The masthead is the only line in
  capitals.
- No eyebrow labels, no em dashes, no praise, and no sentence about how the
  page was organised.

## Components

Every component exists once in the stylesheet of `assets/report.html`.
`assets/components.html` shows each one with its markup; copy from there. Use a
component unchanged, and only for the question it answers.

### Pick the visual from the question

| The reader asks | Use |
| --- | --- |
| What talks to what? What depends on what? | A diagram (Diagram Design) |
| What happens in this scenario? | The case bar on a diagram |
| How do the scenarios differ, exactly? | The cases table |
| Where does the time go inside one request? | Trace |
| Which is biggest? Is it over the limit? | Bars, with a limit marker |
| How much of a fixed maximum is used? | Gauge |
| How far along is work with a known total? | Progress |
| In what order do stages run, and where are we? | Steps |
| What happened when? | Timeline |
| How likely and how bad is each failure? | Matrix |
| What are the facts about this one component? | Description, or an entity list for several |
| What is the API? | Endpoint rows |
| What does the code or the layout look like? | Code block, snippet, file tree |
| What must I not miss here? | Note |

If a table answers it as fast, use the table. If one sentence answers it, write
the sentence.

### Page and controls

| Need | Use | Rule |
| --- | --- | --- |
| Who and what | `header.masthead.kicker` | Left: the team or report name as text. Right: at most two sourced facts in `.masthead-meta`. |
| Orientation | `section.hero`: `h1` and one `.lede`, then `figure.plate` | One passage. No second summary further down. Mark one word of the title with `data-mark`: the word the claim turns on. |
| The system at a glance | `figure.plate` with `canvas[data-plate]` and `ul.plate-key` | Names the main diagram. Hidden from assistive technology, because it repeats that diagram. |
| Switch case | `.casebar` with `.segmented` of `button.button[aria-pressed]` | Pressed is the red one. Five buttons at most. |
| Pick one of many | `<span class="select"><select>` in a `<label class="field">` | Native select. Always labelled. |
| Type text | `<input class="input">` in a `<label class="field">` | Label above. The placeholder is an example ending in an ellipsis, never the label. |
| Act | `button.button` | A text label. An icon-only button needs `aria-label`. |
| Peers side by side | `.grid` with `.span-6` | Only for true peers with the same structure. |
| Floating detail | `aside.inspector[popover]` | The one surface with a shadow, because it floats. |

### Evidence

| Need | Use | Rule |
| --- | --- | --- |
| Diagram | `figure.diagram` | A `.meta` status line, the SVG in `.diagram-scroll`, a `figcaption`. |
| Per-case remark | `p.case-note[data-case][data-tone]` | Starts with the case's name in `strong`; the tone colours its left rule. Next to the diagram, in the `.split` beside the figure. |
| Lookup | `table` in `.table-wrap` | A `caption`, `th scope`, text left, numbers right with `.numeric` on head and cells. Body cells align to the first baseline. |
| Request trace | `ol.trace` | `--total` on the list is the axis length in milliseconds. One row per span: `.trace-name` (indent with `--depth`), a `.trace-span` with `--from` and `--len` in milliseconds, `.trace-time`. End with a `.trace-axis` row. Pink marks the span where the case fails. Say whether the timings are measured. |
| Ranked quantities | `ul.bars` | All rows share one scale. `--value` is a percentage of that scale; state the scale in the caption. `.bar-limit` marks a budget. |
| Ratio of a maximum | `span.gauge` | `--value` from 0 to 100, with the number as its text. Mint, gold or red by a stated threshold. |
| Work with a total | `progress` | Real `value` and `max`, inside a `label` that says what is counted. |
| Likelihood and impact | `table.matrix` | Each cell holds its word and a tone. Never colour alone. |
| Ordered stages | `ol.steps` | Three to six. A tone on a stage states its status. |
| Events in time | `ol.timeline` | A `time` and one sentence per event. |

### Facts, status and code

| Need | Use | Rule |
| --- | --- | --- |
| Key and value pairs | `dl.description` | A short noun as the key, one value. |
| Sourced numbers | `.stat-strip` | Two to four true peers: label, value, detail, the unit in `small`. Never an invented metric, never boxed. A number that differs by case ticks with `data-tick`. |
| Rows of things | `ul.entity-list` | Name and one line on the left, one badge on the right. |
| API operation | `p.endpoint` | `.method` with its tone (GET mint, POST sky, PUT and PATCH gold, DELETE red), the path in `code`, one sentence. |
| Attention | `p.note` | Next to the block it concerns. Plain for context, gold risk, red failure, mint confirmed, sky pointer. Starts with its kind in `strong`. |
| State or category | `span.badge` | Next to the thing it describes, one per row. Not for ordinary metadata. |
| Colour key | `span.dot[data-tone]`, `ul.legend` | Before a case name, or in a legend. Never as a status light on its own. |
| Disclosure | `details` and `summary` | Native marker. Hairline above each row. |
| Points | `ul` | Short full sentences. |
| Source code | `figure.code` | A file name in the `figcaption`, one `span.line` per line. A tone marks a line: mint added, red removed, sky referred to. |
| Command | `.snippet` | One command in `code`, and a copy button with `data-copy`. |
| Layout of files | `ul.tree` | `.dir` for folders. A tone marks the files the report is about. |
| Technical string | `code`, `kbd` | Mono for the identifier only, not its sentence. |

Every control has rest, hover, focus-visible, pressed or selected, and disabled
states. Hover and pressed raise contrast. A text field's edge is 3:1 on the
page; a button's label identifies it, so its edge may be a hairline.

Tones are set with `data-tone` (mint, red, gold, sky, pink, paper) and keep
the meanings in `skin.md`. A component without a tone is grey.

More components do not make a better report. Use the two or three that the
material earns; a page that shows every component is a catalogue, not an
argument.

## Reject on sight

- A card, panel or rounded rectangle around every section, metric or diagram.
- Cards inside cards, or a border added to repair weak hierarchy.
- Boxes of metrics when one composed relationship would be clearer.
- A badge or pill for ordinary metadata or labels.
- Gradients, glows, blobs, glass, textures, grid or dot backgrounds, ornamental shadows. The plate is the one halftone, because it draws the diagram's data.
- A centred hero followed by a grid of cards.
- Icons as decoration, icons in tiles, emoji as icons.
- Tiny grey prose, arbitrary font sizes, peers set in different sizes.
- Colour because something is good or important, a hue with two meanings, or a colour with no key.
- A legend where a direct label fits.
- A visible theme switch, a section that repeats an earlier one, or sections that all share one silhouette.

Avoiding these is not the goal either. A page that is only black, thin rules
and wide margins is as generic as the cards were. The standard is precise
hierarchy, strong alignment, clear evidence and one deliberate focal point.

## Motion

Every motion shows data the reader asked for. The runtime does all of it from
the markup; a report adds none of its own.

| Motion | Shows | When |
| --- | --- | --- |
| The picked case's connectors ink in, one after another | The path of the case, in order | On a case switch |
| A square packet rides those connectors and the node it reaches kicks | Which way the request travels and what it hits | While the diagram is on screen and the tab is in front |
| The plate springs to the new case: its path in the case colour, faults in pink, the packet as a glow | The same path, at a glance, from the top of the page | On a case switch |
| A ticking stat counts to the case's number | How the number changes with the case | On a case switch |
| Trace spans grow at their real start time | Where the time goes, in order | When the trace scrolls into view |
| The title's marked word is underlined by hand | The word the claim turns on | Once, on load |

Rules:

- **Springs, not curves.** A position settles on a critically damped spring
  (no overshoot), so the packet never runs past a node. A size that grows uses
  `--spring`, which overshoots a little. Colour changes on controls take 150ms.
- **Nothing decorative moves.** No entrance, no pulse, no reveal on scroll for
  its own sake, no loop the reader cannot tie to a case.
- **Reduced motion and print show the final state** of every motion: full
  strokes, the final number, full bars, no packet.
- **Everything reads with script off**: straight connectors, the authored
  numbers, full bars, a plain red underline, no plate.

## Review before handing back

Render the page and check, in this order:

1. **First read.** From the first screen alone, would the reader remember the central claim?
2. **Language.** Could the least specialised reader repeat the answer from headings and captions?
3. **Composition.** One dominant object per section? Any accidental empty space?
4. **Type.** Only the roles in `skin.md`? Anton only on the title and big numbers? Peers identical? Baselines aligned?
5. **Evidence.** Does the diagram prove the heading above it? Are tables full width, with headers aligned to their cells?
6. **Restraint.** Can a border, surface, label or section go without losing meaning? Then remove it. Does every hue have one meaning and a key? Does every motion show something from the material?
7. **Reflow.** No sideways page scroll at 320px, and no word broken mid-character.
8. **Access.** Landmarks, one `h1`, ordered headings, skip link, visible focus, labels, text alternatives.

Squint at the page: the dominant claim and the reading path should be obvious.
If every block has the same weight, redesign before polishing.

Fix the largest systemic problem first, render again, and repeat. Deliver the
page, not a score or a critique.
