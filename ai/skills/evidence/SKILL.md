---
name: evidence
description: "Choose, capture and annotate proof for a change or a bug: a screenshot when one still image is plain, an annotated video for behaviour, on web, iOS or Android. Use whenever a task captures evidence for a PR, a ticket, a manager or a customer, or the user asks to highlight, box, annotate or explain a screenshot or video."
---

# Evidence

This skill says what to capture and how. The layout of a PR body and the upload
are in the `implement` skill's [evidence.md](../implement/evidence.md); every
other destination is in *Delivering it* below.

## Choose the format

Decide per AC, before you capture. Ask: if the reader sees one still image,
is the result plain?

- **Yes: a screenshot.** Text, layout, a style, an element that shows or does
  not show for a role.
- **A change to something that already exists: before and after**, side by
  side.
- **No: a video.** The proof is behaviour: a tap or
  click and its result, a refresh or async update, a loading state, an
  animation, a gesture, hover, focus or drag, a flow of several steps, or a
  bug where nothing happens or the screen flickers. A screenshot of the end
  state cannot show that the action caused it.
- **Unsure: a video.**
- **GIF or MP4:** a GIF for one interaction of 10 seconds or less; it plays
  inline anywhere, table cells included. An MP4 for longer flows.
- **Invisible behaviour** (a request, a payload, a console or log message, an
  analytics event): a code block with the actual JSON or response, not a
  screenshot of DevTools. Text can be searched and copied. For speed, a
  before/after table, as [performance.md](../diagnosing-bugs/performance.md)
  shows.
- **A flow between services or a state change:** a Mermaid diagram.

## Capture

- Screenshot: crop to the changed area plus enough context to find it. One
  idea per image. Save as PNG; JPEG is for video frames only.
- Video: 60 seconds or less, one to three ACs, a caption on each step. Record
  only the steps of the scenario, at a speed a reader can follow. MP4 (H.264),
  under 10 MB. To shrink one:
  `ffmpeg -i in.mov -c:v libx264 -crf 23 -vf "scale=-2:1280" -an out.mp4`.
- Capture while you test, with the same tool, not in a second run after the
  checks pass. Read the screen as text first (DOM, accessibility tree, view
  hierarchy), so the evidence proves what the text check already found.
- Make a GIF from the MP4 with a palette, so text stays sharp:
  `ffmpeg -i in.mp4 -vf "fps=10,scale=960:-1:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse" out.gif`.
  Use `scale=480:-1` for a phone recording. Keep it under 10 MB; GitHub
  rejects larger images.
- Capture at the screen's own resolution with the platform's tool: *Web*
  below, or [mobile.md](mobile.md) for an iOS or Android app. Never
  use the screenshot an agent tool returns to the model, such as a browser
  pane's or the Chrome extension's: it is scaled down (a 1440x900 viewport
  comes back as 800x500) and JPEG-compressed, so its text is blurry.
- To look at a capture yourself, read a small copy, not the capture. A
  2900 px image costs about 5,000 tokens each time it is read; a 1400 px copy
  costs about 1,800 and still shows the text: `sips -Z 1400 shot.png --out
  shot-view.png` on macOS, or `magick shot.png -resize '1400x1400>'
  shot-view.png`. Deliver the full-size capture.
- Before you upload, run `file <image>` and check the pixel size matches the
  viewport times its scale. Open one image and check that its text is sharp.
- Use mock or test data only: no real user data, tokens or internal URLs in
  any frame.

### Web

- Use Playwright `page.screenshot()` or Aside. Crop with
  `locator.screenshot()` or `page.screenshot({ clip })`, not by shrinking the
  image.
- Desktop: viewport 1440x900.
- Mobile web: capture it too whenever the change touches a responsive layout.
  Use a Playwright device descriptor, such as `devices['iPhone 15']` or
  `devices['Pixel 7']`, so the viewport, device scale factor, touch and user
  agent match a phone. Resizing a desktop window gives the layout at scale 1
  without touch, which hides tap-target and hover bugs.
- With Aside, the REPL sandbox cannot write to the host. Print
  `page.screenshot({type: 'png'})` as base64 to stdout, redirect it to a file,
  and decode it locally. Never print base64 into the conversation. Add captions
  with ImageMagick and join frames with an ffmpeg concat list; Homebrew ffmpeg
  has no `drawtext` filter.

## Annotate

Annotate every video. Annotate a screenshot when the reader must notice
something specific, or when it goes to someone who was not in the
investigation. The rules and the spec format are in
[annotate.md](annotate.md); the steps for each medium have their own file:

| Media | File |
|---|---|
| Screenshot, from a customer or from your own capture | [screenshot.md](screenshot.md) |
| Video, a recorded flow | [video.md](video.md) |

## Delivering it

- To a manager or a customer: put the media in a page or a message with the
  verdict first, the evidence you checked, and the action. Attach the file;
  the boxes carry the explanation, the message carries the proof.
- In a PR: lay it out and upload it as
  [evidence.md](../implement/evidence.md) describes, inside the scenario block
  it proves.
- In a ticket comment: attach it and put the verdict in the comment text.
