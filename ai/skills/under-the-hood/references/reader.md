# The reader

Decide who reads the book before you write a sentence of it. A book written
for everyone explains too much to one reader and too little to the next, and
both hear a manual. A book written for one person sounds like a person
talking.

## The reader card

Write this at the top of `outline.md`, before the thesis. Every chapter writer
gets it.

```
Reader:     who they are, by role and by how close they stand to this machine
Uses it:    what they do with the tool today, in one concrete task
Knows:      three things you may use without explaining
Not yet:    three things you must explain the first time they appear
Believes:   the wrong picture they hold now (the book exists to replace it)
Wants:      what they will do differently after the last chapter
Reads:      when and how (a phone on the train, a desk between two tickets)
```

A role alone is not enough. "A front-end developer" says little. "Two years
of React, has never opened the `react-reconciler` package" says what to
explain and what to skip. This is the distinction Google's technical writing
course draws between a reader's role and their distance from the knowledge
([Audience](https://developers.google.com/tech-writing/one/audience)).

## The default reader

Unless the user names another, write for this one:

- A working developer who uses the tool every week and has never read its
  source.
- Smart, short of time, and has ADHD. They stop reading at the first
  paragraph that wastes their attention.
- They hold a mental model that mostly works and is wrong at one point. The
  bug they cannot explain lives at that point.
- They read English as a first or a second language. Many read Vietnamese
  first.

O'Reilly asks its authors for the same stance: write as an experienced
colleague who brings a new hire up to speed, and assume the reader is
intelligent but does not have this one piece of knowledge yet
([O'Reilly Style Guide](https://oreillymedia.github.io/production-resources/styleguide/)).

## What the card decides

| Card line | Decides |
| --- | --- |
| Knows | The words you use without a definition |
| Not yet | The terms of the glossary, and where each is first explained |
| Believes | The opening of chapter 1, and the "obvious way" of each decision |
| Uses it | The running example. One example carries the whole book. |
| Wants | The predict questions: each is a thing the reader will meet at work |
| Reads | Chapter length, and that every chapter can be read alone |

## Check against the card

Before the check script, read each chapter as the person on the card and ask:

- Is there a word I would have to look up? Explain it or cut it.
- Is there a paragraph that tells me what I already know? Cut it.
- Did the chapter start from something I have seen happen on my screen?
