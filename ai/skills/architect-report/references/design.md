# Design: how the report should look and read

The look is Hemo Broadsheet, after Blood's site (<https://blood-lang.org>): a
near-black page set like a newspaper, mono text, one huge condensed title, a
red accent, and art that is drawn from the report's own data. The values and the
colour rules are in `skin.md`; this file is how to compose, word and move the
page. The masthead names the user's team or the report, never Blood or Anomaly.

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
  lede on the left, the scene on the right, two or three
  stats under them, then the case bar, all visible at 1440 by 900: a title of
  three lines and a lede of five fit. No cover, no summary cards, no metadata block before
  the evidence.
- **One continuous black canvas.** Separate things with space, alignment and
  type. A rule or a surface must be earned by interaction, selection, a
  warning, or a grouping that space cannot express. In this template only the
  masthead, the case bar, table and trace rows, disclosure rows, code blocks
  and the inspector have one.
- **No frame around a diagram.** The diagram paper is the page ground. It needs
  no card, no rounded rectangle and no header strip.
- **The claim beside its proof.** Every section after the hero is a `.section`: a
  `.rail` with the heading, a sentence or two and the case notes, and a `.flow`
  with the figure. The rail stays in view while its figure scrolls, when all of
  it fits the window. Under 1360px they stack in that order.
- **One focal thing per section.** The diagram, or the table. Everything else
  in the section supports it and is quieter.
- **Width follows content.** The page uses the full window. Prose stays inside
  64ch. On a wider screen the figure grows, the rail and the prose do not. Do not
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
- Write every heading in sentence case and without a number: the stylesheet
  numbers the sections. An `h2` shows as you write it, so acronyms stay right.
  The `h1` is set lowercase, so keep an acronym out of it where you can. Only
  the masthead and the case tabs are in capitals.
- No eyebrow labels, no em dashes, no praise, and no sentence about how the
  page was organised.

## Components

`assets/components.html` shows each component with its markup; `SKILL.md` has
the command that prints one. Use a component unchanged, and only for the
question it answers.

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
| Orientation | `section.hero`: `h1` and one `.lede`, then `figure[data-scene]` | One passage. No second summary further down. Mark one word of the title with `data-mark`: the word the claim turns on. |
| What happens, seen once | `figure[data-scene]`, drawn by [scene-art](../../scene-art/SKILL.md) | A physical thing whose motion is this report's claim, with a caption that follows it, Replay and a time slider. Never a picture that would fit another report. |
| Switch case | `.casebar` with `.segmented` of `button.button[aria-pressed]` | Tabs: a thin grey line under each, a hand-drawn one in the case's tone under the pressed one. Five buttons at most. |
| Pick one of many | `<span class="select"><select>` in a `<label class="field">` | Native select. Always labelled. |
| Type text | `<input class="input">` in a `<label class="field">` | Label above. The placeholder is an example ending in an ellipsis, never the label. |
| Act | `button.button` | A text label. An icon-only button needs `aria-label`. |
| Peers side by side | `.grid` with `.span-6` | Only for true peers with the same structure. |
| Floating detail | `aside.inspector[popover]` | The one surface with a shadow, because it floats. |

### Evidence

