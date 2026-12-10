# Writing

Write the way a good technical book is written: O'Reilly's animal books,
Manning's *in Action* series, *Designing Data-Intensive Applications*, the
Google developer documentation. Those books are short on decoration and long
on explanation. The author names each thing by its real name, says what it
does and why, shows one concrete case, and moves on.

The reader is the person on the reader card (`reader.md`). You are a senior
engineer who has read the source and explains it plainly. Not a narrator, not
a copywriter, not a friend telling a story.

## The register: precise, plain, explanatory

**Precise.** Every thing has one name: the name the source code or the
official documentation gives it. Use that name from the first mention, define
it in one clause, and never swap it for a pet word. `setState` creates an
*update object*. It does not "write a note", "leave a message" or "drop a
ticket".

**Plain.** Use the verbs the source would use: creates, appends, reads,
marks, returns, schedules, compares, skips. Software does not ask, learn,
wait politely, wake up or change its mind. Write "React reads the event
priority", not "React asks who is calling".

**Explanatory.** A fact is not an explanation. After *what happens*, say
*why*, and then show it with real values. "So", "because", "which means" and
"as a result" are the words that turn a list of facts into reasoning. Keep
them.

Three versions of one paragraph:

Clipped, reads like a machine:

> It creates an update. The update holds an action and a lane. It goes into a
> queue. State does not change.

Decorated, reads like a children's story:

> Nothing changes yet. The call only writes a note, with your action and a
> priority on it, and drops it in a queue.

Right:

> `setState` does not change the state. It creates an *update object* that
> holds your new value (or your updater function) and a lane, which is the
> update's priority, and appends that object to the hook's queue. React
> computes the new state later, during the next render, by applying the
> queued updates in order.

The third version is longer. That is allowed: it is the only one that a
reader could repeat to a colleague and be right.

## Voice

