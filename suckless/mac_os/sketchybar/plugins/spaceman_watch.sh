#!/bin/bash
# Spaceman has no workspace-change hook, but its agent log records every completed switch, including move --follow.
# On start, stop earlier watchers and their tail so they do not pile up on each sketchybar restart.
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
for p in $(pgrep -f '^/bin/bash .*/plugins/spaceman_watch.sh$'); do [ "$p" = $$ ] || { pkill -P "$p" 2>/dev/null; kill "$p" 2>/dev/null; }; done
LOG="$HOME/Library/Application Support/Spaceman/agent.log"
tail -n0 -F "$LOG" 2>/dev/null | while IFS= read -r line; do
  case "$line" in
    *'switch complete:'*) sketchybar --trigger spaceman_workspace_change || exit 0 ;;
  esac
done
