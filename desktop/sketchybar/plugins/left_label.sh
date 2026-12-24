#!/bin/bash

# Spaceman names workspaces by letter (spaceman/config.toml); show the full name.
focused_workspace() {
  local ws
  ws=$(timeout 3 spaceman ctl status | bjq -r '.active_workspaces[0] // empty') || return 1
  case "$ws" in
    D) echo Dev ;;
    T) echo Terminal ;;
    W) echo Web ;;
    C) echo Chat ;;
    R) echo Reading ;;
    P) echo Planing ;;
    A) echo Any ;;
    I) echo Inbox ;;
    V) echo Virtual ;;
    '') return 1 ;;
    *) echo "$ws" ;;
  esac
}

resize_left_label() {
  local item="$1" text="$2" cache="$HOME/.cache/sketchybar/$3"
  local lock="$HOME/.cache/sketchybar/front_app.lock" acquired=0
  local old_width padding width query props
  # A holder killed mid-update (reload, sleep) never removes the lock; holders finish in ~2s.
  [ -d "$lock" ] && [ $(( $(date +%s) - $(stat -f %m "$lock") )) -gt 10 ] && rmdir "$lock" 2>/dev/null || true
  for _ in $(seq 40); do
    if mkdir "$lock" 2>/dev/null; then acquired=1; break; fi
    sleep 0.05
  done
  [ "$acquired" = 1 ] || return 0
  trap 'rmdir "$HOME/.cache/sketchybar/front_app.lock" 2>/dev/null' EXIT

  # Read after taking the lock so queued events use the current workspace/app.
  if [ "$item" = wordmark ]; then
    text=$(focused_workspace) || return 0
  elif [ -z "$SB_BOOT" ]; then
    local front
    front=$(lsappinfo info -only name "$(lsappinfo front)" 2>/dev/null | perl -ne 'print /^"LSDisplayName"="(.*)"$/ ? $1 : /^"([^\"]+)"/ ? $1 : "" if $. == 1')
    if [ -n "$front" ]; then
      case "$front" in
        'Visual Studio Code'|Code) text=code ;;
        'Google Chrome') text=chrome ;;
        *) text=$(tr '[:upper:]' '[:lower:]' <<< "$front") ;;
      esac
    fi
  fi
  [ -n "$text" ] || return 0
  if [ "$text" = "$(cat "$cache" 2>/dev/null)" ]; then
    [ -n "$LEFT_ICON" ] && sketchybar --set "$item" icon="$LEFT_ICON"
    return 0
  fi

  for _ in 1 2 3; do
    query=$(sketchybar --query "$item")
    [ -n "$query" ] && break
    sleep 0.05
  done
  props=$(printf '%s' "$query" | "$HOME/.local/bin/dotbin" sb label-props) || return 0
  read -r old_width padding <<< "$props"
  width=$(( $("$HOME/.local/bin/dotbin" sb width "$text") + padding ))

  if [ -n "$SB_BOOT" ]; then
    sketchybar --set "$item" ${LEFT_ICON:+icon="$LEFT_ICON"} label="$text" label.width="$width"
  else
    # One SketchyBar command swaps icon, title and the media width together, so no frame shows them out of step.
    LEFT_ITEM="$item" LEFT_ICON="$LEFT_ICON" LEFT_TEXT="$text" LEFT_OLD_WIDTH="$old_width" LEFT_WIDTH="$width" \
      LE_GROW="$((width - old_width))" SENDER=media_layout bash "$CONFIG_DIR/plugins/media.sh"
  fi
  printf '%s\n' "$text" > "$cache"
}
