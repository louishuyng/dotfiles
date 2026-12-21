# Evidence for a UI change

A PR that changes what a user sees needs evidence a reviewer can check in one
pass: what to do, what to expect, and the screenshot or video that shows it.
Evidence goes in the PR body, never only in a comment or on the ticket.

## When it is required

Any PR that changes a screen, component, text or interaction. Capture it while
you verify, not when you write the PR. If you cannot capture it (no
environment, a flag is off), say why in the PR body.

## Choose the format

Decide per AC, before you capture. Ask: if the reviewer sees only the last
frame, can they tell the AC passes?

- **Yes: a screenshot.** Text, layout, an element that shows or does not
  show, a permission, a style.
- **A change to something that already exists: before and after**, side by
  side (see below).
- **No: a video.** The proof is a sequence or a change over time: a tap or
  click and its result, a refresh or async update, a loading state, an
  animation, a gesture, hover, focus or drag, a flow of several steps, or a
  bug where nothing happens or the screen flickers. A screenshot of the end
  state cannot show that the action caused it.
- **GIF or MP4:** a GIF for one interaction of 10 seconds or less; it plays
  inline anywhere, table cells included. An MP4 for longer flows with a
  caption on each step.
- **Invisible behaviour** (a request, a payload, a console or log message, an
  analytics event): a code block with the actual JSON or response, not a
  screenshot of DevTools. Text can be searched and copied. For speed, a
  before/after table, as [performance.md](../diagnosing-bugs/performance.md)
  shows.
- **A flow between services or a state change:** a Mermaid diagram in the PR
  body.

## One block per scenario

Group the acceptance criteria into scenarios a reviewer can repeat. Each
scenario gets one block:

````markdown
### AC 3: a read-only user sees no Delete button

1. Sign in on staging as a read-only user.
2. Open project Demo.
3. Click the **Settings** tab.

Expected: no **Delete project** button.

https://github.com/user-attachments/assets/<id>
````

- The heading names the AC and the result in plain words.
- Steps are a numbered list, one action per step. Never chain actions with
  arrows or commas on one line.
- Name the user by role, the URL or record, and the exact control in bold.
  Never a password.
- `Expected:` is one line.
- The media URL stands alone on its own line, with a blank line above and
  below. GitHub renders a video player or image only there; inside a bullet it
  renders as a bare link.

Failing or partly passing scenarios go first. Show at most five blocks. Put
the rest under one `<details>` element, with a blank line after `<summary>` so
the Markdown inside still renders:

````markdown
<details>
<summary>AC 9 to 12: filters and Reset</summary>

### AC 9: ...

</details>
````

## Before and after

For a visual change, compare in a table so the two images sit side by side:

```markdown
| Before | After |
|---|---|
| <img src="https://github.com/user-attachments/assets/<id>" width="400"> | <img src="https://github.com/user-attachments/assets/<id>" width="400"> |
```

For a change that ships on more than one platform (iOS and Android, or desktop
and mobile web), put the platforms side by side in one table per scenario:

```markdown
| iOS | Android |
|---|---|
| <img src="https://github.com/user-attachments/assets/<id>" width="320"> | <img src="https://github.com/user-attachments/assets/<id>" width="320"> |
```

Phone screenshots get `width="320"` so two fit the column; desktop frames
alone get `width="860"`.

## Media in a table

A table cell holds the media itself, never a file name. Use
`<img src="..." width="...">` for a screenshot or a GIF. GitHub plays an MP4
only on its own line, so for a video the cell links to the scenario block that
holds it, such as `[▶ AC 4](#ac-4-sync-now-refreshes-the-list)`.

## Capture

- Screenshot: crop to the changed area plus enough context to find it. One
  idea per image. Save as PNG; JPEG is for video frames only.
- Video: 60 seconds or less, one to three ACs, a caption on each step. Record
  only the steps in the block, at a speed a reader can follow. MP4 (H.264),
  under 10 MB. To shrink one:
  `ffmpeg -i in.mov -c:v libx264 -crf 23 -vf "scale=-2:1280" -an out.mp4`.
