# Illustration

A chapter has one stepped figure (`diagrams.md`). That figure shows the whole
mechanism. This file covers the small aids that sit inside the prose and show
one thing each. They are what keeps a page of explanation from becoming a
wall of text.

**Rule.** Whenever a paragraph walks an example with values, show those
values next to it. Every chapter has at least one aid; the check enforces
that. An aid replaces words: after adding one, cut the sentence that
described what it now shows.

All aids are plain HTML. None needs script.

## Which aid

| The paragraph says | Use |
| --- | --- |
| A value changes over several steps; things sit in a queue or a list | Strip |
| Two ways to write something give different results | Compare |
| "Look at these lines of the code" | Annotated code |
| A mistake many readers make, or what this means in their code | Callout |

Use at most three aids in one chapter, and never two of the same kind in a
row.

## Strip

A row of cells, read left to right. Each cell has a small label and a value.
Use it for a queue, a list of hooks, the state after each update, the phases
of a commit. Three to six cells.

```html
<figure class="aid">
  <ol class="strip">
    <li><small>start</small><b>0</b></li>
    <li><small>c =&gt; c + 1</small><b>1</b></li>
    <li><small>c =&gt; c + 1</small><b>2</b></li>
    <li class="hit"><small>c =&gt; c + 1</small><b>3</b></li>
  </ol>
  <figcaption>The next render applies the three queued updates in order.</figcaption>
</figure>
```

`class="hit"` marks the one cell the caption is about. The caption says what
to see, in one sentence.

## Compare

Two columns: the version that surprises the reader and the version that
works. Each has a heading, the code, and the result.

```html
<div class="compare">
  <div class="bad">
    <h3>Three values</h3>
<pre>setCount(count + 1);
setCount(count + 1);
setCount(count + 1);</pre>
    <p class="result">count: 1</p>
  </div>
  <div class="good">
    <h3>Three updater functions</h3>
<pre>setCount(c =&gt; c + 1);
setCount(c =&gt; c + 1);
setCount(c =&gt; c + 1);</pre>
    <p class="result">count: 3</p>
  </div>
</div>
```

The code in a compare is the reader's code, so you write it. It must be
short, correct and runnable. Say why the results differ in the paragraph
above, not inside the columns.

## Annotated code

Put a numbered marker at the end of each line worth a comment, and the
comments in a list right under the block. Two to four markers.

```html
<pre>const update = {
  lane,            <b class="ref">1</b>
  action,          <b class="ref">2</b>
  next: null,
};</pre>
<ol class="notes">
  <li><code>lane</code> is the priority, taken from the event being handled.</li>
  <li><code>action</code> is the value or the updater function you passed.</li>
</ol>
```

The code stays real and cut with `…`. A marker is not a rewrite. The notes
replace the lead paragraph before the block.

## Callout

One short box for a thing the reader will meet in their own work.

```html
<aside class="callout">
  <h3>Common mistake</h3>
  <p>Reading <code>count</code> right after <code>setCount</code> returns the old value. The update is queued, not applied.</p>
</aside>
<aside class="callout yours">
  <h3>In your code</h3>
  <p>When the next state depends on the previous one, pass an updater function.</p>
</aside>
```

At most one of each kind in a chapter. A callout states a fact and what to
do. It is not a place for a joke, a tip of the day or a repeat of the
summary.

## What not to draw

- Decoration: icons, mascots, stock pictures, emoji.
- A second diagram that repeats the stepped figure.
- A chart for one number. Write the number.
