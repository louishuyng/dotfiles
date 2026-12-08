---
name: annotate-evidence
description: "Mark up a screenshot or a video frame with numbered red boxes and a panel beside it that explains each box in plain words, so a reader who was not in the investigation understands it in one look. Use when a screenshot or video goes to someone else: a customer's error for a manager, a PR's evidence, a ticket comment, a message to a customer's IT team, or when the user asks to highlight, annotate, box or explain an image. implement's evidence.md and diagnosing-bugs can call it."
---

# Annotate evidence

A raw screenshot makes the reader hunt. An annotated one points at the few
things that matter and says what each means. The output is one image: the
original with numbered boxes, and a white panel on its right with a title,
one line per number, and a one-line verdict.

[annotate.sh](annotate.sh) in this skill folder draws it with ImageMagick 7
(`brew install imagemagick`). The same script works for a web or mobile
screenshot and for one video frame. Media-specific steps are in their own
files:

| Media | File |
|---|---|
| Screenshot, from a customer or from your own capture | [screenshot.md](screenshot.md) |
| Video, a recorded flow with a marked-up key moment | [video.md](video.md) |

## Rules for every annotation

1. **Decide the message first.** Write the footer before the boxes: the one
   sentence the reader must take away, such as "Blocked at the identity
   provider, before our app. Fix: the customer's IT, in their IdP."
2. **Box only what supports the footer.** Three to six boxes. A box for every
   field is a box for none.
3. **Number in reading order**, top to bottom, left to right. The panel text
   for a number says what the boxed thing *means*, not what it says. Bad:
   "Error code 530004". Good: "Error 530004: the customer requires a compliant
   device and does not trust devices from another company."
4. **Back each claim.** If a line says something the image does not show (a
   tenant belongs to the customer, a request never reached the server), you
   must have checked it, and the message that goes with the image names the
   check.
5. **Write for the reader.** Plain words, no internal jargon in a
   customer-facing image.
6. **Keep private data in proportion.** A customer's own screenshot may show
   their email and IP; that is fine for an internal message or a reply to that
   customer. For a PR or a ticket, crop or blur emails, IPs and tokens first,
   and name users by role.
7. **Look at the result** before you send it. Open the PNG, check that every
   box sits on its target and no badge hides the text it points at. Move a box
   by a few pixels and run again.

## Spec file

One line per item. `#` starts a comment.

```text
title Why the user cannot sign in
# box x1,y1 x2,y2 text  (pixels of the input image, top-left origin)
box 255,37 494,61 Tenant 44459663-... is the customer's Microsoft tenant. It matches their SSO connection.
box 396,365 478,382 Error 530004: the customer requires a compliant device and does not trust devices from another company.
footer Blocked at Microsoft, before our app. Fix: the customer's IT, in Microsoft Entra.
```

```bash
<skill-dir>/annotate.sh in.png spec.txt out.png
```

- Boxes are numbered in the order they appear in the file.
- The badge sits left of a box, or right of it when the box touches the left
  edge.
- The script stops on a box outside the image or a line it does not know.
- Environment overrides: `ANNOTATE_COLOR`, `ANNOTATE_FONT`,
  `ANNOTATE_FONT_BOLD` (font file paths; the defaults are macOS Arial) and
  `ANNOTATE_PANEL_WIDTH` (default 520).

## Delivering it

- To a manager or a customer: put the image in a page or a message with the
  verdict first, the evidence you checked, and the action. Attach the image;
  the boxes carry the explanation, the message carries the proof.
- In a PR: upload it as the `implement` skill's
  [evidence.md](../implement/evidence.md) describes, inside the scenario block
  it proves.
- In a ticket comment: attach it and put the verdict in the comment text.
