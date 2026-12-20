#! /bin/bash
set -e

script_dir=$(cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
info() { printf '  [INFO] %s\n' "$*"; }
fail() { printf '  [FAIL] %s\n' "$*" >&2; exit 1; }

platform=
tui=true
args=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --platform)
      [[ $# -ge 2 ]] || fail '--platform needs mac, arch, or debian.'
      platform=$2; shift ;;
    # These already say what to run or print, so they go straight to the engine.
    --tasks|--list|--help|-h|--plain|--yes|--dry-run) tui=false; args+=("$1") ;;
    *) args+=("$1") ;;
  esac
  shift
done

if [[ -z "$platform" ]]; then
  case "$(uname -s)" in
    Darwin) platform=mac ;;
    Linux)
      if command -v pacman >/dev/null; then platform=arch
      elif command -v apt-get >/dev/null; then platform=debian
      else fail 'Unsupported Linux: needs pacman or apt-get. Preview another platform with --platform.'; fi ;;
    *) fail "Unsupported system: $(uname -s). Preview a platform with --platform mac|arch|debian." ;;
  esac
fi

engine() { exec /bin/bash "$script_dir/setup.sh" "$platform" "$@"; }
plain() { info "$1 Using the plain menu."; engine --plain "${args[@]}"; }

$tui && [[ -t 0 && -t 1 && "${TERM:-dumb}" != dumb ]] || engine "${args[@]}"

export PATH="$HOME/.bun/bin:$PATH"
if ! command -v bun >/dev/null; then
  info 'The setup screen needs Bun; installing it to ~/.bun.'
  installer=$(mktemp)
  curl -fsSL https://bun.sh/install -o "$installer" && /bin/bash "$installer" >/dev/null || true
  rm -f "$installer"
  command -v bun >/dev/null || plain 'Bun could not be installed.'
fi
(cd "$script_dir/tui" && bun install --frozen-lockfile --silent) || plain 'The setup screen dependencies could not be installed.'
exec bun "$script_dir/tui/index.ts" "$script_dir/setup.sh" "$platform" "${args[@]}"
