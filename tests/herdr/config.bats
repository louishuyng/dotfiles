#!/usr/bin/env bats
# herdr disables invalid keybindings with only a warning, so "no warnings" is
# the real gate — `config: ok` alone would pass with every binding dead.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/../.." && pwd)"
  XDG="$BATS_TEST_TMPDIR/xdg"
  mkdir -p "$XDG/herdr"
  cp "$REPO/terminals/herdr/config.toml" "$XDG/herdr/config.toml"
}

@test "config validates with no disabled bindings" {
  run env XDG_CONFIG_HOME="$XDG" herdr config check
  [ "$status" -eq 0 ]
  [[ "$output" == *"config: ok"* ]]
  [[ "$output" != *"invalid keybinding"* ]]
}

@test "prefix is ctrl+a" {
  grep -q '^prefix = "ctrl+a"$' "$XDG/herdr/config.toml"
}

@test "cycle_pane_next is cleared so last_pane can own prefix+tab" {
  grep -q '^cycle_pane_next = ""$' "$XDG/herdr/config.toml"
  grep -q '^last_pane = "prefix+tab"$' "$XDG/herdr/config.toml"
}

@test "keys scalars that the command-records test cannot see are pinned" {
  # The table-driven test below only parses [[keys.command]] blocks, so plain
  # [keys] scalars need their own assertions or they can vanish silently.
  grep -q '^previous_workspace = "prefix+ctrl+k"$' "$XDG/herdr/config.toml"
  grep -q '^next_workspace = "prefix+ctrl+j"$' "$XDG/herdr/config.toml"
  grep -q '^split_horizontal = ""$' "$XDG/herdr/config.toml"
  grep -q '^split_vertical = ""$' "$XDG/herdr/config.toml"
}

# One "key|type|command|width|height" record per [[keys.command]] block, so a
# wrong size, command or type fails instead of slipping past a key-only grep.
cmd_records() {
  awk '
    function val(s) { sub(/^[^=]*= *"/, "", s); sub(/" *$/, "", s); gsub(/\\"/, sprintf("%c", 34), s); return s }
    /^\[\[keys\.command\]\]/ { if (k != "") print k "|" t "|" c "|" w "|" h; k=t=c=w=h=""; next }
    /^key *=/     { k = val($0); next }
    /^type *=/    { t = val($0); next }
    /^command *=/ { c = val($0); next }
    /^width *=/   { w = val($0); next }
    /^height *=/  { h = val($0); next }
    END { if (k != "") print k "|" t "|" c "|" w "|" h }
  ' "$1"
}

@test "every command binding has the exact key, type, command and size" {
  cmd_records "$XDG/herdr/config.toml" > "$BATS_TEST_TMPDIR/cmds"

  while IFS= read -r want; do
    [ -z "$want" ] && continue
    grep -qxF "$want" "$BATS_TEST_TMPDIR/cmds" || {
      echo "missing or wrong: $want"
      echo "--- actual records ---"
      cat "$BATS_TEST_TMPDIR/cmds"
      return 1
    }
  done <<'WANT'
prefix+/|popup|yazi|80%|80%
prefix+i|popup|lazydocker|80%|80%
prefix+t|popup|tuxedo|80%|80%
prefix+shift+r|popup|serpl|80%|80%
prefix+a|shell|~/.local/bin/dotbin herdr board||
prefix+ctrl+r|popup|tuicr|90%|90%
prefix+g|popup|gh dash|90%|90%
prefix+n|popup|~/.local/bin/dotbin note|90%|90%
prefix+p|popup|~/.local/bin/dotbin playzone|80%|80%
prefix+s|popup|~/.local/bin/dotbin projects|80%|80%
prefix+<|shell|~/.local/bin/dotbin herdr tab-move left||
prefix+>|shell|~/.local/bin/dotbin herdr tab-move right||
prefix+left|shell|herdr pane swap --current --direction left||
prefix+down|shell|herdr pane swap --current --direction down||
prefix+up|shell|herdr pane swap --current --direction up||
prefix+right|shell|herdr pane swap --current --direction right||
prefix+shift+t|shell|~/.local/bin/dotbin appearance||
prefix+minus|shell|herdr pane split "$HERDR_ACTIVE_PANE_ID" --direction down --ratio 0.70 --focus||
prefix+||shell|herdr pane split "$HERDR_ACTIVE_PANE_ID" --direction right --ratio 0.50 --focus||
prefix+H|shell|herdr pane resize --current --direction left --amount 0.05||
prefix+J|shell|herdr pane resize --current --direction down --amount 0.05||
prefix+K|shell|herdr pane resize --current --direction up --amount 0.05||
prefix+L|shell|herdr pane resize --current --direction right --amount 0.05||
prefix+{|shell|~/.local/bin/dotbin herdr pane-swap prev||
prefix+}|shell|~/.local/bin/dotbin herdr pane-swap next||
WANT

  # Exact count: catches a stray or duplicated block the table alone would miss.
  [ "$(wc -l < "$BATS_TEST_TMPDIR/cmds")" -eq 25 ]
}

@test "the appearance toggle flips macOS appearance without writing config" {
  grep -qF 'dotbin appearance' "$XDG/herdr/config.toml"

  export CALLS="$BATS_TEST_TMPDIR/calls"
  printf '#!/bin/bash\necho "$*" >> "$CALLS"\n' > "$BATS_TEST_TMPDIR/osascript"
  chmod +x "$BATS_TEST_TMPDIR/osascript"
  run env PATH="$BATS_TEST_TMPDIR:$PATH" XDG_CONFIG_HOME="$XDG" "${DOTBIN:-$HOME/.local/bin/dotbin}" appearance
  [ "$status" -eq 0 ]
  grep -q 'set dark mode to not dark mode' "$CALLS"

  # Writing config.toml here would dirty the git-tracked symlink target on
  # every single toggle — that is why the toggle flips host appearance instead.
  cmp "$REPO/terminals/herdr/config.toml" "$XDG/herdr/config.toml"
}

@test "custom shortcuts have useful descriptions" {
  [ "$(grep -c '^description = ".\+"$' "$XDG/herdr/config.toml")" -eq 25 ]
}

@test "appearance follows system and sidebar preserves presentation" {
  grep -q '^auto_switch = true$' "$XDG/herdr/config.toml"
  grep -q '^dark_name = "gruvbox"$' "$XDG/herdr/config.toml"
  grep -q '^light_name = "gruvbox-light"$' "$XDG/herdr/config.toml"
  ! grep -q '^panel_bg' "$XDG/herdr/config.toml"
  grep -q '^agent_panel_sort = "spaces"$' "$XDG/herdr/config.toml"
  grep -q '^sidebar_width = 32$' "$XDG/herdr/config.toml"
  grep -q '^status_indicators = "symbols"$' "$XDG/herdr/config.toml"
  grep -q '"machine"' "$XDG/herdr/config.toml"
  [ "$(grep -c '\$summary.*\$progress' "$XDG/herdr/config.toml")" -eq 2 ]
}
