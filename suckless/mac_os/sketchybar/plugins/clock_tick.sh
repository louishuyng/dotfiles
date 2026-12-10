#!/bin/bash
# Clock text: set now, then again on every minute boundary. SketchyBar runs this at start and on wake only —
# an update_freq timer is not tied to the system clock, so a minute display needed a 1 s poll to change on time.
# Each run replaces the previous loop (pid file); the loop ends when SketchyBar quits.
PID="$HOME/.cache/sketchybar/clock.pid"
kill "$(cat "$PID" 2>/dev/null)" 2>/dev/null
tick() { sketchybar --set clock icon="$(date +%m.%d)" label="$(date +%H:%M)"; }
tick
echo $$ > "$PID.owner"   # two runs at once (start, wake) both miss each other in the pid file: the loop that is no longer the owner ends itself ($$ in the subshell is this script's pid)
( trap '' HUP; while sleep $(( 60 - 10#$(date +%S) )); do [ "$(cat "$PID.owner")" = $$ ] && tick || exit 0; done ) >/dev/null 2>&1 &   # 10#: seconds 08 and 09 are not octal
echo $! > "$PID"
