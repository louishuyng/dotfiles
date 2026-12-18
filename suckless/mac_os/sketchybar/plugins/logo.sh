#!/bin/bash
# Logo animation: logo.sh <frame dir> <seconds per frame> <rest seconds> [sway points]
# Plays the frames (NN.png, in name order) once, then rests on the first frame — a short burst now and then costs far less than a constant loop.
# Started by sketchybarrc; a new run replaces the old one (pid file). Ends when SketchyBar quits. motion.sh stops it while the screen is locked.
# Sway: instead of playing the frames in place, the item crawls <sway> points right, the same left, then back, one frame per step (the walk cycle). padding_right takes the opposite value, so the items after the logo stay put.
# With Reduce Motion (Accessibility) the logo stays on its first frame.
PID="$HOME/.cache/sketchybar/logo.pid"
kill "$(cat "$PID" 2>/dev/null)" 2>/dev/null
[ "$(defaults read com.apple.universalaccess reduceMotion 2>/dev/null)" = 1 ] && exit 0
echo $$ > "$PID"
F=("$1"/*.png)
L=11   # the logo's padding_left in sketchybarrc
# One point per step, both paddings in one call: --animate rounds the two separately and the items after the logo jitter by a point (measured 2026-12-18).
sway() { local i=0; for x in $(seq 1 "$1") $(seq $(($1 - 1)) -1 "-$1") $(seq $((1 - $1)) 0); do i=$((i + 1)); sketchybar --set logo padding_left=$((L + x)) padding_right=$((-x)) background.image="${F[i % ${#F[@]}]}" 2>/dev/null || exit 0; sleep 0.1; done; }
while :; do
  if [ -n "$4" ]; then sway "$4"; else for f in "${F[@]}"; do sketchybar --set logo background.image="$f" 2>/dev/null || exit 0; sleep "$2"; done; fi
  sketchybar --set logo background.image="$1/00.png" 2>/dev/null || exit 0
  sleep "$3"
done
