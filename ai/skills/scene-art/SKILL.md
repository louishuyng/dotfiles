---
name: scene-art
description: Draw one animated halftone scene for a technical page, invented for that page's own claim, such as a key that crumbles when a token is revoked or a tank that fills under backpressure. Use when a report, lesson or explanation needs a hero illustration or a picture of a mechanism, when architect-report, explain-it or learn asks for a scene, or when the user calls an illustration generic. Not for a diagram of boxes and arrows; use diagram-design.
---

# Scene art

One page, one claim, one scene. The scene is a physical thing whose motion is
the mechanism, so a reader who sees it with no caption can say what happens.
Draw it new each time.

## Steps

1. **Write the claim** in one sentence, with its cause and its result: "A
   revoked token takes the session row with it, so nothing is left to clean up."
   List the cases (two to five) and the numbers the page already gives. Never
   add a number.
2. **Think of three metaphors** from three different worlds, such as a workshop,
   a kitchen, weather, animals, a railway or a theatre. For each, finish this line: "The
   *thing* does *motion* because *cause*, and ends as *result*."
3. **Pick one.** Drop a metaphor when:
   - the motion would still fit if the page were about something else;
   - it needs its caption to be understood;
   - a case has no ending of its own;
   - it repeats an example below.
4. **Say the pick** in one line, with the two you dropped and why. Continue
   unless the user redirects.
5. **Read one example**, the one whose motion is closest. Not all of them.

   | File | Claim | Motion |
   | --- | --- | --- |
   | `examples/canary.js` | A bad release stops at the first 5% | A bird flies in, falls, and the cage behind it stays shut |
   | `examples/key.js` | A revoked token takes its session with it | A key crumbles to dust and a string carries the break to a tag |
   | `examples/tank.js` | A slow consumer stops the producer | A tank fills, and its float shuts the valve |
   | `examples/checkout.js` | Only a timeout leaves work behind | An angler walks off, and the rod keeps fishing beside an empty bucket |
   | `examples/herd.js` | One expired entry sends everyone to the database | A herd turns from the pond and charges a gate |

6. **Write the scene** as one file, by the contract below.
7. **Check and look.** Fix every `FAIL`, then open the PNG and read it as a
   stranger. It shows each case at 12%, 40%, 68% and 100% of its length; add
   times in seconds after the file name, such as `1.8 2.1 2.4`, to see those.

   ```sh
   go run <skill-dir>/scene.go frames <scene.js> <out.png>
   ```

   The check reads labels at 24 moments, on a desktop and a phone. `still
   steps` is how many of the 24 do not move: up to half is a rest, more fails.
   Keep the slowest frame after the first case under 16 ms.

   Chrome cannot start inside a command sandbox, so run this outside it.
   Redraw when the object is not plain at a glance, two cases end alike, the
   object fills less than half the picture, or the failure is not where the eye goes.
8. **Hand it over.** For a page of its own:
   `go run <skill-dir>/scene.go page <scene.js> <out.html>`, then try the tabs,
   Replay and the slider. A skill that asked for the scene says where it goes.

## Reject

- Planets, spheres, node networks, blobs, waves and particle fields.
- Boxes and arrows, server racks, clouds, padlocks, shields, gears and robots.
- Motion with no cause: floating, pulsing, spinning, drifting, looping.
- A character added for charm. An animal or a person must do the work.
- A number, name or outcome that the page does not state. Counting up to a
  stated number is fine.

## Contract

```js
sceneArt.define(({ TAU, clamp, ease, gray, ink, lerp, move, randoms, ring, seg, settle }) => {
  const grain = randoms(7, 60);
  return {
    name: 'tank',
    step: 2.5,
    cases: { full: 'Backpressure', normal: 'Normal flow' },
    end: name => 6,
    beats: name => [[0, 'The consumer slows down.'], [2.4, 'The float shuts the valve.']],
    draw(c, t, name) {
      ink.ellipse(c, 320, lerp(300, 120, move(t, 0, 4)), 90, 20, gray(220));
      return {
        erode: (x, y, noise) => 0,
        over(screen) { ink.label(screen, '4,096 waiting', 440, 120); },
      };
    },
  };
});
```

- **The picture is 640 × 400.** Keep a margin of 20.
- **`cases`** maps each case id to its tab name. The first is the cover: it
  plays before the reader picks one, and its last frame is what print shows. Use the case the claim is about.
- **`end`** is the length in seconds, 3 to 8, and longer for the case the claim is about. The last frame must tell the
  result on its own, since reduced motion shows only that.
- **`beats`** are the captions, in the page's language: when each starts, then
  one short sentence. Two to five per case, the first at 0. Together they
  are the text for a screen reader.
- **`draw` is a pure function of `t` and `name`.** The reader drags time both
  ways. Keep no state between calls, and take chance only from `randoms`.
- **`c` prints as halftone.** Brightness sets the size of each dot, so shade
  with greys, 40 to 255, and set solid objects apart with a dark gap. Any fill redder
  than it is green prints pink: keep pink for the part that breaks.
- **`draw` may return `over` and `erode`**, either or neither. Both use the
  same 640 × 400 coordinates.
- **`over(screen)`** draws on top, sharp: labels, thin lines, single sparks.
  Use `#edece7`, `#9e9e9e` for a quiet label and `#ff8fb1` for the failure.
- **`erode(x, y, noise)`** eats the print: 0 keeps a dot, between turns it pink, 1 removes it.
- **`step`** is the dot size, 2.2 to 2.8. Smaller shows more detail and costs more time.

| Helper | Gives |
| --- | --- |
| `move(t, from, to)` | 0 to 1 between two times, eased; `seg` is the same, linear |
| `settle(t, omega)` | A spring that arrives without overshoot; 6 is heavy, 12 is quick |
| `ring(t, omega, decay)` | A swing between −1 and 1 that starts at 0 and dies out; 0 while `t` is negative, so pass `t - hit` |
| `randoms(seed, count)` | The same chance numbers on every call |
| `gray(v)`, `lerp`, `clamp`, `ease`, `TAU` | As named |
| `ink.ellipse(c, x, y, rx, ry, fill, angle)` | An ellipse |
| `ink.shape(c, points, fill)`, `ink.line(c, points, stroke, width)` | A polygon, a rounded line |
| `ink.lit(c, x, y, radius, bright, dark)`, `ink.down(c, top, bottom, ...greys)` | Fills that shade from a point, or from top to bottom |
| `ink.label(screen, text, x, y, { color, align, size })` | A label, never under 10px on screen; leave room for it to grow on a phone |

Give a thing weight: it anticipates, moves, overshoots or settles, and what it
touches answers a moment later. Stagger the parts. One event at a time.

## Files

- `engine.js` prints and plays a scene. Copy it unchanged. A page calls
  `sceneArt.mount(host)` on an element with `data-scene` and gets
  `play(caseId)` and `resize()` back; `mount` takes the first case when the id
  is unknown.
- `scene.css` styles the caption, Replay and the time slider.
- `scene.go` builds the preview and the frame sheet. It needs Google Chrome;
  set `CHROME` to use another Chromium.
