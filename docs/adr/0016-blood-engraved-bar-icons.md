# Engrave the bar's icons in Blood

Superseded on 2026-12-31 by [ADR 0018](0018-still-geist-bar-icons.md), which keeps the three levels.

Accepted on 2026-12-25 by the dotfiles owner, who asked for every SketchyBar icon in the style of
[blood-lang.org](https://blood-lang.org/) and chose the pictures from a page of samples.

## Context

The icons were font glyphs, pixel art and PNG folders from several sources. They differed in size and
weight, and a charging battery looked like the CPU cat. Cells had their own padding, so some groups
were loose and others tight. Most readings had two levels, normal and alarm, which left no time to act.

## Decision

- **One style.** `dotbin` draws each icon as a grey engraving with one blood red. Red means blood, so
  green stays only in popup text. Codex, Claude and Grok keep their own marks.
- **One spacing rule.** 12 pt between any two things and 6 pt from an icon to its text, measured from
  the ink. A `Frame` holds the ink's edges, so a new icon follows the rule without its own padding.
- **Three levels.** Fine, watch and act, listed in the
  [bar's README](../../desktop/sketchybar/README.md#icons-and-levels). The levels of CPU,
  battery and Wi-Fi drop only once the reading is 5 past the threshold.
- **One loop.** A cell writes the frames its icon plays, a reel, to a file. `dotbin bar reels` plays all
  of them on a 200 ms grid, so frames that fall together go to SketchyBar in one command. It replaces
  the separate loops of the cat, the logo and the agents' face.
- **Motion says something.** The logo, cursor, heart, eye and cassette loop. Every other icon moves
  only when its reading changes, or while the battery charges.

## Update, 2026-12-25: palettes

The owner found one red dull, so `PALETTE` picks the pigment that prints where blood did. Only the pigment
changes: the engraving, the spacing and the levels stay. In a palette without red, red on the bar only
means act now. `blood` and `organs` also use red for fine readings, so there the badge tells them apart.

## Trade-offs

- **CPU.** SketchyBar uses 5.9 % of one core instead of 5.0 %, and `dotbin` 0.9 % in both. Each is the
  mean of three 25-second runs, taken in turn, with no music and no agent at work. If that matters,
  lengthen the logo's rest in `icon_reels.blood` first.
- **Code instead of files.** Changing a picture needs a build, where a PNG could be swapped.
- **The notch.** Wi-Fi names are cut to 12 characters and a failed CI run reads "✗ ci", with its number in
  the popup. With all three agents at 100 %, ten containers and a failed run, the "✗" is still hidden.
- **Holidays.** The clock's icon no longer marks them. The calendar popup does.
- **App icons.** They are engraved from the app itself, so the app font and `app_icons.lua` of the
  `icons` bootstrap task are unused.
