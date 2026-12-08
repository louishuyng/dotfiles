# Annotate a screenshot

Shared rules and the spec format are in [SKILL.md](SKILL.md).

## 1. Get the image at full size

- **Your own capture:** take it as
  [evidence.md](../implement/evidence.md#capture) says, at the screen's own
  resolution, as PNG. Never annotate the scaled screenshot an agent tool
  returns to the model; the boxes would be drawn on blurry text.
- **A customer's image:** use the file as sent. Run
  `magick identify <file>` to get its size; box coordinates are in its pixels.
  Convert WebP or HEIC to PNG first: `magick in.webp in.png`.

## 2. Find box coordinates

- **A web page you control:** read them from the DOM in the same session that
  took the screenshot, so they match exactly. Multiply by the device scale
  factor when it is not 1:

  ```js
  const r = await page.getByText('Error Code').boundingBox();
  console.log(r.x, r.y, r.x + r.width, r.y + r.height);
  ```

- **An iOS app:** read the element's frame from the view hierarchy (XCUITest
  `element.frame`, or your test tool's inspector). Frames are in points;
  multiply by the screen scale (3 on most current iPhones) to get the pixels
  of a Simulator screenshot.
- **An Android app:** `adb shell uiautomator dump /sdcard/ui.xml`, then
  `adb pull /sdcard/ui.xml`. Each node's `bounds="[x1,y1][x2,y2]"` is already
  in screenshot pixels.
- **Someone else's image:** estimate from the image. Read it once with a
  2-pixel stroke draft, adjust, and run again. Text rows in a desktop
  screenshot are usually 13 to 16 pixels high, about three times that on a
  phone; pad each box by 2 to 3 pixels.

## 3. Draw and check

```bash
<skill-dir>/annotate.sh in.png spec.txt out.png
```

Open `out.png`. Every box must frame its target, and no badge may cover the
text it points at. If one does, widen the box on the badge side or move the
box. Keep the spec file next to the output so the next person can change one
line instead of starting over.

## Gotchas

- Coordinates from a customer's screenshot in chat may be in the displayed
  size, not the file's. Measure on the file.
- A long URL bar: box only the part that matters, such as the tenant ID, not
  the whole URL.
- A phone screenshot is tall and narrow, so the panel beside it stays short.
  Set `ANNOTATE_PANEL_WIDTH=600` or more so the lines do not wrap into a
  thin column.
