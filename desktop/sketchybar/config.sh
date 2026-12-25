#!/bin/bash
# This is the only file you need to edit.
BAR_STYLE=omarchy                             # island (rounded islands) | omarchy (one flat full-width strip). Same items, popups and clicks either way. Run sketchybar --reload after changing
THEME=auto                                    # dark | light | auto (follows the macOS appearance). Run sketchybar --reload after changing
PALETTE=hacker                                # colour of the icons: blood | venom (green) | vein (blue) | bruise (violet) | bone (ivory) | crt (amber) | tron (cyan) | cyber (neon pink, cyan and lime) | hacker (the colours of a terminal, green first) | organs (a colour for each icon) | dusk (orange to blue across the bar). Red still means act now. Run sketchybar --reload after changing
NOTCH_H=28                                    # island (bar) height — one value with or without a notch. omarchy adds 4: 28 + 4 = 32 = this Mac's notch height (NSScreen safeAreaInsets.top)
BAR_H=$NOTCH_H                                # same bar height on displays without a notch (formerly 24 = the pre-island menu bar height; unified 10-06)
BAR_POSITION=top                              # top | bottom. At the bottom there is no notch, so the items run straight on. Spaceman's gaps.top / gaps.bottom (spaceman/config.toml) must follow. Run sketchybar --reload after changing
BAR_DISPLAY=main                              # display to show the bar on: main (the menu bar display) or a SketchyBar display number (arrangement-id from sketchybar --query displays)
BAR_OPACITY=100  # bar opacity % (100 = opaque, 0 = transparent). Run sketchybar --reload after changing
BAR_BLUR=0       # blur behind the bar (0 = off). macOS 27: with blur on, the bar turns opaque after wake or a monitor change — keep off
POPUP_OPACITY=85   # popup opacity %
POPUP_BLUR=20   # popups are redrawn on every open, so no blur problem
LOGO=mask                                      # logo left of the workspace name (omarchy style): mask (a smiling mask that tips off a skull) | pi (Raspberry Pi with a skull for a chip; the skull shakes, the light blinks) | spider (its body is a router, drawn by dotbin; it walks, then rests) | skull (pixel skull in a tactical helmet, eyes flicker on) | hoodie (the same skull in a hood) | loop (DevOps infinity loop) | dolphin (frames in assets/logo/dolphin) | laravel (Laravel mark with a light sweep, frames in assets/logo/laravel) | golang (the old ettercap icon from Kali, frames in assets/logo/golang). Run sketchybar --reload after changing
TERMINAL_APP="Rex"                      # terminal opened from popups
CAL_NEXT=0                                    # next-event text on the left island ("10:00 standup +8m"). 0 = off, 1 = on. Separate from the calendar popup
CAL_WINDOW_MIN=60                             # only events within this many minutes are shown on the bar
CWD_FILE="$HOME/.cache/sketchybar/cwd"
WORK_DIR="$HOME"                    # ports popup: shows only servers started under this folder — change it (your projects folder)
HOLIDAY_CAL="Ngày lễ ở Việt Nam"                              # name of a subscribed holiday calendar in Calendar.app, e.g. "US Holidays" or "대한민국 공휴일"; empty = no holidays

# pilo cell: live agents in Rex as an eye. 0 = off
PILO_ISLAND=1
PILO_ANIM=1                                   # the eye moves. 0 = still image (macOS Reduce Motion also stops it)

# auto-maximize new windows (Rectangle, keeping the window gap). 0 = off. Excluded apps are a regex (app names)
AUTOMAX=0
# to maximize only listed apps, put an app-name regex in AUTOMAX_INCLUDE — e.g. AUTOMAX_INCLUDE=""   # e.g. "^(Google Chrome|Safari|Ghostty|Code)$"
# if empty, everything except the excluded apps below
AUTOMAX_INCLUDE=""   # e.g. "^(Google Chrome|Safari|Ghostty|Code)$"
AUTOMAX_EXCLUDE="^(System Settings|시스템 설정|Calculator|계산기|Finder|iPhone Mirroring|iPhone 미러링|Rectangle)$"

# settings circle glyph. The font is a Nerd Font
SETTINGS_GLYPH=$'\xf3\xb0\x98\xae'   # U+F062E vertical sliders (nf-md-tune) — by request
SETTINGS_FONT="JetBrainsMono Nerd Font Mono:Regular:14.0"
