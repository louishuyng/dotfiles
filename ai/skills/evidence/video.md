# Annotate a video

Rules and the spec format are in [annotate.md](annotate.md). Recording
(frames, captions, ffmpeg concat, GIF) is in *Capture* in
[SKILL.md](SKILL.md#capture).

Every video is annotated at two levels:

- **Each step frame:** one red box on the control the step acts on, under
  the step caption. No panel.
- **The result frame:** numbered boxes and a panel, where the result shows:
  the error appears, the count changes, the card disappears.

## Steps

1. Record the flow as frames, as *Capture* says. Before you capture the key
   frame, read the box coordinates in the same step (`locator.boundingBox()`
   on web, the view hierarchy on mobile, as [screenshot.md](screenshot.md)
   says), so they match that frame. Do the same for the control each step acts
   on. From a screen recording instead, pull each frame with
   `ffmpeg -ss <time> -i in.mp4 -frames:v 1 frame-07.png`.
2. Box each step frame:
   `magick frame-03.png -fill none -stroke red -strokewidth 3 -draw "rectangle x1,y1 x2,y2" frame-03.png`.
3. Write one spec file for the key frame. Its footer is the result the video
   proves, such as "The Delete button is gone for a read-only user."
4. Annotate the key frame:

   ```bash
   <skill-dir>/annotate.sh frame-07.png spec.txt frame-07-annotated.png
   ```

5. Make every frame the same size. The annotated frame is wider by the panel,
   and ffmpeg needs one size for the whole video. Pad the plain frames to it:

   ```bash
   size=$(magick identify -format '%wx%h' frame-07-annotated.png)
   for f in frame-*.png; do
     [ "$f" = frame-07-annotated.png ] && continue
     magick "$f" -background white -gravity west -extent "$size" "$f"
   done
   ```

6. In the ffmpeg concat list, replace the key frame with the annotated one and
   hold it for 3 to 4 seconds, long enough to read the panel. Plain frames keep
   their usual duration.
7. Watch the result once at normal speed. The reader must have time to read
   each number before the video moves on.

## Gotchas

- Annotate a JPEG video frame only after you convert it to PNG; red boxes on
  JPEG compress to a blur.
- For a GIF, keep the panel text at 15 points or larger; the palette step
  softens small text.
