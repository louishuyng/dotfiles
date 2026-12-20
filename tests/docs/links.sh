#! /bin/bash
# Fail when a relative Markdown link in a tracked doc points at a missing file.
set -e

repo_root=$(cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$repo_root"
missing=0
while IFS= read -r -d '' file; do
  # Skip fenced code blocks, then take every ](target) on the line.
  while IFS= read -r target; do
    target=${target%%#*}
    target=${target%% *}
    [[ -n "$target" ]] || continue
    case "$target" in http://* | https://* | mailto:* | /* | '<'*) continue ;; esac
    if [[ ! -e "$(dirname "$file")/$target" ]]; then
      printf '  [FAIL] %s -> %s\n' "$file" "$target" >&2
      missing=$((missing + 1))
    fi
  done < <(awk '/^[[:space:]]*```/ { fenced = !fenced; next } !fenced' "$file" | grep -oE '\]\([^)]+\)' | sed -E 's/^\]\(//; s/\)$//')
# Vendored skills, and plans and specs that record old paths, are not maintained docs.
done < <(git ls-files -z -- '*.md' ':!ai/vendor' ':!ai/skills' ':!ai/pi/agent/skills' ':!docs/superpowers' ':!docs/plans' ':!desktop/sketchybar/README.upstream.md')
((missing == 0)) || { printf '  [FAIL] %d broken links\n' "$missing" >&2; exit 1; }
printf '  [OK] Markdown links resolve\n'
