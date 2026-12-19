---
name: under-the-hood
description: Write a short visual book that teaches how a framework, library or system works inside, and why its engineers designed it that way. The book zooms from one map of the whole machine into one mechanism per chapter, each with a diagram the reader steps through, the design decision behind it, real code, a predict question, then a cheatsheet and a glossary. Few words by rule, for a reader with ADHD; a script enforces the word budgets. Use when the user wants to learn something under the hood, asks how React, Kubernetes, Postgres, Git or any other tool really works, asks for internals or a deep dive to study, or names under-the-hood. For a report on the user's own system use architect-report.
---

# Under the hood

Every run writes one new book, built like a printed technical book: cover,
preface, contents in parts, chapters that each end in a summary and
references, a cheatsheet and a glossary. It is a folder of small HTML pages
the reader opens in a browser. The reader finishes it knowing what the machine does, in what
order, and why it was built that way.

The reader has ADHD. Three things follow, and they are the skill:

- **The picture carries the structure. Words explain it.** Each chapter is one
  diagram the reader steps through at their own pace, then two or three
  paragraphs that say how it works and why, in the plain, exact prose of a
  good technical book.
- **Every page has a word budget**, and `scripts/check_book.py` fails a page
  that goes over. The budgets leave room to explain, not to pad. Do not raise
  one. Cut, or split the chapter.
- **Every chapter has the same shape**, so the reader never wonders where they
  are: question, scene, answer, picture, explanation with its aids, decision,
  code, predict, summary, the line to the next chapter.

| File | Owns |
| --- | --- |
| `references/book.md` | The parts of the book, the preface, the parts of a chapter, the cheatsheet, the glossary, every budget |
| `references/reader.md` | Who the book is for: the reader card every writer gets |
| `references/writing.md` | The register of a good technical book: real terms, literal verbs, paragraphs that explain; what each part reads like; the review list |
| `references/illustration.md` | The small aids inside the prose: strip, compare, annotated code, callout; when to use each |
| `references/typography.md` | What the page styles are for, and the rules that keep a page easy to scan |
| `references/vietnamese.md` | The Vietnamese edition: written, not translated, in a book's register; calques, terms, fixed labels |
| `references/diagrams.md` | The stepped diagram: markup, the two modes, node kinds, limits |
| `assets/book/` | A working sample book. `book.css` and `book.js` are copied verbatim; the pages show every part in use |
| `scripts/check_book.py` | Completeness, links, step references, word budgets |
| `scripts/library.mjs` | The shelf: serves every book in the default folder at http://stacks.localhost, with search |

## Steps

