---
name: architect-report
description: Build an interactive architecture report, one self-contained dark HTML page in the Hemo Broadsheet style (after blood-lang.org, with mono type, a huge condensed title, hand-drawn connectors and an animated halftone scene drawn for its own claim) that combines Diagram Design diagrams with report prose and a case switcher, so a reader can step through scenarios (happy path, failure, edge case) on the same colour-coded diagrams and compare two of them. Use when the user asks for an architecture report, a design or system walkthrough with diagrams, a "check these cases" page, or names architect-report. For one standalone diagram with no report, follow Diagram Design alone.
---

# Architect report

One HTML file. A reader opens it, gets the argument from the first screen, and
switches cases to see which parts of each diagram a scenario touches.

Each source has one job:

| Source | Owns |
| --- | --- |
| `references/design.md` | How the page is composed, worded and moved: the component list, the reject list, the motion rules, the review order |
| `references/skin.md` | Every value: the Hemo greys and palette, the colour of each case and node kind, fonts, type roles, spacing |
| Diagram Design, vendored at `~/.dotfiles/ai/vendor/diagram-design/skills/diagram-design` (source and commit in `vendor.json`) | Geometry inside an `<svg>`: type choice, layout, connectors, budgets. Not colours. |
| `assets/report.html` | The template: stylesheet, embedded fonts, inspector, the case and motion runtime, print rules, and a complete example body between `<!-- report:start -->` and `<!-- report:end -->` |
| `assets/components.html` | Every component with its markup, on the same stylesheet |
| `scripts/build_report.py` | Puts a body into the template |
| `scripts/check_report.py` | Checks the result |
| [scene-art](../scene-art/SKILL.md) | The scene in the opening: how to invent it, draw it and check its frames |
| `assets/fonts` | OpenMono and Anton, the files embedded in the template, with their SIL Open Font Licences |

The report is the user's: no Blood or Anomaly name or mark.

## Steps

1. **Frame the reader's job.** Answer the four questions at the top of
   `references/design.md`. Collect the system, the reader and the cases. A case
   is one scenario a reader wants to trace: a happy path, a failure, an edge
   case, a before and after. Two to five cases. If the user gave none, propose
   them and say so. Never invent a component, a number or a decision; an
   unknown goes under open questions.
2. **Plan the diagrams.** Pick a type per diagram from §3 of the vendored
   `SKILL.md`, printed alone:

   ```sh
   sed -n '/^## 3\./,/^## 4\./p' ~/.dotfiles/ai/vendor/diagram-design/skills/diagram-design/SKILL.md
   ```

   Start with one context diagram, then one per view that needs it (sequence,
   state, data). Each stays inside the Diagram Design budget of 9 nodes and
   12 arrows. Past the budget, add a diagram.
3. **Assign colours** from `references/skin.md`: one colour per case and one
   per node kind, the same in every diagram of the report.
4. **State the plan** in one short message: the claim the title will make, the
   cases with their colours, each diagram with its type, and what the budget
   forces out. Continue unless the user redirects.
5. **Load the references.** This skill's `references/design.md` and
   `references/skin.md`; then, under the vendor root,
   `references/primitives-core.md`, `references/layout-budget.md` and each
   `references/type-<type>.md`. Take colours and fonts only from `skin.md`,
   which lists the vendored rules it overrides. Skip the first-run style gate in
   the vendored `SKILL.md` §0. The `assets/example-*.html` files that the
   vendored references name are not vendored; do not look for them.