- Capture while you test, with the same tool, not in a second run after the
  checks pass. Read the screen as text first (DOM, accessibility tree, view
  hierarchy), so the evidence proves what the text check already found.
- When the reader must notice something specific in a screenshot or a video
  frame, mark it up with numbered boxes and an explanation panel: follow the
  [annotate-evidence](../annotate-evidence/SKILL.md) skill.
- Make a GIF from the MP4 with a palette, so text stays sharp:
  `ffmpeg -i in.mp4 -vf "fps=10,scale=960:-1:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse" out.gif`.
  Use `scale=480:-1` for a phone recording. Keep it under 10 MB; GitHub
  rejects larger images.
- Capture at the screen's own resolution with the platform's tool below. Never
  use the screenshot an agent tool returns to the model, such as a browser
  pane's or the Chrome extension's: it is scaled down (a 1440x900 viewport
  comes back as 800x500) and JPEG-compressed, so its text is blurry on the PR.
- To look at a capture yourself, read a small copy, not the capture. A
  2900 px image costs about 5,000 tokens each time it is read; a 1400 px copy
  costs about 1,800 and still shows the text: `sips -Z 1400 shot.png --out
  shot-view.png` on macOS, or `magick shot.png -resize '1400x1400>'
  shot-view.png`. Attach the full-size capture to the PR.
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

### Mobile app

Capture on the iOS Simulator and the Android emulator by default. They give
pixel-exact PNGs at the device's native scale with no extra tools. Use a real
device only for what a simulator cannot show: camera, push, haptics,
biometrics, real performance.

| | iOS Simulator | Android emulator or device |
|---|---|---|
| Clean status bar | `xcrun simctl status_bar booted override --time 9:41 --batteryLevel 100 --cellularBars 4` | `adb shell settings put global sysui_demo_allowed 1`, then `adb shell am broadcast -a com.android.systemui.demo -e command enter` and `-e command clock -e hhmm 0941` |
| Screenshot | `xcrun simctl io booted screenshot out.png` | `adb exec-out screencap -p > out.png` |
| Video | `xcrun simctl io booted recordVideo --codec=h264 out.mp4`, stop with Ctrl-C | `adb shell screenrecord /sdcard/out.mp4` (3 minutes at most), then `adb pull /sdcard/out.mp4` |
| Reset | `xcrun simctl status_bar booted clear` | `adb shell am broadcast -a com.android.systemui.demo -e command exit` |

- Pass `--codec=h264` to `recordVideo`. The default HEVC does not play in
  every browser.
- Name the device and OS version in the PR body, such as "iPhone 16 Pro,
  iOS 18.1, Simulator".
- If the project already has Maestro or Detox flows, capture from them
  (Maestro `takeScreenshot` and `startRecording`), so a reviewer can rerun the
  same steps. Do not add one only for evidence.
- Real iPhone: QuickTime, New Movie Recording, with the iPhone as the source,
  for video; Xcode, Devices and Simulators, Take Screenshot, for stills.

## Upload to GitHub

GitHub has no API for PR attachments. Upload through the PR page in a browser
signed in to GitHub:

1. Open the PR as a draft: `gh pr create --draft ...`.
2. On the PR page, dispatch a synthetic `paste` event with a `File` built from
   the file's bytes into the comment textarea,
   `textarea[aria-label="Markdown value"]`. One event can carry several files.
3. Wait until the textarea holds a `https://github.com/user-attachments/assets/`
   URL, copy it, and clear the textarea. Do not submit the comment.
4. Put the URLs into the body file and run `gh pr edit <n> --body-file <file>`.
5. Open the PR page and check that every video plays and every image shows.
6. Mark the PR ready: `gh pr ready <n>`.

On GitLab, upload with `glab api projects/:id/uploads -F file=@<path>` and put
the returned Markdown into the MR description.