For a code-backed book, reuse the [source trace](references/diagrams.md#source-traces) in the overview and chapter figures. Use [diagram-design](../diagram-design/SKILL.md#interactive-flows) for a requested animated flow companion, or [pr-walkthrough](../pr-walkthrough/SKILL.md#source-map-without-a-diff) for file inspection. Keep native reader-paced figures and the book usable on their own.

1. **Pick the spine.** A book follows one action through the machine, from the
   user's hand to the final effect: a `setState` call to pixels on screen,
   `kubectl apply` to a running container, an `INSERT` to bytes on disk. Name
   the framework, its exact version, and the spine. If the user named only the
   tool, take its most common action and say so. Whatever is off the spine goes
   under "Not in this book"; it is a later book, not a longer one.
2. **Research from primary sources, into `notes.md`** in the book folder. Use,
   in this order: the source code at a pinned tag or commit, the maintainers'
   design documents (RFCs, KEPs, design notes, commit messages), the official
   documentation, talks and posts by the maintainers. Use other write-ups only
   to find leads. Fetch the source into a temporary folder, not the book
   folder. Write one line per fact with a link a reader can follow: a permalink
   to a file and line at that commit, or a section of a document. Where you
   can run the thing, run it and keep the output; an observed result beats a
   quoted one.
3. **Find the decisions.** For each mechanism on the spine, note the obvious
   design, where it breaks, what the engineers chose and what that choice
   costs. A reason needs a source. If none exists, the book says "Not
   documented. My reading:" before the reason. Never present a guess as the
   maintainers' intent.
4. **Outline, into `outline.md`.** Read `references/book.md` and
   `references/reader.md`, then write: the reader card, the
   thesis in one sentence, the map in at most seven boxes, and one row per
   chapter with its question, its one-line answer, its figure and mode, its
   decision, and the terms it introduces with one definition each. Tell the
   user the plan in one short message, then continue.
5. **Copy `assets/book/`** to the book folder. Read its pages once: they are
   the contract in use. Then replace them. Never edit `book.css` or `book.js`.
   Default folder: `~/LX14/books/under-the-hook/<tool>-<spine>/`, unless the
   user names one.
   A book in the default folder appears on the shelf at
   http://stacks.localhost/<tool>-<spine>/ with no further step.
6. **Write the chapters.** Read `references/reader.md`, `references/writing.md`,
   `references/diagrams.md`, `references/illustration.md` and
   `references/typography.md` first. Write to the one reader on the card,
   in the register `writing.md` sets: precise, plain, explanatory. Every sentence comes from `notes.md`. Draw
   the figure before the prose, then write the explain part: what the figure
   cannot show. Write one chapter yourself first and review it; it is the model
   for the rest. If the harness can run subagents, write the other chapters in
   parallel; give each one `outline.md`, `notes.md`, the five references and
   the model chapter.
   Otherwise write them in order.
7. **Write the cheatsheet, the glossary, the preface and the cover last**,
   from the finished chapters. They add no new fact.
8. **Check, look, revise.** Run the check and fix every finding. Then open the
   book and read it as the reader: step through every figure, open every
   predict question, follow three source links. Run the review list of `references/writing.md` on every chapter. A passing check proves the
   budget, not the teaching or the voice.
9. **Write the Vietnamese edition** into `vi/` (see below) and check it.
10. **Report** the path to `index.html` and its shelf URL, the chapter count, what is not in the
   book, and every claim you could not verify.

## Check

```sh
python3 <skill-dir>/scripts/check_book.py <book-dir>
```

In a browser: step each figure forward and back with the buttons and with the
arrow keys, view one chapter at 375px wide, and confirm the cover offers
"Continue reading" with the chapter you left.

## What `book.js` adds to every page

The pages carry none of this markup; do not write it by hand. A page loads
`book.js` in `<head>` without `defer`, so the theme is set before the first
paint.

- **Contents on the left** of every page but the cover, built from the
  cover's contents, with the current page marked. Under 1200px it folds into a "Contents" disclosure.
- **A header that stays on screen** while the reader scrolls, holding the
  controls below.
- **A theme button**: light or dark. The page follows the system until the
  reader picks; the shelf shares the choice.
- **A language menu**, a flag that opens the two editions, shown only when
  the other edition has this page.
- **A Shelf link** under the shelf's own mark, back to the list of books.
- **A page turn that cross-fades**, with the header and the contents held
  still, where the browser supports view transitions.
- **Colour in `<pre>` code**: comments, strings, keywords, numbers and
  function names. A line in `<span class="out">` stays plain.

The contents, the language link and the Shelf link need the shelf (http).
A book opened as a file shows none of them; the pager and the cover still
navigate.

## The Vietnamese edition

Every book ships in English and in Vietnamese. After the English book passes
the check, write the same pages into `<book-dir>/vi/`:

- The same file names, the same `<html data-book>`, and `<html lang="vi">`.
  Copy `book.css` and `book.js` into `vi/` too, so the folder is a whole book.
- Read `references/vietnamese.md` first. Write each part again in
  Vietnamese from the figure and the outline; do not translate sentence by
  sentence.
- Only the prose changes. Code, identifiers, the labels inside a figure and
  the technical terms of the glossary stay in English: the reader meets those
  words in the source. The glossary translates each definition, not the term.
- Add no fact and drop none. Use the fixed labels of `vietnamese.md`.
- Run the check on `vi/` as well. It reads `lang="vi"` and counts 1.5
  syllables as one word, because Vietnamese puts a space between syllables.

## The shelf

`scripts/library.mjs` serves the default folder and lists every book at
http://stacks.localhost, drawn as a bookshelf. A cover opens the book as a spread: its thesis on the left, its chapters and
the reader's progress on the right. A search covers titles and chapter
questions. `/vi/` is the same shelf in Vietnamese, with each book's Vietnamese
edition; the header has the same language menu and theme button as a book.
Its styles are in `assets/shelf/`. It reads the folder on each request, so a new book needs no
restart.

```sh
node <skill-dir>/scripts/library.mjs install     # start at login
node <skill-dir>/scripts/library.mjs install --funnel   # and publish through Tailscale Funnel
node <skill-dir>/scripts/library.mjs uninstall   # remove the login service
node <skill-dir>/scripts/library.mjs             # serve once on $PORT, default 4320
```

The login service is the LaunchAgent `dev.under-the-hook`. It registers its
name with Agent Hub's Portless proxy, so Agent Hub must be installed as a
service first (`ai/agent-hub`). It binds loopback only. `--funnel` makes Portless publish it on the machine's
public `ts.net` address; Tailscale must be connected and Funnel enabled for
the node in the tailnet's admin console, or the service fails to start. Logs are in
`~/.local/share/under-the-hook/logs`.

## Growing a book

- **Another chapter** on the same spine: read `outline.md` and `notes.md`,
  add the row, write the page, renumber, update the cover, cheatsheet and
  glossary, run the check. Twelve chapters is the limit.
- **Another spine** of the same tool is another book in its own folder. Link
  the two covers under "Not in this book".

## Limits

- Two themes, light and dark, in one skin. The dark values are shared with
  `architect-report`.
- A figure steps; it does not play by itself. The reader sets the pace.
- The reader's place (the last page and how far down it) lives in the
  browser's local storage, per book, as an e-reader keeps it. There are no
  read marks. The chosen language and theme live there too.
- Pages need `book.css` and `book.js` beside them; send the whole folder.
- The check counts words and resolves references. It cannot tell whether a
  fact is true or a figure is clear. Steps 2 and 8 own that.