6. **Read the example, then write only the body.** `assets/report.html` and
   `assets/components.html` hold about 128 KB of base64 fonts on three lines, so
   never open either whole. The example body, without its second diagram:

   ```sh
   sed -n '/report:start/,/report:end/{/<svg id="st-diagram"/,/<\/svg>/!p;}' <skill-dir>/assets/report.html
   ```

   One component by its name, and the list of names:

   ```sh
   sed -nE '/<h3>Bars</,/<h3>|<\/section>/p' <skill-dir>/assets/components.html
   grep -o '<h3>[^<]*' <skill-dir>/assets/components.html
   ```

   Pick each component from the question it answers, using the table in
   `design.md`, and keep its markup. Write the body in a file of its own, then
   build the page:

   ```sh
   python3 <skill-dir>/scripts/build_report.py body.html <report.html>
   ```

   The body starts with `<title>…</title>` for the page title, then holds what
   the template has between its two markers: `<div class="shell">` with the
   masthead, `<main>` and the footer. The script adds the rest. It keeps an
   existing output unless you pass `--force`. Given a finished report instead of
   a body, it refreshes that report to the current template. For a page in
   another language pass `--lang vi`; a rebuild keeps it. The runtime's own words
   exist in English and Vietnamese, and any other language gets English.
7. **Draw each diagram** by the Diagram Design rules in the `skin.md` colours,
   then tag it with the case contract below.
8. **Draw the scene** by [scene-art](../scene-art/SKILL.md): a new one for this
   report's title, with the case ids of the case bar and only numbers from the
   report. Build with `--scene scene.js`; a refresh keeps the scene. Never reuse
   a scene of another report. If no metaphor passes its tests, leave out the
   `data-scene` figure.
9. **Check, look, revise.** Run the check script and fix every finding. Then
   open the page in a browser and walk the review order in `design.md`. A
   passing script does not prove the page reads well.

## Source of each case

- **Code exists.** Trace one request from entry to result at a pinned revision. Put the file, symbol, responsibility and source permalink in the node's `<details>`, not in the SVG label.
- **The design is hypothetical.** There is no permalink to give, so do not invent a path or a symbol. In each `<details>`, say what the component would do, what it receives and returns, and what it depends on. Say on the page that the design is proposed and that its numbers are examples or targets.

Keep shared nodes stable across cases. Explain what crosses each edge and where the failure path diverges. Do not represent a case as a separate copy of the graph.

## Case contract

The runtime reads these attributes. Nothing else is needed to add a case.

| Attribute | On | Meaning |
| --- | --- | --- |
| `data-case-pick="<id>"` | A button in the case bar | Declares a case. The button text is its name. Keep it to three words or 20 characters: it is also a tab, a column head and the name of a lane. Keep the first button, with an empty value, as "All cases". |
| `data-case="<id> <id>"` | A `<g>` inside a diagram | This group belongs to these cases. When another case is active it dims. |
| `data-case="<id> <id>"` | Evidence that compares cases: a `<th>` or `<td>`, or the `<figure>` around a trace | Always visible. The picked and the compared case are emphasised; the others step back to tertiary text. For a trace, tag the whole figure, never the list or a row. |
| `data-case="<id> <id>"` | Any other element outside a diagram, such as a `.case-note` | Shown only when its case is active or compared. |
| `data-detail="<element id>"` | A node `<g>` inside a diagram | Clicking the node opens the inspector with the content of the `<details>` that has this id. |
| `data-fault="<id> <id>"` | A node `<g>` inside a diagram | In these cases this node is where the scenario fails. The diagram gives it a pink outline and a "fails" tag. Only for a part that breaks, not for one that answers no. |
| `data-legend` | The `<g>` around a diagram's legend | Its arrows and boxes are a key: never part of a route or a node. |
| `data-scene` | The empty `<figure>` in `section.hero` | Where the report's own scene plays. Picking a case plays it for that case; All cases plays the scene's first case. |
| `data-tick="<id>:<number> <id>:<number>"` | A `.stat-value` | The number counts to the active case's value and shows it as you wrote it: `48`, `3.20` and `48,000` keep their decimals and commas. Commas only between thousands. Its own text is the value for All cases and without script; the unit goes in a `<small>` after it. |
| `data-stat-case` | A `<span>` in the `.stat-label` | Its text becomes the name of the active case. Its own text says what the All cases number is, such as `slowest case`; the runtime adds that case's name after it. |
| `data-outcome="<word>"` | Every `.trace-time` | The status word shown when that span ends: `timed out`, `stored`. At most 16 characters. The span with `data-tone="pink"` is the one that fails. |
| `data-mark` | A `<span>` around one word of the `h1` | Draws a red hand-drawn underline under it. Without script, a plain red underline. |
| `data-case-status` | Any element | Its text becomes the name of the active case, or "A compared with B". The template keeps one in the case bar for screen readers. |
| `data-filter="<selector>"` and `data-filter-empty="<selector>"` | A search `<input>` | Hides the matched items that lack the typed text and shows the empty message when none is left. Only for a list of ten items or more. |
| `data-copy="<selector>"` | A button | Copies the text of the selected element and confirms for a moment. |
| `data-needs-script` with `hidden` | Any element that only works with scripting | The runtime unhides it. Use it for the case bar, the filter field, and hints about clicking. |

