#!/bin/bash
# App-menu popup (rev 10 §1): clicking the app name cell (front_app) shows the front app's menus. Width 248
#   title = app name · Settings… (top, 6 gap below) · menu name rows (›/−) · under the expanded menu '└ item  shortcut'. Only one expanded at a time
#   menus are read with helper/axmenu (Accessibility API) only on an app-name click (no pre-reading on app switch) — drawn at once from a per-app cache, then re-read in the background to refresh
#   hover (front_app.sh) runs prefetch: menus read and rows drawn while closed, then a marker with the app's pid — a click that finds it only opens
#   appmenu.sh render | refresh | prefetch | toggle <menu no.> | press <menu no.> <item no.> [pid at draw time] | settings
CONFIG_DIR="${CONFIG_DIR:-$HOME/.config/sketchybar}"; source "$CONFIG_DIR/colors.sh"; source "$CONFIG_DIR/config.sh"; source "$CONFIG_DIR/plugins/popup.sh"
P="$CONFIG_DIR/plugins"; H="$CONFIG_DIR/helper"; C="$HOME/.cache/sketchybar/appmenu"; mkdir -p "$C"
IFS=$'\t' read -r PID NAME < <("$CONFIG_DIR/helper/axmenu" front)
KEY="$C/$(printf '%s' "$NAME" | md5 | cut -c1-12)"; EXP="$C/expanded"
refresh() { [ -n "$PID" ] && perl -e 'alarm 5; exec @ARGV' "$H/axmenu" menus "$PID" > "$KEY.tmp" 2>/dev/null && [ -s "$KEY.tmp" ] && mv "$KEY.tmp" "$KEY"; rm -f "$KEY.tmp"; }
W=248; ROWS=32
IDX="$HOME/.cache/sketchybar/ti/appmenu.idx"   # "text|color<TAB>file<TAB>width pt" — a hit costs no fork (md5 + sips per row made a render 0.6 s)
img() { # <text> <color> → F IW
  local k="$1|$2" key o=trim; [ "$1" = "−" ] && o="trim sys"   # trim to ink width to align the right edge
  while IFS=$'\t' read -r key F IW; do [ "$key" = "$k" ] && [ -f "$F" ] && return; done 2>/dev/null < "$IDX"
  F="$HOME/.cache/sketchybar/ti/$(printf '%s|t' "$k" | md5 | cut -c1-12).png"
  mkdir -p "${F%/*}"; [ -f "$F" ] || "$H/textpng" "$1" "$2" 12 "$F" $o
  IW=$(( $(sips -g pixelWidth "$F" | awk '/pixelWidth/{print $2}') / 2 )); printf '%s\t%s\t%s\n' "$k" "$F" "$IW" >> "$IDX"; }
render() {
  local ex; ex=$(cat "$EXP" 2>/dev/null); [ "$(cut -f1 <<<"$ex")" = "$NAME" ] && ex=$(cut -f2 <<<"$ex") || ex=""
  local rows=() rights=() bgs=() i=0
  local ACT="@CONFIG_DIR='$CONFIG_DIR' bash '$P/appmenu.sh'"
  rows+=("_"$'\t'"Settings…"$'\t'"$TEXT"$'\t'"CONFIG_DIR='$CONFIG_DIR' bash '$P/appmenu.sh' settings"); rights+=("⌘,|$TEXT3"); bgs+=("")
  while IFS=$'\t' read -r k a b c d e; do
    case "$k" in
      M) rows+=("_"$'\t'"$b"$'\t'"$TEXT2"$'\t'"$ACT toggle $a"); [ "$a" = "$ex" ] && { rights+=("−|$TEXT3"); bgs+=("$BG2"); } || { rights+=("›|$TEXT3"); bgs+=(""); } ;;
      I) [ "$a" = "$ex" ] || continue
         if [ "$d" = 1 ]; then rows+=("_"$'\t'"└ $c"$'\t'"$TEXT"$'\t'"CONFIG_DIR='$CONFIG_DIR' bash '$P/appmenu.sh' press $a $b $PID")
         else rows+=("_"$'\t'"└ $c"$'\t'"$TEXT3"$'\t'); fi
         rights+=("${e:+$e|$TEXT3}"); bgs+=("") ;;
    esac
  done < <(cat "$KEY" 2>/dev/null)
  [ -s "$KEY" ] || { rows+=("_"$'\t'"Reading menus …"$'\t'"$TEXT3"$'\t'); rights+=(""); bgs+=(""); }
  { for r in "${rows[@]:0:$ROWS}"; do printf '%s\n' "$r"; done; for ((j=${#rows[@]}; j<ROWS; j++)); do printf '~\t.\t\t\n'; done; } \
    | "$HOME/.local/bin/dotbin" sb fit 170 | awk -F'\t' -v OFS='\t' '{ gsub(/ /, "\302\240", $2) } 1' | POPUP_W=$W popup_rows front_app "$(tr '[:lower:]' '[:upper:]' <<<"$NAME")"
  # right-side symbols and shortcuts (--text-3) are text images (ink width) with right edge = popup right − 12 (two colors on one row). Expanded menu row background --bg-2. 6 gap below Settings…
  local a=() F IW
  for ((i=0; i<ROWS; i++)); do
    a+=(--set front_app.p.$i background.image.drawing=off background.color=${bgs[$i]:-0x00000000} label.y_offset=0 background.height=24)
    if [ -n "${rights[$i]}" ]; then img "${rights[$i]%|*}" "${rights[$i]#*|}"
      a+=(--set front_app.p.$i background.image="$F" background.image.scale=0.5 background.image.drawing=on background.image.padding_left=$(( W - 11 - IW )) background.image.y_offset=-1); fi   # measured (10-06): ink edge = popup outer right − 12
  done
  a+=(--set front_app.p.0 background.height=30 label.y_offset=3)
  sketchybar "${a[@]}" 2>/dev/null
}
case "$1" in
  refresh) refresh; [ "$(cat "$POPUP_OPEN" 2>/dev/null)" = front_app ] && render ;;
  toggle) cur=$(cat "$EXP" 2>/dev/null); [ "$cur" = "$NAME"$'\t'"$2" ] && rm -f "$EXP" || printf '%s\t%s' "$NAME" "$2" > "$EXP"; render ;;
  press) popup_close_all; [ -n "$4" ] && [ "$4" != "$PID" ] && exit 0; "$H/axmenu" press "$PID" "$2" "$3" ;;   # do not press if the front app changed after drawing (avoids the same number in another app)
  settings) popup_close_all; "$H/axmenu" settings "$PID" || osascript -e 'tell application "System Events" to keystroke "," using command down' ;;
  open) [ "$(cat "$POPUP_OPEN" 2>/dev/null)" = front_app ] && { popup_close_all; exit 0; }   # closing: nothing to draw
    [ -n "$PID" ] && [ "$(cat "$C/ready" 2>/dev/null)" = "$PID" ] && { popup_toggle front_app; exit 0; }
    rm -f "$EXP"; render; popup_toggle front_app; refresh; render ;;   # clicked before the prefetch finished
  prefetch) [ "$(cat "$POPUP_OPEN" 2>/dev/null)" = front_app ] && exit 0   # open: leave the expanded menu alone
    rm -f "$C/ready" "$EXP"; refresh; render; echo "$PID" > "$C/ready" ;;
  *) render ;;
esac
