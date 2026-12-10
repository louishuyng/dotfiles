# The book

A book is a folder. Each page is one HTML file that links `book.css` and
`book.js`. Take all markup from the sample in `assets/book/`.

```
<tool>-<spine>/
  index.html        cover: thesis, map, contents
  preface.html      who it is for, what to know first, how to read
  01-<slug>.html    chapters, numbered with no gap
  02-<slug>.html
  cheatsheet.html
  glossary.html
  book.css book.js  copied verbatim
  notes.md          every fact, with its source
  outline.md        the plan
  toy/              the code of the "smallest one" chapter
```

Every page carries the same `<html data-book="<slug>">`.

## Modelled on real technical books

The shape follows books such as *Designing Data-Intensive Applications*: a
preface that says who the book is for, parts that group chapters, a contents
page that reads as an outline, a summary and references at the end of every
chapter, and a glossary at the back. Like that book, every chapter argues
from a problem to a trade-off. Unlike it, the book is short: one figure carries the structure of each
chapter, and two or three paragraphs explain it.

| A printed book has | This book has |
| --- | --- |
| Cover and title page | `index.html`: title, thesis, the map |
| Preface | `preface.html` |
| Contents with parts and sections | The contents on the cover: parts, each chapter's question and its one-line answer. Reading the contents alone gives the outline of the whole argument. |
| Chapter opening | `where`, `question`, `answer` |
| Sections | The fixed parts of a chapter |
| Chapter summary | `summary` |
| References | `sources` |
| Exercises | `predict` |
| Appendix, quick reference | `cheatsheet.html` |
| Glossary and index | `glossary.html`: each term with the chapter that introduces it |

## Parts of the book

The order is the zoom: far, then near, then hands on, then the edges. Each row
below is one part of the contents, with a name that fits the tool.

| Part | Chapters | The reader leaves with |
| --- | --- | --- |
| Why it exists | 1 | The pain that came before the tool. Without it, no design choice makes sense. |
| The whole machine | 1 | The map: at most seven boxes, and the spine traced across them, box to box. |
| Zoom | 3 to 8 | One mechanism per chapter, in the order the spine reaches them. |
| Build the smallest one | 1 | A toy version of the core idea, 40 lines or fewer, in `toy/`. You ran it; the chapter shows its output. |
| Where it bends | 1 | What this design is bad at, and what people do about it. |

A book has 5 to 12 chapters. The check accepts 2, because the shipped sample is
a short one. If the outline needs more than 12, the spine is too long: cut it
in two books.

Each zoom chapter opens one box of the map. Its `data-part="where"` line names
that box, so the reader always knows how deep they are.

## Parts of a chapter

A chapter is `<body data-chapter>`. The parts appear in this order, each
marked with `data-part`.

| Part | Element | Rule |
| --- | --- | --- |
| `where` | `<p class="meta">` | "Chapter 3 of 9 · Zoom: the scheduler". |
| `question` | `<h1>` | The question in the reader's own words. Not a topic. "Where does useState keep my state?", not "Hook storage". |
| `scene` | `<p class="scene">` | Required. One or two sentences: a moment from the reader's own work where this question bites. "You call `setCount(1)` and log `count` on the next line. The console prints 0." No story, no character, no drama. |
| `answer` | `<p class="lede">` | The whole answer, at once. A reader who stops here still learned it. |
| figure | `<figure class="trace" data-trace>` | Required. One stepped diagram; a second only when the chapter needs two views. See `diagrams.md`. |
| `explain` | `<section>` with an `<h2>` and two or three `<p>` | Required. Headed "How it works". The prose that teaches: it defines the chapter's terms, explains the mechanism the figure showed and why it works that way, and walks the running example with real values. See `writing.md`, "The explaining paragraph". |
| aids | `.strip`, `.compare`, `.notes`, `.callout` | At least one strip, compare or annotated code block in every chapter, placed beside the paragraph it shows. See `illustration.md`. |
| `decision` | `<section>` with `<dl class="decision">` | The four rows: obvious way, where it breaks, what the tool does, what it costs. At most two per chapter. Required at least once in the book; aim for one in every zoom chapter. |
| `code` | `<section>` with `<pre>` | Real code or a real command with its real output. 15 lines or fewer. Cut with `…`, never rewrite. Name the file and line in the sources. |
| `predict` | `<section>` with `<details>` | Required. One or two questions the reader can answer only by running the mechanism in their head. The answer hides in the `<details>`. |
| `summary` | `<section>` | Required. Headed "Summary". Two to four lines to remember. These become the cheatsheet. |
| `sources` | `<footer>` | Required. Every source the chapter used, as links, and the version checked. |
| `next` | `<p class="next">` | Placed right after the summary, before the sources. In every chapter but the last. One sentence that names what this chapter left open and links to the chapter that answers it. |
| pager | `<nav class="pager">` | Back and next. |

Leave `decision` or `code` out when the chapter has nothing true to put there.
Never leave out the figure, the predict question or the sources.

## Word budgets

The check enforces every row. Code, diagram labels, the cells of a strip or a compare, the source list and
the navigation do not count.

| What | Budget |
| --- | --- |
| Prose in one chapter | 800 words |
| The answer | 45 words |
| One step of a figure | 36 words |
| One paragraph of the explain part | 80 words |
| Any other paragraph, list item, cell or definition row | 45 words |
| One sentence | 30 words |
| Steps in one figure | 3 to 8 |
| Summary items | 2 to 4 |
| One glossary definition | 30 words |
| The cheatsheet | 350 words |
| The preface | 250 words |

A chapter over budget holds two ideas. Split it; do not squeeze it.

## Terms

- Introduce a term where the reader first needs it, never earlier.
- Mark that first use in each chapter:
  `<a class="term" href="glossary.html#fiber" title="One unit of work; one node of the tree React builds.">fiber</a>`.
  The `title` is the glossary definition, so the meaning is one hover away.
- Use the tool's own word, the one in its source and documentation. One word
  for one thing, in every chapter.
- At most four new terms in a chapter.

## Cover (`index.html`)

- A meta line: the version, the chapter count, the reading time at five
  minutes per chapter.
- The title, and the thesis as `<p class="lede" data-part="thesis">`: the whole
  book in one or two sentences.
- The map: a `<figure class="trace">` without `data-trace`. Wrap each box in a
  link to the chapter that opens it.
- The contents: `<section class="contents">`. One `<h3>` per part, then an
  `<ol class="toc">` with each chapter as its question and, in a
  `<span class="meta">`, its answer cut to one line. Numbering runs across
  parts. The runtime fills `data-progress` with a link back to the
  page the reader left.

## Preface (`preface.html`)

Four short sections, each marked with `data-part`:

- `for`: who the reader is and what they will be able to do after.
- `first`: what they must know already. Two or three items, each explained in
  a clause, so a reader who lacks one learns it here.
- `how`: how to read the book.
- `not-here`: what the spine left out, and that it belongs to another book.

## Cheatsheet (`cheatsheet.html`)

One page the reader returns to after the book. It adds no new fact.

- The mental model, as `<p class="lede" data-part="model">`: one sentence.
- A table from the trace: each action, and what it does inside.
- A table "When you see this, think of that": a symptom the reader meets in
  daily work, and the mechanism that explains it. This is the payoff of the
  book.
- The commands or tools to look inside, when the tool has them.

## Glossary (`glossary.html`)

`<dl class="glossary">`, alphabetical. Each `<dt>` has the `id` the term links
use. Each `<dd>` is one definition and a link to the chapter that introduces
the term. Define with words the reader already has; never with another
glossary term they have not met.