Rules:

- **Untagged means shared.** A node or connector every case uses carries no
  `data-case` and never dims. Tag only what differs between cases; the check
  rejects a tag that names every case.
- **A case may be absent from a diagram.** When no connector there is untagged or
  tagged with it, the diagram stays as it is for All cases, so say in that
  section's `.case-note` why the case is not in it.
- **A case's route is every connector that is untagged or tagged with it**, in
  document order, without the legend. So write connectors in the order a request
  crosses them, shared ones included.
- **Group a connector with its label.** Put the line, its label mask, and its
  label text in one tagged `<g>`, so they dim together.
- **Draw a connector that belongs to one case in that case's colour**, with the
  matching arrow marker, and one that several cases share in grey. That is what
  All cases, print and no script show. While one case is active, the runtime
  draws its whole route in the case colour.
- **Key every case colour.** Put `<span class="dot" data-tone="…" aria-hidden="true">`
  before the case name in its button and its table column head, and give its
  `.case-note` the same `data-tone`. The tab underline and the compared lanes take
  the tone from the button's dot. No two cases share a tone.
- **A connector is a `line`, `path` or `polyline` with `marker-end`.** The
  runtime redraws each as a pen stroke in its own colour, width and dashes,
  with a hand-drawn head where the marker was.
- **The packet rides the route once** and kicks the node whose box holds each
  connector's end. It fades out and in where the next connector starts somewhere
  else. Picking the active case again replays it, scrolling does not. A node is a `<g>` with a `rect` and no connector.
- **In a sequence diagram** messages end on lifelines, not on the actor boxes, so
  no actor kicks. An activation bar in its own `<g>` does. Give the bar an opaque
  fill, such as `#141414`, or the lifeline shows through it.
- **Prefix every id with the diagram slug**, markers included: `ctx-arrow`,
  `ctx-arrow-red`, `ctx-title`. Two diagrams share one document, so a bare
  `arrow` collides.
- **Draw in place.** No `transform` on a tagged group or around one; the
  geometry check reads raw coordinates.
- **Each diagram's `min-width` equals its viewBox width.** The template sets
  960px for the `doc-inline` preset. A wider one needs `style="min-width: …px"`
  on its `<svg>`. In a narrower window the figure scrolls, not the page, and
  picking a case scrolls it to the part that differs.
- **Details stay reachable without the diagram.** The inspector is a pointer
  shortcut that copies a `<details>` of the page, which a keyboard or
  screen-reader user opens directly.
- **Compare splits only where two cases part.** The runtime draws both on the
  one diagram: shared steps grey, each case's own steps heavier in its colour. The
  packet divides where the ways part. Under the diagram, shared steps fold into one
  row and each case gets a lane for the rest. All of it comes from the tags, the
  connector labels and their document order, so label every connector that belongs
  to fewer than all cases, and put its text right after the line. A case that is
  not in the diagram is left out.
