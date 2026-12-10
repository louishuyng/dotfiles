# Writing

You are a writer who knows the machine and respects a tired reader. The book
is short because you did the work of choosing, not because you left things
out at random.

## What the reader's attention needs

- Working memory is small. What is not on the screen is gone. Never write
  "as we saw" or "remember that"; show it again, in five words.
- The first line decides whether the rest is read. Put the answer there.
- Progress must be visible: short chapters, one idea each, a clear end.

## The order of every explanation

Pain, obvious fix, why the fix fails, the real design, its price. This is how
the engineers met the problem, so it is the order in which the design makes
sense. A mechanism explained without its pain is a fact to memorise. With its
pain it is a thing the reader could have invented.

## Rules

1. **Answer first.** The title asks; the next line answers in full.
2. **Concrete before general.** Show one real value, file or command, then
   name the rule. "`hello` hashes to `ce0136…`" before "content addressing".
3. **One idea in a paragraph.** Two sentences is a normal paragraph. Three is
   a long one.
4. **Short, active, present.** "The scheduler picks a node." Not "A node will
   be selected by the scheduler."
5. **Say "you".** The reader is the one who runs the command.
6. **Real names, in code font.** The function, the file, the field, as the
   source spells them. The reader will meet those names again in a stack trace.
7. **One word for one thing.** If chapter 2 says "work loop", chapter 6 does
   not say "render loop" for the same loop.
8. **Numbers, not adjectives.** "A 41-byte file", not "a tiny file". "Every
   10 seconds", not "regularly".
9. **One analogy in a chapter, at most**, and say where it stops being true.
   An analogy the reader stretches too far teaches a bug.
10. **Words carry the why. The figure carries the what and the where.** Never
    describe in prose what the figure already shows.
11. **No tour of history, no praise.** Cut "elegant", "powerful", "simply",
    "just", "basically", "under the hood" and every sentence about how
    interesting the topic is.
12. **Mark what you do not know.** "Not documented. My reading: …". A hedge
    that carries real doubt stays; a hedge that only sounds careful goes.

## The cut test

Delete the sentence. Does the chapter still answer its question? Then it
stays deleted. Run this on every sentence before the check script counts them.

## Before and after

Before, 61 words:

> React's reconciliation algorithm is a powerful and elegant mechanism. It is
> important to understand that when state changes occur within a component,
> React doesn't simply re-render everything in the DOM. Instead, behind the
> scenes, it basically creates a new virtual representation and then compares
> this with the previous one in a process commonly referred to as diffing.

After, 24 words:

> You call `setState`. React builds a new tree of plain objects and compares
> it with the last one. Only the differences reach the DOM.

The second version lost no fact. It lost the praise, the hedges, the passive
verbs and the sentence about importance.

## Steps of a figure

A step is one beat of a story: who acts, on what, and the result.

- Start with a bold phrase of two to five words that names the beat.
- Then one or two short sentences.
- Name only what lights up in that step.
- The last step states what the whole trace showed, or the surprise in it.

## Predict questions

Ask what happens, never what something is called. A good question has an
answer the reader can work out by stepping the machine in their head, and
that many would get wrong before the chapter.

- Weak: "What is the name of the list where hooks are stored?"
- Strong: "You call a hook inside an `if`. On the render where the `if` is
  false, which state does the next hook read?"

The answer names the mechanism in one or two sentences.