These follow Google's developer documentation style guide
([Voice and tone](https://developers.google.com/style/tone),
[Second person](https://developers.google.com/style/person),
[Write for a global audience](https://developers.google.com/style/translation))
and the [O'Reilly Style Guide](https://oreillymedia.github.io/production-resources/styleguide/).

- **Conversational, not colloquial.** Write as you would explain it to a
  respected colleague in a design review. Google's guide puts it as "a
  knowledgeable friend", and adds: do not write exactly as you speak.
- **"You" for the reader.** The reader writes the component and runs the
  code. "We" only when you and the reader do something together ("we follow
  one click through the tree").
- **Contractions are fine** where they read naturally ("doesn't", "it's").
  Do not force them into every sentence.
- **Active voice, present tense.** "React calls `Counter` again."
- **Vary sentence length because the content varies**, not as a trick. A
  definition is short. A mechanism with a condition needs a longer sentence.
  Do not chop a mechanism into four-word sentences, and do not open three
  sentences in a row with the same word.
- **Calm.** No drama at the start of a paragraph ("Nothing changes yet.",
  "Here is the twist."), no rhetorical cliff-hangers, no exclamation marks,
  no jokes, no praise ("elegant", "powerful", "simply", "just").

## Terms

1. Use the real name, in the form the source uses: `lane`, `fiber`,
   `update`, `SyncLane`.
2. Define it where it first appears, in the same sentence: "a *lane*, a bit
   in a 31-bit mask that marks the update's priority".
3. After that, use the term alone, and always the same term.
4. A word you invent for the reader's comfort is a second thing to learn and
   a thing they cannot search for. Do not invent one.

## Analogy

Most chapters need none. Use one only when the mechanism has no everyday
shape, and then: state it once as a comparison ("like a to-do list that is
only read at the start of each render"), say where it stops being true, and
go back to the real terms at once. Never use the analogy's words as names for
the real parts afterwards.

## The explaining paragraph

The `explain` part of a chapter is where the book teaches. Each paragraph has
this shape:

1. **Claim.** One sentence that states what happens, in real terms.
2. **Mechanism.** How, step by logical step, with the names from the source.
3. **Example.** The running example with real values: "With `count` at 0,
   three calls to `setCount(c => c + 1)` queue three update objects."
4. **Consequence.** What this means for the code the reader writes.

Not every paragraph needs all four, but a paragraph with only the first is a
caption, not an explanation.

## What each part should read like

| Part | How to write it | Example |
| --- | --- | --- |
| Scene | A moment the reader has lived, in one or two plain sentences with real values. It makes the question theirs before you answer it. | "You call `setCount(count + 1)` three times in one click handler. The counter goes up by 1." |
| Answer | The direct answer in literal terms, one or two sentences. No teaser. | "`setState` does not change the state. It queues an update object, and React computes the new state during the next render." |
| Step of a figure | A caption for what is lit: a bold label that names the event, then what happens, with the real names. | "**The update object is created.** It stores the action and the lane. `hook.memoizedState` is unchanged." |
| Last step | What the whole trace established, stated as a fact. | "After all seven steps the state is still 0. The call recorded an update and scheduled a render." |
| Explain | Two or three explaining paragraphs. Define the chapter's terms here. | See above. |
| Obvious way | The simple design, stated fairly. | "`setCount` writes the new value directly into the hook." |
| Where it breaks | One concrete failure with values in it. | "If a render is in progress, `Header` has already read 0 and `Footer` would read 1." |
| What it costs | The price, as a plain fact the reader will meet. | "Inside the handler, `count` still holds the value from the last render." |
| Code heading and lead | Say what the code is and what to look for. | "The update object, as `dispatchSetState` builds it" |
| Predict | A situation from the reader's work and a precise question. | "`count` is 10. You call `setCount(10)`. Does `Counter` run again?" |
| Next | What is still open, and the chapter that closes it. A fact and a link, not a teaser. | "The update is queued, but nothing has rendered yet. Chapter 5 shows what starts the render." |
| Summary | Two to four statements the reader can now make, each complete and literal. | "`setState` creates an update object; it does not assign the state." |

## Rules

1. **Answer first.** The title asks; the next line answers in full.
2. **Concrete before general.** Show one real value, file or command, then
   name the rule.
3. **One idea in a paragraph.**
4. **Real names, in code font.** The function, the file, the field, as the
   source spells them.
5. **One word for one thing**, across the whole book.
6. **Numbers, not adjectives.** "A 41-byte file", not "a tiny file".
7. **The figure shows what and where. The prose says why.** Do not narrate
   the figure in the explain part; explain what the figure cannot show.
8. **Restate, do not refer back.** Never "as we saw". Say the thing again in
   a clause.
9. **Mark what you do not know.** "Not documented. My reading: …". A hedge
   that carries real doubt stays; one that only sounds careful goes.
10. **No filler.** Cut "it is important to note", "basically", "in order
    to", "this allows us to".

## Keeping the reader

A reader keeps reading when the page keeps answering questions they have.
That comes from structure, not from excitement in the wording.

- **Start from their experience.** The scene shows a result they have seen
  and could not explain. The chapter then explains it.
- **Use their code.** Examples are a handler, a component, a `console.log`:
  things they wrote last week. Internals come second, to explain the first.
- **Show, then tell.** Put the values in an aid (`illustration.md`) and let
  the paragraph give the reason.
- **Let them check themselves.** The predict question comes after the
  explanation and asks for one step beyond it.
- **Close the loop, open the next.** The summary answers the title. The
  `next` line names what is still unexplained.

Never use suspense, exclamation, praise of the tool or of the reader, or a
question you do not answer on the same page.

## Review before the check

Read the chapter once for each question.

| Look for | Fix |
| --- | --- |
| A word that is not in the source or the docs, standing for a real thing ("note", "ticket", "shortcut", "badge") | Replace with the real term and define it |
| Software with feelings or manners ("asks", "learns", "waits its turn", "is spared") | Use the literal verb |
| A step or paragraph that states a fact without a reason | Add the "because" or the consequence |
| A term used before it is defined | Define it in that sentence |
| Three short sentences in a row | Join the ones that form one thought |
| A dramatic or teasing opener | State the fact |
| A paragraph that would fit any framework | Put this tool's names and values in it |
| Idiom or slang | Plain words that survive translation |

Then read it aloud. It should sound like a page from a technical book that
you would trust.

## Predict questions

Ask what happens, never what something is called. A good question has an
answer the reader can work out by stepping the machine in their head, and
that many would get wrong before the chapter.

- Weak: "What is the name of the list where hooks are stored?"
- Strong: "You call a hook inside an `if`. On the render where the `if` is
  false, which state does the next hook read?"

The answer names the mechanism in one or two sentences.
