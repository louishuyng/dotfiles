# Annotate a video

Shared rules and the spec format are in [SKILL.md](SKILL.md). Recording
itself (frames, captions, ffmpeg concat, GIF) is in
[evidence.md](../implement/evidence.md#capture); this file adds the marked-up
moment.

A video proves a sequence. Mark up only the frame where the result shows:
the error appears, the count changes, the card disappears. The other frames
stay plain, with their step caption.

## Steps

1. Record the flow as frames, as evidence.md says. Before you capture the key
   frame, read the box coordinates in the same step (`locator.boundingBox()`
   on web, the view hierarchy on mobile, as [screenshot.md](screenshot.md)
   says), so they match that frame. From a screen recording instead, pull the
   frame with `ffmpeg -ss <time> -i in.mp4 -frames:v 1 frame-07.png`.
2. Write one spec file for the key frame. Its footer is the result the video
   proves, such as "The Delete button is gone for a read-only user."
3. Annotate the key frame:

   ```bash
   <skill-dir>/annotate.sh frame-07.png spec.txt frame-07-annotated.png
   ```

4. Make every frame the same size. The annotated frame is wider by the panel,
   and ffmpeg needs one size for the whole video. Pad the plain frames to it:

   ```bash
   size=$(magick identify -format '%wx%h' frame-07-annotated.png)
   for f in frame-*.png; do
     [ "$f" = frame-07-annotated.png ] && continue
     magick "$f" -background white -gravity west -extent "$size" "$f"
   done
   ```

5. In the ffmpeg concat list, replace the key frame with the annotated one and
   hold it for 3 to 4 seconds, long enough to read the panel. Plain frames keep
   their usual duration.
6. Watch the result once at normal speed. The reader must have time to read
   each number before the video moves on.

## Gotchas

- Annotate a JPEG video frame only after you convert it to PNG; red boxes on
  JPEG compress to a blur.
- For a GIF, keep the panel text at 15 points or larger; the palette step
  softens small text.
