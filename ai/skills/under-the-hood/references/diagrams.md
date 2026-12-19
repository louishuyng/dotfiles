# Diagrams

A figure is one inline `<svg>` and one ordered list of steps. The runtime in
`book.js` shows one step at a time and lights the parts of the drawing that
the step names. The reader moves with the Back and Next buttons or the arrow
keys. Nothing plays by itself.

Without scripting, and in print, the whole drawing shows and the steps read as
a numbered list. Write every figure so it is complete in that state.

## Markup

Copy a figure from `assets/book/01-git-add.html` and change it.

```html
<figure class="trace" data-trace="spot">
  <div class="trace-scroll">
    <svg viewBox="0 0 960 260" role="img" aria-labelledby="c1-title c1-desc">
      <title id="c1-title">What git add writes</title>
      <desc id="c1-desc">One sentence that says what the drawing shows.</desc>
      <defs>…the arrow marker, with a prefixed id…</defs>
      <path id="c1-e1" class="edge" d="M240 130 H372" marker-end="url(#c1-arrow)"/>
      <g id="c1-wd" class="node input">
        <rect x="40" y="90" width="200" height="80" rx="8"/>
        <text x="60" y="124">hello.txt</text>
        <text class="sub" x="60" y="148">working folder</text>
      </g>
    </svg>
  </div>
  <ol class="steps">
    <li data-on="c1-wd"><b>You save hello.txt.</b> Git has not looked at it yet.</li>
    <li data-on="c1-wd c1-e1 c1-hash"><b>git add reads the content.</b> …</li>
  </ol>
  <figcaption>What to notice, in one line.</figcaption>
</figure>
```

| Attribute | On | Meaning |
| --- | --- | --- |
| `data-trace="spot"` | `<figure class="trace">` | The whole drawing is visible. Each step lights its parts and dims the rest. Use it to follow an action through a fixed machine. |
| `data-trace="build"` | `<figure class="trace">` | A part appears at the step that first names it, then stays. Use it to grow a structure: a list, a tree, a chain of objects. |
| no `data-trace` | `<figure class="trace">` | A still drawing with no steps: the map on the cover. |
| `data-on="<id> <id>"` | Each `<li>` of `.steps` | The ids, inside this figure's `<svg>`, of the parts that act in this step. |
| `id` | A node `<g>` or an edge `<path>` | Makes the part nameable by a step. |

Rules:

- **A part no step names is the frame.** It never dims and never hides. Use
  this for boundaries, lane titles and legends.
- **Prefix every id with the chapter**, markers included: `c3-queue`,
  `c3-arrow`. It keeps a figure readable beside another one.
- **An edge is a `<path class="edge">` with an id.** When a step first lights
  an edge, a dot travels along it. Name at most one edge per step, so the dot
  has one meaning: this moved from here to there.
- **Draw the edge in the direction the thing moves.** The dot follows the
  path from its start to its end.
- **No `transform` on a named part or its parents.** The dot reads raw path
  coordinates.
- **Put an edge's label in a `<g>` with the edge**, give the `<g>` an id for
  the steps, and keep a second id on the `<path>` only if the dot should run.
- **`role="img"` with a `<title>` and a `<desc>`** on every `<svg>`.

## Node kinds

Set the class on the node `<g>`. One meaning per kind in the whole book.

| Class | Looks | Use for |
| --- | --- | --- |
| `node` | grey | An ordinary part of the tool |
| `node focal` | blue, thicker outline | The one part this chapter is about. One per figure, two at most. |
| `node store` | teal | Where state rests: a file, a table, a queue, a cache |
| `node external` | purple | Something outside the tool: the kernel, the network, another service |
| `node input` | black, thin outline | Where the action starts: the user, the caller, the event |
| `node fail` | red | A failure state. Also say "fails" in its label; colour is never the only cue. |

A node has a name (`<text>`) and, when needed, one mono sublabel
(`<text class="sub">`). Edge labels use `class="edge-label"`.

## Limits

| What | Limit |
| --- | --- |
| Nodes in one figure | 9 |
| Edges in one figure | 12 |
| Steps | 3 to 8 |
| Parts that light up for the first time in one step | 2 nodes and 1 edge |
| viewBox width | 960; height as the content needs |
| Smallest text | 12px |
| Boxes in the map | 7 |

Past a limit, the figure holds two ideas: zoom. Draw the outer view in this
chapter and open one box in the next.

## More than boxes and arrows

The contract is ids and steps, so any drawing works. Pick the view that
matches the mechanism:

| The mechanism is | Draw | Mode |
| --- | --- | --- |
| A request crossing components | Boxes left to right, one edge per hop | `spot` |
| A data structure growing | The cells and their pointers | `build` |
| A loop that watches and corrects | A ring: observe, compare, act | `spot` |
| A conversation over time | Lanes down the page, one message per step | `build` |
| States and what moves between them | A state machine | `spot` |
| Before and after one operation | The same structure twice, side by side | `spot` |

For layout inside the `<svg>` (spacing, connector routing, label placement),
follow Diagram Design when it is installed at
`~/.dotfiles/ai/vendor/diagram-design/skills/diagram-design`: read
`references/primitives-core.md` and `references/layout-budget.md`. Take
colours only from the node kinds above, and ignore its templates and scripts;
they reject the stepped runtime.

## Source traces

For a chapter grounded in code, start with the action from the cover map. Reuse its component names. Expand only the current mechanism, not the entire repository.

- Label the node with its responsibility. Put the exact symbol and pinned file link beside the code, outside the drawing.
- For each step, name the input, the operation and the observable result. Highlight the caller, the connecting edge and the receiver with `data-on`. For a branch, show the condition that changes the path.
- Use the same node IDs, edges and step order in both editions. Translate explanations, not identifiers. Check that the step still points to the same code in each edition.
- For example, trace a Git add from a working file through object storage to the index. Explain why the index records an object ID, not another copy of the file.

## Review each figure

1. Cover the steps with your hand. Does the drawing alone show the structure?
2. Read the steps without the drawing. Do they tell the story in order?
3. Step through it. Does each press change exactly one thing worth seeing?
4. Does the last step leave the reader at the point of the chapter?
