#!/usr/bin/env bats
# The files in scripts/ and raycast/ are one #! line that starts dotbin. These tests run the real
# files, with a home that holds the build under test and stand-ins that log what they are asked.

setup() {
  local dotbin=${DOTBIN:-$HOME/.local/bin/dotbin}
  [[ -x $dotbin ]] || skip "no dotbin at $dotbin"
  REPO=$(cd "$BATS_TEST_DIRNAME/../.." && pwd)
  export HOME="$BATS_TEST_TMPDIR/home" LOG="$BATS_TEST_TMPDIR/log"
  mkdir -p "$HOME/.local/bin" "$BATS_TEST_TMPDIR/bin"
  ln -s "$dotbin" "$HOME/.local/bin/dotbin"
  touch "$LOG"
  PATH="$BATS_TEST_TMPDIR/bin:$PATH"
}

# fake <name> <body> — a stand-in command that logs its arguments, then runs body.
fake() {
  printf '#!/bin/bash\nprintf "%s %%s\\n" "$*" >> "$LOG"\n%s\n' "$1" "$2" > "$BATS_TEST_TMPDIR/bin/$1"
  chmod +x "$BATS_TEST_TMPDIR/bin/$1"
}

@test "app opens the picked app" {
  fake fzf 'cat > "$BATS_TEST_TMPDIR/rows"; echo "Google Chrome"'
  fake open ''
  run "$REPO/scripts/app"
  [ "$status" -eq 0 ]
  grep -qx 'open /Applications/Google Chrome.app' "$LOG"
  ! grep -q '\.app$' "$BATS_TEST_TMPDIR/rows"
}

@test "app opens nothing when the picker is cancelled" {
  fake fzf 'exit 130'
  fake open ''
  run "$REPO/scripts/app"
  [ "$status" -eq 130 ]
  ! grep -q '^open' "$LOG"
}

@test "better_branch counts commits against main" {
  cd "$BATS_TEST_TMPDIR"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=a GIT_AUTHOR_EMAIL=a@b GIT_COMMITTER_NAME=a GIT_COMMITTER_EMAIL=a@b
  git init -q -b main repo
  cd repo
  git commit -q --allow-empty -m one
  git switch -q -c fix/a
  git commit -q --allow-empty -m two
  git commit -q --allow-empty -m three
  git switch -q main
  git commit -q --allow-empty -m four
  git config branch.fix/a.description 'a note'
  run "$REPO/scripts/better_branch"
  [ "$status" -eq 0 ]
  [ "${#lines[@]}" -eq 3 ]
  [[ ${lines[2]} == *"2     "*"1      "*"fix/a        "*" ago"*"a note"* ]]
}

@test "better_branch fails outside a repository" {
  cd "$BATS_TEST_TMPDIR"
  run "$REPO/scripts/better_branch"
  [ "$status" -ne 0 ]
}

@test "toggle-dock hides a visible Dock and restores a hidden one" {
  fake killall ''
  fake defaults '[[ $1 == read ]] && echo 0; true'
  run "$REPO/scripts/toggle-dock"
  grep -qx 'defaults write com.apple.dock autohide -bool true' "$LOG"
  grep -qx 'defaults write com.apple.dock autohide-delay -float 1000' "$LOG"
  [ "$(tail -1 "$LOG")" = 'killall Dock' ]

  fake defaults '[[ $1 == read ]] && echo 1; true'
  run "$REPO/scripts/toggle-dock"
  grep -qx 'defaults write com.apple.dock autohide -bool false' "$LOG"
  grep -qx 'defaults delete com.apple.dock autohide-delay' "$LOG"
  [ "$(tail -1 "$LOG")" = 'killall Dock' ]
}

@test "approve-prs approves every link and reports the one that failed" {
  fake gh '[[ $* != *bad* ]]'
  run "$REPO/raycast/approve-prs.sh" $'https://x/1  https://x/bad\nhttps://x/3'
  [ "$status" -eq 1 ]
  [ "$(cat "$LOG")" = $'gh pr review --approve -- https://x/1\ngh pr review --approve -- https://x/bad\ngh pr review --approve -- https://x/3' ]
  [[ $output == *'✅ Approved: https://x/1'*'❌ Failed: https://x/bad'*'✅ Approved: https://x/3'* ]]
}

@test "approve-backstage needs at least one ID" {
  fake backstage-regask ''
  run "$REPO/raycast/approve-backstage.sh" ' '
  [ "$status" -ne 0 ]
  [ ! -s "$LOG" ]
  run "$REPO/raycast/approve-backstage.sh" 'one two'
  [ "$status" -eq 0 ]
  [ "$(cat "$LOG")" = $'backstage-regask approve one\nbackstage-regask approve two' ]
}
