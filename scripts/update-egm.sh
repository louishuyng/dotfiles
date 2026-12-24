#! /bin/bash
# Refresh the vendored Elephant-Goldfish Model (native plugins are synced separately).
# Usage: scripts/update-egm.sh [git-ref]   (default: the ref in ai/vendor/egm/vendor.json)
set -e
exec "$HOME/.local/bin/agent-hub" -root "$(cd "$(dirname "$0")/.." && pwd)" vendor update egm "$@"