- **The case lives in the query string** (`?case=timeout&vs=happy`), so a link
  reopens the same view.

With scripting off, and in print, every case shows at full strength and every
note is visible. Write the report so it reads correctly in that state.

## Companion pages

Only when the user asks for one, and not when a single file is required. Use [diagram-design](../diagram-design/SKILL.md#interactive-flows) for an animated flow, with each verified case mapped to a route over the shared node ids, and [pr-walkthrough](../pr-walkthrough/SKILL.md#source-map-without-a-diff) to inspect files. The report keeps its own case switcher and comparison.

## Report sections

Keep the order; drop a section that has nothing true to say. Every heading
states a claim, as `design.md` describes.

1. Masthead: "Architecture report, <system>", and at most two sourced facts.
2. Opening: the title as the conclusion with one marked word, one orienting passage, the scene, and two or three sourced stats, the one with a limit as a stat bar.
3. Case bar.
4. One section per diagram. Its `.rail` holds the claim, a sentence of context and one `.case-note` per case; its `.flow` holds the figure with a caption that says what to notice, then the components grid where a node needs more than its label.
5. Sections for other evidence the material has: a request trace, bars against a budget, a rollout in steps, an incident timeline, a risk matrix. Only what the reader's question needs.
6. The cases compared in a table, one column per case, tagged with `data-case`.
7. What is decided and what is open.

## Check

```sh
python3 <skill-dir>/scripts/check_report.py <report.html>
```

It checks the contract above, every value a component draws, the hooks the
runtime needs, and that everything around the body is the current template's.
Then it runs Diagram Design's `self_check.py` and `verify_geometry.py` on each
diagram alone. Do not run those two on the report directly: they reject any
script and embedded font, and read a file as one canvas. They also reject any
remote link, so a report loads nothing from the network.

Then, in a browser: switch to every case and watch it ink in and the packet
travel, compare two and watch the packet divide, press Back, reload, replay a trace, click two nodes in a
row and press Escape, tab through every control, turn on reduced motion, and
view the page at 320px wide. Take a full-page screenshot and compare it with a screenshot of `assets/report.html`;
a block that looks unlike the template is a component used wrongly.

Headless Chrome does not drive `requestAnimationFrame`, so add a shim to a
temporary copy, never to the report. Open one case with the query string, and
make the window tall enough that the diagram is on screen: the packet and the
trace start only when they are visible.

```sh
sed 's|<script data-architect-report>|<script>window.requestAnimationFrame=cb=>setTimeout(()=>cb(performance.now()),16)</script>&|' report.html > /tmp/shot.html
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new --hide-scrollbars \
  --user-data-dir=/tmp/shot-profile --virtual-time-budget=6000 --window-size=1440,4400 \
  --screenshot=/tmp/shot.png "file:///tmp/shot.html?case=timeout"
```

Headless windows are at least 500px wide; check 320px in a browser.

## Limits

- Anton and OpenMono hold no Vietnamese letters such as ơ, ệ or ở. Body text falls back well, but in the title those letters stand in a thinner system face.
- Dark only. The diagrams carry literal colours, so the page has no light theme, and print keeps the dark ground.
- Compare holds two cases that share a diagram. For two different designs, use the price list in [diagram-design](../diagram-design/SKILL.md#compare-options).
- Diagram Design's motion modes are not supported in a report; the report's own motion, tied to the case, replaces them.
- The embedded fonts add about 128 KB to every report.
- The inspector uses the Popover API. A browser without it opens the matching `<details>` instead.
- Charts with axes and curves (line, scatter, area) are not components here. Draw them as a Diagram Design chart type.
- Bars, trace rows and the matrix use CSS subgrid and `color-mix`, which need a browser from 2023 or later.
- Another look means new values in `references/skin.md`. Change the diagram colours and the `:root` tokens in the page together.

Output files go in the user's project, never in the skill or vendor folder.
