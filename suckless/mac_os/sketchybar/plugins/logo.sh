#!/bin/bash
# Logo animation: logo.sh <frame dir> <seconds per frame> <rest seconds>
# Plays the frames (NN.png, in name order) once, then rests on the first frame — a short burst now and then costs far less than a constant loop.
# Started by sketchybarrc; a new run replaces the old one (pid file). Ends when SketchyBar quits. motion.sh stops it while the screen is locked.
# With Reduce Motion (Accessibility) the logo stays on its first frame.
PID="$HOME/.cache/sketchybar/logo.pid"
kill "$(cat "$PID" 2>/dev/null)" 2>/dev/null
[ "$(defaults read com.apple.universalaccess reduceMotion 2>/dev/null)" = 1 ] && exit 0
echo $$ > "$PID"
while :; do
  for f in "$1"/*.png; do sketchybar --set logo background.image="$f" 2>/dev/null || exit 0; sleep "$2"; done
  sketchybar --set logo background.image="$1/00.png" 2>/dev/null || exit 0
  sleep "$3"
done
