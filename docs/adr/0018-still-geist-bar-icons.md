# Draw the bar's icons still, in one ink

Accepted on 2026-12-31 by the dotfiles owner, who asked for icons in the style of Vercel with sharp lines,
without highlights, effects or motion that slow the bar down.

## Context

The engraved icons of [ADR 0016](0016-blood-engraved-bar-icons.md) had soft shading, a colour each and
widths from 10 to 47 points. The logo, cursor, heart and eye moved all the time, so SketchyBar redrew several
times a second whether or not anything had changed.

## Decision

- **One grid.** Icons follow Vercel's [Geist icons](https://vercel.com/geist/icons): 17 points, lines of 1.
  Geist's own lines are thicker; these are as thin as the letters beside them, so icons and text weigh the same.
  A point is two pixels of a Retina screen, so an edge on a half point is sharp. Every middle is on the middle of
  the bar.
- **One ink.** Colour is only on what an icon measures: a charge, memory, a lamp. Gold and red still mean watch
  and act, now for the whole icon. The one coloured text is the workspace's name, in the green of a terminal,
  because it says where you are.
- **No motion.** The loop that played the icons, the gliding cells, the hover colours, the tape under an open
  cell and the blur behind popups are gone. A cell sends a picture only when it has changed.
- **Groups by what they are for.** On the right: what runs here (Docker, servers), the agents (Rex, Claude,
  Codex, Grok), the machine and its network (chip, battery, Tailscale, Wi-Fi), and the clock. A thin dim rule stands
  between groups. [Omarchy's bar](https://github.com/basecamp/omarchy/blob/master/config/waybar/config.jsonc) uses
  room alone, but with this many icons the owner could not tell the groups apart. Icons are 12 points apart, groups
  about 26.
- **The front app's icon is drawn for the bar**, once for each app, scaled down from the 512-pixel drawing the
  app comes with. SketchyBar's own `app.ID` pictures are scaled and looked blurred.
- **SF Mono at 12.5 points**, on the bar and in its popups. The owner chose it over JetBrains Mono, the terminal's
  font, and IBM Plex Mono. Geist Mono has no letters for much of Vietnamese, so song titles would mix two fonts.
- **At the bottom, on `#141414`.** Without the notch the items run straight on. macOS reserves no room there, so
  Spaceman's `gaps.bottom` is the height of the bar.
- **Popups are drawn before they are needed.** SketchyBar makes a window for each row the first time a popup shows, a
  few in each frame, so the rows of a first popup came in over 200 ms. The bar now opens every popup once out of sight
  after it starts; a recorded first open then takes one or two frames. A panel that is open sends only the rows that
  changed.

## Trade-offs

- **CPU.** At rest SketchyBar uses about 0.6 % of one core instead of 5.4 %, and the 0.5 % of the loop is gone.
  Each is from one run of about a minute with music paused; it rises while apps and workspaces change.
- **An alarm no longer blinks.** It has a colour and a shape of its own, but it does not catch the eye as fast.
- **Fewer logos.** The logos that were drawn or animated are gone from `LOGO`. They remain in the Git history.
- **The network's name** left the bar for the popup. A Mac without a network still reads "off".