| Need | Use | Rule |
| --- | --- | --- |
| Diagram | `figure.diagram` | The SVG in `.diagram-scroll`, a `figcaption`. |
| Per-case remark | `p.case-note[data-case][data-tone]` | Shown only for its case. Starts with the case's name in `strong`; the tone colours its left rule. In `.notes`, last in the rail. |
| Lookup | `table` in `.table-wrap` | A `caption`, `th scope`, text left. A column of numbers takes `.numeric` on its head and cells. In a table with one column per case, tag each head and cell with `data-case`: every column stays, and the picked one is emphasised. Such columns mix words and numbers, so do not use `.numeric`; they are equally wide, and in a narrow window they scroll beside the row heads. |
| Request trace | `ol.trace` | One row per span: `.trace-name` (indent with `--depth`), a `.trace-span` with `--from` and `--len`, `.trace-time` with its status word in `data-outcome`. Pink marks the span where the case fails. Say whether the timings are measured. See [Trace values](#trace-values). |
| Ranked quantities | `ul.bars` | All rows share one scale. `--value` and `--limit` on the `.bar-track` are percentages of that scale; state the scale in the caption. `.bar-limit` draws the budget, and the hatched part is what is left of it. |
| Ratio of a maximum | `span.gauge` | `--value` from 0 to 100, with the number as its text. Mint, gold or pink by a stated threshold. |
| Work with a total | `progress` | Real `value` and `max`, inside a `label` that says what is counted. |
| Likelihood and impact | `table.matrix` | Each cell holds its word and a tone. Never colour alone. |
| Ordered stages | `ol.steps` | Three to six. A tone on a stage states its status. |
| Events in time | `ol.timeline` | A `time` and one sentence per event. |

#### Trace values

- `--total` on the list is the length of the axis. Every other value uses its
  unit. `--unit` on the list says how long one unit is: `1ms` when left out,
  `1s`, `60s`.
- End with a `.trace-axis` row. Each label carries its value in `--at` and stands
  there. A narrow window drops every second label.
- For a budget, set `--budget` on the list and make the first row its label:
  `<li aria-hidden="true"><span></span><span class="trace-budget">8 min budget</span><span></span></li>`.
  One line then crosses every row. Name the budget in the list's `aria-label` too.
- Traces of different cases all stay visible, each in a `<figure data-case="…">`
  with its caption; the picked one is emphasised. Their tracks are equally wide,
  so with the same `--total` a budget falls at the same place in each.
- A span keeps its true length. One too short for a trail, under 40px, is a plain
  bar.
- The spans run as a race. An axis of 1.8 to 3 seconds runs at real speed; a
  shorter one is slowed to 1.8 seconds, a longer one compressed to 3. Caption a
  run as real speed only in the first case; the check rejects the others.
- The line above the trace is written from the rows as they start and end, and
  settles on the pink row, or on the first row when none fails. So name a row
  for what runs, and its outcome for what the reader should remember.

### Facts, status and code

| Need | Use | Rule |
| --- | --- | --- |
| Key and value pairs | `dl.description` | A short noun as the key, one value. |
| Sourced numbers | `.stat-strip` | Two to four true peers: label, value, detail, the unit in `small`. Never an invented metric, never boxed. A number that differs by case ticks with `data-tick` and names its case with `data-stat-case`. |
| A number against its budget | `.stat-bar` after the `.stat-value` | `<div class="stat-bar" style="--value: 920; --budget: 250; --scale: 1000"><span>250 ms budget</span></div>`. Solid to the value, hatched to the budget, red past it. The scale holds the largest case; the bar follows the tick. It replaces a second stat for the budget. |
| Rows of things | `ul.entity-list` | Name and one line on the left, one badge on the right. |
| API operation | `p.endpoint` | `.method`, the path in `code`, one sentence. No tone. |
| Attention | `p.note` | Next to the block it concerns. Plain for context, gold risk, pink failure, mint confirmed, sky pointer. Starts with its kind in `strong`. |
| State or category | `span.badge` | Next to the thing it describes, one per row. Not for ordinary metadata. |
| Colour key | `span.dot[data-tone]`, `ul.legend` | Before a case name, or in a legend. Never as a status light on its own. |
| Components of a diagram | `.components` of `<details open id=…>` | Two or three columns, every description visible. A node's `data-detail` names the `id`. No filter under ten items. |
| Points | `ul` | Short full sentences. |
| Source code | `figure.code` | A file name in the `figcaption`, one `span.line` per line. A tone marks a line: mint added, pink removed, sky referred to. |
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
- Gradients, glows, blobs, glass, textures, grid or dot backgrounds, ornamental shadows. Halftone and hatching belong to the scene, the traces and the bars, because there they carry meaning.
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
| The picked case's whole route, shared connectors included, inks in the case colour, one connector after another | The path of the case, in order | On a case switch |
| A square packet rides that route once, fades where the next connector starts elsewhere, and kicks the node it reaches | Which way the request travels and what it hits | Once per pick, when the diagram is on screen and the tab is in front |
| With two cases compared, one packet hurries along the shared steps, then divides | Where the cases part, and what each does from there | When a second case is picked, and on a replay |
| The scene plays the picked case once from its start and rests on its result | The mechanism as cause and effect | On a case switch or Replay |
| A ticking stat and its bar count to the case's number | How the number changes with the case | On a case switch |
| Trace spans grow from their start to their end, long ones as comets; the failing one bursts, and the line above names what just happened | Where the time goes, and what each span ended in | Once, when the trace scrolls into view, and on Replay |
| The pressed tab is underlined by hand | Which case is active | On a case switch |
| A diagram wider than its window scrolls in its own box | The part that differs for the case | On a case switch |
| The title's marked word is underlined by hand | The word the claim turns on | Once, on load |

Rules:

- **Springs, not curves.** A position settles on a critically damped spring
  (no overshoot), so the packet never runs past a node. A kick uses `--spring`,
  which overshoots a little. A trace span grows at a constant speed, because it
  shows time. Colour changes on controls take 150ms.
- **Everything settles.** After its one run a page is still, and the settled
  state is the chart.
- **Nothing decorative moves.** No entrance, no pulse, no reveal on scroll for
  its own sake, no loop the reader cannot tie to a case.
- **Reduced motion and print show the final state** of every motion: full
  strokes, the final number, full spans with their status words, no packet and no
  Replay. Print always shows All cases.
- **Everything reads with script off**: straight connectors, the authored
  numbers, full bars, a plain red underline, no scene.

## Review before handing back

Render the page and check, in this order:

1. **First read.** From the first screen alone, would the reader remember the central claim?
2. **Language.** Could the least specialised reader repeat the answer from headings and captions?
3. **Composition.** One dominant object per section? Can a stranger name the object in the scene, and say what happened to it? Any accidental empty space?
4. **Type.** Only the roles in `skin.md`? Anton only on the title and big numbers? Peers identical? Baselines aligned?
5. **Evidence.** Does the diagram prove the heading above it? Are tables full width, with headers aligned to their cells?
6. **Restraint.** Can a border, surface, label or section go without losing meaning? Then remove it. Does every hue have one meaning and a key? Does every motion show something from the material?
7. **Reflow.** No sideways page scroll at 320px, and no word broken mid-character.
8. **Access.** Landmarks, one `h1`, ordered headings, skip link, visible focus, labels, text alternatives.

Squint at the page: the dominant claim and the reading path should be obvious.
If every block has the same weight, redesign before polishing.

Fix the largest systemic problem first, render again, and repeat. Deliver the
page, not a score or a critique.
