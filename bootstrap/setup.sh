#! /bin/bash
set -Ee -o pipefail

repo_root=$(cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
platform=${1:-}
[[ $# -gt 0 ]] && shift
config_dir=${XDG_CONFIG_HOME:-"$HOME/.config"}
cache_dir=${XDG_CACHE_HOME:-"$HOME/.cache"}/dotfiles-bootstrap
backup_dir=${XDG_STATE_HOME:-"$HOME/.local/state"}/dotfiles-bootstrap/backups/$(date +%Y%m%d-%H%M%S)-$$
dry_run=false
yes=false
backup=false
links_only=false
requested=
list=false
current_task=preflight
conflicts=0
manager_ready=false
tasks=()
labels=()
selected=()
export PATH="$HOME/.local/bin:$HOME/.local/share/mise/shims:$PATH"
# Setup installs what is missing; upgrading an app that is already running is the user's call (brew upgrade).
export HOMEBREW_NO_INSTALL_UPGRADE=1

info() { printf '  [INFO] %s\n' "$*"; }
success() { printf '  [OK] %s\n' "$*"; }
fail() { printf '  [FAIL] %s\n' "$*" >&2; exit 1; }

on_error() {
  local status=$?
  printf '\n  [FAIL] %s failed (exit %s). Completed tasks remain applied.\n' "$current_task" "$status" >&2
  printf '  Fix the error above, then retry: bash %q --tasks %q' "$repo_root/bootstrap/bootstrap.sh" "$current_task" >&2
  $backup && printf ' --backup' >&2
  $links_only && printf ' --links-only' >&2
  printf '\n' >&2
  exit "$status"
}
trap on_error ERR
trap 'printf "\n  [CANCELLED] Setup stopped; completed tasks remain applied.\n" >&2; exit 130' INT TERM

usage() {
  cat <<EOF
Usage: bash bootstrap/bootstrap.sh [options]

Choose tasks, review the plan, then apply it. With no options, a terminal
opens the setup screen; --tasks, --list, --dry-run, --yes, and --plain skip it.

  --tasks ID,ID   Select tasks without the menu (see --list)
  --list         Show tasks available for this platform
  --dry-run      Print commands and conflicts; change nothing
  --links-only   Link selected configs without installing packages/plugins
  --backup       Preserve conflicting configs in a dated backup, then link
  --yes          Apply the reviewed plan without a confirmation prompt
  --plain        Use numbered prompts instead of the setup screen
  --platform ID  Preview mac, arch, or debian instead of the detected system
  --help         Show this help

Examples:
  bash bootstrap/bootstrap.sh
  bash bootstrap/bootstrap.sh --tasks core,git,fish,nvim,tmux --dry-run
  bash bootstrap/bootstrap.sh --tasks git,ai --links-only --backup
EOF
}

case "$platform" in mac|arch|debian) ;; *) fail 'Run bootstrap/bootstrap.sh; it passes mac, arch, or debian.' ;; esac
while [[ $# -gt 0 ]]; do
  case "$1" in
    --tasks)
      [[ $# -ge 2 && -n "$2" && "$2" != --* ]] || fail '--tasks needs comma-separated task IDs.'
      [[ -z "$requested" ]] || fail 'Pass --tasks only once.'
      requested=$2; shift ;;
    --dry-run) dry_run=true ;;
    --links-only) links_only=true ;;
    --backup) backup=true ;;
    --yes) yes=true ;;
    --plain) ;;  # bootstrap.sh reads it: skip the setup screen
    --help|-h) usage; exit 0 ;;
    --list) list=true ;;
    *) fail "Unknown option: $1 (see --help)." ;;
  esac
  shift
done

add_task() { tasks+=("$1"); labels+=("$1 | $2"); }
add_task core 'Essential CLI / Git + search + previews + navigation'
add_task git 'Git config + GitHub CLI + delta + gh-dash'
add_task fish 'Fish + Starship + Fisher plugins (Atuin on macOS/Arch)'
add_task nvim 'Neovim (config requires 0.12+) + build tools'
add_task tmux 'Tmux + TPM + session config'
add_task emacs 'Emacs + Doom config (Doom install is manual)'
add_task runtimes 'mise version manager + global tool versions + irb config'
add_task ai 'Claude Code + Codex + OpenCode + rtk, with OMP/Pi config and skills links'
if [[ "$platform" != debian ]]; then
  add_task cli 'Extra CLI tools + Gum + Television + lint/format tools'
  add_task ghostty 'Ghostty terminal + config'
  add_task alacritty 'Alacritty terminal + config'
  add_task nushell 'Nushell + Carapace + config'
  add_task fonts 'JetBrains Mono + JetBrains Mono Nerd Font'
  add_task yazi 'Yazi file manager + previews + config'
  add_task devops 'Docker (OrbStack on macOS) + Kubernetes + Terraform + Azure CLI'
  add_task zsh 'Alternative Zsh config + shell tools'
  add_task editors 'Cursor + Zed + config + VSCodeVim'
fi
if [[ "$platform" == mac ]]; then
  add_task agent_hub 'Agent Hub web dashboard + background login service (requires Node 24, Go and Portless)'
  add_task desktop 'Spaceman + SketchyBar + Raycast config + bar font'
  add_task karabiner 'Karabiner Elements + config'
  add_task extras 'GoTiengViet + Superfile + configs'
  add_task apps 'Daily apps / browser + launcher helpers + password manager + work chat (opt-in)'
  add_task security 'Nmap + VPN tools (opt-in; ZAP install is manual)'
  add_task macos 'Preferences / keyboard + trackpad + Finder + screenshots'
fi

if $list; then printf '%s\n' "${labels[@]}"; exit 0; fi
for directory in "$HOME" "$config_dir" "$cache_dir" "$backup_dir"; do
  [[ "$directory" == /* ]] || fail "Home and XDG directories must be absolute: $directory"
done

heading() { printf '\n  %s\n\n' "$1"; }
confirm() {
  local answer
  read -r -p "  $1 [y/N] " answer || return 1
  [[ "$answer" == y || "$answer" == Y || "$answer" == yes ]]
}
select_tasks() {
  local choice i number
  [[ -t 0 && -t 1 ]] || fail 'No terminal: pass --tasks ID,ID and --dry-run or --yes.'
  heading "DOTFILES / $platform"
  info '1. Select  /  2. Review  /  3. Apply'
  for ((i=0; i<${#tasks[@]}; i++)); do printf '  %2d. %s\n' "$((i+1))" "${labels[i]}"; done
  printf '\n  Enter numbers separated by spaces (recommended: 1 2 3 4 5).\n'
  read -r -p '  Selection (empty cancels): ' choice || exit 130
  [[ -n "$choice" ]] || exit 0
  for number in $choice; do
    [[ "$number" =~ ^[1-9][0-9]?$ ]] || fail "Invalid selection: $number"
    ((number <= ${#tasks[@]})) || fail "Invalid selection: $number"
    selected+=("${tasks[number-1]}")
  done
}

if [[ -n "$requested" ]]; then
  task_pattern='^[a-z][a-z0-9_]*(,[a-z][a-z0-9_]*)*$'
  [[ "$requested" =~ $task_pattern ]] || fail '--tasks needs comma-separated task IDs without whitespace or empty IDs.'
  IFS=, read -r -a selected <<< "$requested"
else
  $yes && fail '--yes requires explicit --tasks.'
  select_tasks
fi
for choice in "${selected[@]}"; do
  found=false
  for task in "${tasks[@]}"; do [[ "$task" != "$choice" ]] || found=true; done
  $found || fail "Unknown or unsupported $platform task: $choice (see --list)."
done
# Run once in dependency order, regardless of selection order or duplicate IDs.
ordered=()
for task in "${tasks[@]}"; do
  for choice in "${selected[@]}"; do
    if [[ "$task" == "$choice" ]]; then ordered+=("$task"); break; fi
  done
done
selected=("${ordered[@]}")

run() {
  printf '    $'; printf ' %q' "$@"; printf '\n'
  $dry_run || "$@"
}
ensure_manager() {
  $manager_ready && return 0
  manager_ready=true
  if [[ "$platform" == mac ]]; then
    if ! command -v brew >/dev/null; then
      if [[ -x /opt/homebrew/bin/brew ]]; then export PATH="/opt/homebrew/bin:/opt/homebrew/sbin:$PATH"
      elif [[ -x /usr/local/bin/brew ]]; then export PATH="/usr/local/bin:/usr/local/sbin:$PATH"
      else
        run /bin/bash -c 'installer=$(mktemp); trap '\''rm -f "$installer"'\'' EXIT; curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh -o "$installer" && /bin/bash "$installer"'
        if ! $dry_run; then
          if [[ -x /opt/homebrew/bin/brew ]]; then export PATH="/opt/homebrew/bin:/opt/homebrew/sbin:$PATH"
          else export PATH="/usr/local/bin:/usr/local/sbin:$PATH"; fi
        fi
      fi
    fi
  elif [[ "$platform" == debian ]]; then run sudo apt-get update
  fi
}
packages() {
  $links_only && return 0
  ensure_manager
  case "$platform" in
    mac) run brew install "$@" ;;
    arch)
      local name names=()
      for name in "$@"; do
        case "$name" in gh) name=github-cli ;; watch) name=procps-ng ;; esac
        names+=("$name")
      done
      run sudo pacman -S --needed "${names[@]}" ;;
    debian) run sudo apt-get install "$@" ;;
  esac
}
# Arch only: packages that exist in the AUR but not in the official repositories.
aur() {
  $links_only && return 0
  if ! command -v yay >/dev/null; then
    run sudo pacman -S --needed base-devel git
    clone_repo https://aur.archlinux.org/yay-bin.git "$cache_dir/yay-bin"
    run /bin/bash -c 'cd "$1" && makepkg -si --noconfirm' _ "$cache_dir/yay-bin"
  fi
  # Build with system toolchains: mise shims refuse the untrusted mise.toml inside AUR sources.
  run env PATH="${PATH//"$HOME/.local/share/mise/shims:"/}" yay -S --needed --answerdiff None --answerclean None "$@"
}
casks() { $links_only || { ensure_manager; run brew install --cask "$@"; }; }
# Homebrew refuses a cask whose app was installed by hand, so skip it when the app is there.
app_cask() { [[ -d "/Applications/$1.app" ]] || casks "$2"; }
# Blood status-bar helpers (tmux, sketchybar) → ~/.local/bin/dotbin
install_dotbin() {
  $links_only && return 0
  local package="$repo_root/blood/dotbin" version
  version=$(sed -n 's/^ *toolchain: "\(.*\)"$/\1/p' "$package/package.blood")
  # Blood links with Clang 16+. macOS gets it from the Xcode Command Line Tools.
  [[ "$platform" == mac ]] || packages clang
  # The upstream installer verifies the archive's SHA-256. Homebrew and the AUR lag behind the pin.
  if [[ ! -x "$HOME/.blood/toolchains/v$version/blood" ]]; then
    run /bin/bash -c 'installer=$(mktemp); trap '\''rm -f "$installer"'\'' EXIT; curl -fsSL "https://raw.githubusercontent.com/anomalyco/blood/v$1/tools/install/install.sh" -o "$installer" && sh "$installer" --version "$1"' _ "$version"
  fi
  # Rename into place: macOS kills a running binary whose file is rewritten.
  run /bin/bash -c 'mkdir -p "$3" && cd "$1" && "$2" build dotbin.main -o "$3/dotbin.new" && mv -f "$3/dotbin.new" "$3/dotbin"' _ "$package" "$HOME/.blood/toolchains/v$version/blood" "$HOME/.local/bin"
}
# The Blood ports of ripgrep, fd, jq and du that the configs call.
install_blood_tools() {
  $links_only && return 0
  case "$platform" in
    mac) packages anomalyco/tap/bgrep anomalyco/tap/bfd anomalyco/tap/bjq anomalyco/tap/bdu ;;
    arch) aur bgrep-bin bfd-bin bjq-bin bdu-bin ;;
    debian)   # No package there, so the originals answer to the names; the flags match.
      packages ripgrep fd-find jq
      link_file /usr/bin/rg "$HOME/.local/bin/bgrep"
      link_file /usr/bin/fdfind "$HOME/.local/bin/bfd"
      link_file /usr/bin/jq "$HOME/.local/bin/bjq"
      link_file /usr/bin/du "$HOME/.local/bin/bdu" ;;
  esac
}
install_mise() {
  $links_only && return 0
  if [[ "$platform" == debian ]]; then
    if ! command -v mise >/dev/null; then
      run /bin/bash -c 'installer=$(mktemp); trap '\''rm -f "$installer"'\'' EXIT; curl -fsSL https://mise.run -o "$installer" && sh "$installer"'
    fi
  else packages mise; fi
}

link_file() {
  local source=$1 target=$2 saved=
  if [[ ! -e "$source" ]]; then
    if ! $dry_run || [[ "$source" == "$repo_root/"* || "$source" == "$repo_root" ]]; then fail "Missing config source: $source"; fi
  fi
  if [[ "$source" -ef "$target" ]]; then info "Already linked: $target"; return; fi
  [[ "$source" != "$target/"* ]] || fail "Refusing to replace a directory containing the source checkout: $target"
  if [[ -e "$target" || -L "$target" ]]; then
    conflicts=$((conflicts+1))
    saved="$backup_dir/${target#"$HOME"/}"
    if $dry_run; then
      info "Conflict: $target (requires --backup)"
      if $backup; then run mkdir -p "$(dirname "$saved")"; run mv "$target" "$saved"; fi
    else
      $backup || fail "Config exists: $target. Review with --dry-run; use --backup to preserve it."
      run mkdir -p "$(dirname "$saved")"
      run mv "$target" "$saved"
    fi
  fi
  run mkdir -p "$(dirname "$target")"
  if ! run ln -s "$source" "$target"; then
    [[ -z "$saved" ]] || mv "$saved" "$target"
    fail "Could not link $target; its previous config was restored."
  fi
}
copy_file() {
  local source=$1 target=$2 saved= temporary="$2.bootstrap-$$"
  [[ -f "$source" ]] || fail "Missing config source: $source"
  if [[ ! -L "$target" ]] && cmp -s "$source" "$target"; then
    info "Already copied: $target"
    return
  fi
  if [[ -e "$target" || -L "$target" ]]; then
    conflicts=$((conflicts+1))
    saved="$backup_dir/${target#"$HOME"/}"
    if $dry_run; then
      info "Conflict: $target (requires --backup)"
      if $backup; then run mkdir -p "$(dirname "$saved")"; run mv "$target" "$saved"; fi
    else
      $backup || fail "Config exists: $target. Review with --dry-run; use --backup to preserve it."
      run mkdir -p "$(dirname "$saved")"
      run mv "$target" "$saved"
    fi
  fi
  run mkdir -p "$(dirname "$target")"
  if ! run cp "$source" "$temporary" || ! run mv "$temporary" "$target"; then
    rm -f -- "$temporary"
    [[ -z "$saved" ]] || mv "$saved" "$target"
    fail "Could not copy $target; its previous config was restored."
  fi
}
config() { link_file "$repo_root/$1" "$config_dir/$2"; }
clone_repo() {
  local url=$1 target=$2
  if [[ -d "$target/.git" ]]; then info "Checkout exists: $target"; return; fi
  [[ ! -e "$target" && ! -L "$target" ]] || fail "Checkout path exists but is not a Git repo: $target"
  run mkdir -p "$(dirname "$target")"
  run git clone --depth=1 "$url" "$target"
}
generate_init() {
  local file=$1
  shift
  run mkdir -p "$cache_dir"
  run /bin/bash -c 'file=$1; shift; "$@" > "$file.tmp" && mv "$file.tmp" "$file"' _ "$file" "$@"
}

apply_task() {
  case "$1" in
    core)
      case "$platform" in
        mac|arch) packages git curl ripgrep fd bat fzf jq zoxide unzip ;;
        debian) packages git curl ripgrep fd-find bat fzf jq zoxide unzip
          if ! $links_only; then
            link_file /usr/bin/fdfind "$HOME/.local/bin/fd"
            link_file /usr/bin/batcat "$HOME/.local/bin/bat"
          fi ;;
      esac
      install_blood_tools
      config scripts scripts ;;
    git)
      packages git gh git-delta
      config tools/gh-dash gh-dash
      link_file "$repo_root/tools/git/.gitconfig" "$HOME/.gitconfig"
      link_file "$repo_root/tools/git/.gitignore_global" "$HOME/.gitignore_global"
      if ! $links_only; then
        if $dry_run; then
          info 'gh-dash is installed only when GitHub CLI is already authenticated.'
          run gh extension install dlvhdr/gh-dash
        elif gh auth status >/dev/null 2>&1; then
          local extensions
          extensions=$(gh extension list)
          [[ "$extensions" == *dlvhdr/gh-dash* ]] || run gh extension install dlvhdr/gh-dash
        else info 'Run gh auth login, then gh extension install dlvhdr/gh-dash.'; fi
      fi ;;
    fish)
      if [[ "$platform" == debian ]]; then packages fish starship curl; else packages fish starship atuin curl eza; fi
      config shell/fish fish
      config shell/atuin atuin
      config shell/starship/config.toml starship.toml
      # Fisher refuses to install over plugin files it has no record of, so install only once.
      if ! $links_only && [[ ! -d "$repo_root/shell/fish/fisherman/functions" ]]; then
        run fish --no-config -c 'set -g fisher_path $argv[1]/fisherman; source $argv[1]/functions/fisher.fish; fisher update' "$repo_root/shell/fish"
      fi ;;
    nvim)
      if [[ "$platform" == debian ]]; then
        packages curl build-essential cmake ninja-build unzip
        install_mise
        if ! $links_only; then run mise use --global neovim@latest; fi
      else packages neovim cmake ninja; fi
      if $dry_run; then info 'Requires nvim >= 0.12 before linking (no plugins are downloaded here).'
      else
        local nvim_command=(nvim)
        if [[ "$platform" == debian ]] && ! $links_only; then nvim_command=(mise exec neovim -- nvim)
        else command -v nvim >/dev/null || fail 'Install Neovim >= 0.12 before linking its config.'; fi
        run "${nvim_command[@]}" --headless -u NONE -i NONE --noplugin -c 'lua if vim.fn.has("nvim-0.12") == 0 then print("Config requires Neovim >= 0.12; install a current upstream release."); vim.cmd("cquit") end' -c qa
      fi
      config nvim nvim ;;
    tmux)
      packages tmux git
      if [[ "$platform" == mac ]]; then
        packages joshmedeski/sesh/sesh nklmilojevic/sofka/sofka urlview
        # Herdr ships its own installer too; keep whichever copy is already on PATH.
        command -v herdr >/dev/null || packages herdr
        app_cask Herdr herdr-app
        app_cask Rex rex-app
      elif [[ "$platform" == arch ]]; then aur sesh-bin sofka urlview herdr-bin
      fi
      link_file "$repo_root/terminals/tmux/.tmux.conf" "$HOME/.tmux.conf"
      install_dotbin
      install_blood_tools   # the pickers parse JSON with bjq
      config terminals/sesh sesh
      config terminals/herdr/config.toml herdr/config.toml
      config terminals/sofka/config.toml sofka/config.toml
      link_file "$repo_root/terminals/herdr-projects" "$HOME/.herdr-projects/settings"
      link_file "$repo_root/terminals/herdr-app/keys.json" "$HOME/.config/herdr-app/keys.json"
      config terminals/rex rex
      for mod in prefix sessions issues retro-spaces retro-agents retro-menu retro-new-menu pixel-spaces pixel-picker pixel-chrome lx-agents lx-chrome tmux-tabs; do
        link_file "$repo_root/terminals/herdr-app/mods/$mod" "$HOME/.config/herdr-app/mods/$mod"
      done
      for theme in phosphor arcade arcade-day; do
        link_file "$repo_root/terminals/herdr-app/themes/$theme.json" "$HOME/.config/herdr-app/themes/$theme.json"
      done
      link_file "$repo_root/terminals/herdr-app/layouts/retro.json" "$HOME/.config/herdr-app/layouts/retro.json"
      link_file "$repo_root/terminals/herdr-app/layouts/main-pixel.json" "$HOME/.config/herdr-app/layouts/main-pixel.json"
      if ! $links_only; then clone_repo https://github.com/tmux-plugins/tpm "$HOME/.tmux/plugins/tpm"; fi ;;
    emacs)
      packages emacs
      link_file "$repo_root/editors/doom" "$HOME/.doom.d"
      link_file "$repo_root/editors/ideavim/.ideavimrc" "$HOME/.ideavimrc" ;;
    runtimes)
      install_mise
      config shell/mise/config.toml mise/config.toml
      # mise installs this list of global npm tools with every Node version.
      link_file "$repo_root/shell/mise/default-npm-packages" "$HOME/.default-npm-packages"
      if ! $links_only; then run mise install; fi
      link_file "$repo_root/tools/irb/.irbrc" "$HOME/.irbrc" ;;
    ai)
      link_file "$repo_root/ai/config/native-omp.yml" "$HOME/.omp/agent/config.yml"
      link_file "$repo_root/ai/config/native-omp-keybindings.yml" "$HOME/.omp/agent/keybindings.yml"
      link_file "$repo_root/ai/config/native-omp-mcp.json" "$HOME/.omp/agent/mcp.json"
      link_file "$repo_root/ai/AGENTS.md" "$HOME/.omp/agent/AGENTS.md"
      if [[ ! -L "$HOME/.omp/agent/skills" || "$(readlink "$HOME/.omp/agent/skills")" != "$HOME/.local/share/agent-hub/skills/omp" ]]; then
        link_file "$repo_root/ai/skills" "$HOME/.omp/agent/skills"
      fi
      config ai/opencode/opencode.jsonc opencode/opencode.jsonc
      config ai/opencode/agents opencode/agents
      if [[ ! -L "$config_dir/opencode/skills" || "$(readlink "$config_dir/opencode/skills")" != "$HOME/.local/share/agent-hub/skills/opencode" ]]; then
        config ai/skills opencode/skills
      fi
      config ai/opencode/AGENTS.md opencode/AGENTS.md
      config ai/opencode/.i-have-adhd-always opencode/.i-have-adhd-always
      if [[ ! -L "$HOME/.claude/skills" || "$(readlink "$HOME/.claude/skills")" != "$HOME/.local/share/agent-hub/skills/claude" ]]; then
        link_file "$repo_root/ai/skills" "$HOME/.claude/skills"
      fi
      link_file "$repo_root/ai/AGENTS.md" "$HOME/.claude/CLAUDE.md"
      link_file "$repo_root/ai/RTK.md" "$HOME/.codex/RTK.md"   # ai/AGENTS.md imports it
      if [[ "$platform" == mac ]]; then
        casks claude-code@latest
        packages opencode rtk-ai/tap/rtk
        command -v codex >/dev/null || casks codex
      elif [[ "$platform" == arch ]]; then
        packages opencode
        aur claude-code openai-codex-bin rtk-bin
      fi
      config ai/config/ccstatusline.json ccstatusline/settings.json
      link_file "$repo_root/ai/pi" "$HOME/.pi" ;;
    agent_hub)
      if ! $dry_run; then
        command -v node >/dev/null || fail 'Install Node 24+ before setting up Agent Hub.'
        command -v go >/dev/null || fail 'Install Go before setting up Agent Hub.'
        command -v portless >/dev/null || fail 'Install Portless before setting up Agent Hub.'
        node -e 'if (Number(process.versions.node.split(".")[0]) < 24) process.exit(1)' || fail 'Agent Hub requires Node 24+.'
      fi
      if ! $links_only; then
        run npm --prefix "$repo_root/ai/agent-hub" ci --no-audit --no-fund
        run npm --prefix "$repo_root/ai/agent-hub" run build
        run go -C "$repo_root/ai/agent-hub" build -trimpath -ldflags '-s -w' -o "$HOME/.local/bin/agent-hub" .
        run "$HOME/.local/bin/agent-hub" -root "$repo_root" setup
        run "$HOME/.local/bin/agent-hub" -root "$repo_root" service install
        # Agent Hub owns the MCP entries (ai/config/shared-setup.json), so skip the installer's own agent wiring.
        if [[ "$platform" == mac && ! -x /Applications/CuaDriver.app/Contents/MacOS/cua-driver ]]; then
          run /bin/bash -c 'installer=$(mktemp); trap '\''rm -f "$installer"'\'' EXIT; curl -fsSL https://cua.ai/driver/install.sh -o "$installer" && CUA_TELEMETRY_ENABLED=0 /bin/bash "$installer" --no-connect --no-modify-path --no-test'
          info 'Grant Cua Driver access: cua-driver permissions grant'
        fi
      fi ;;
    cli)
      packages gum television starship atuin eza bottom procs dust sd xh chafa tokei \
        shellcheck shfmt stylua watch hurl lazygit lazydocker
      config terminals/neofetch neofetch
      config terminals/tuicr tuicr
      if [[ "$platform" == mac ]]; then packages joshmedeski/sesh/sesh serpl crit mole tuxedo uv imagemagick agavra/tap/tuicr atlassian/acli/acli
      else
        packages serpl tuicr uv imagemagick
        aur sesh-bin crit tuxedo-bin acli-bin
      fi ;;
    ghostty|alacritty)
      if [[ "$platform" == mac ]]; then casks "$1"; else packages "$1"; fi
      config "terminals/$1" "$1" ;;
    nushell)
      packages nushell starship atuin zoxide
      if [[ "$platform" == mac ]]; then packages carapace; else aur carapace-bin; fi
      generate_init "$cache_dir/atuin.nu" atuin init nu
      generate_init "$cache_dir/zoxide.nu" zoxide init nushell
      link_file "$cache_dir/atuin.nu" "$HOME/.local/share/atuin/init.nu"
      link_file "$cache_dir/zoxide.nu" "$HOME/.zoxide.nu"
      # macOS keeps history and vendor files beside the config, so link the two files only.
      if [[ "$platform" == mac ]]; then
        link_file "$repo_root/shell/nushell/config.nu" "$HOME/Library/Application Support/nushell/config.nu"
        link_file "$repo_root/shell/nushell/env.nu" "$HOME/Library/Application Support/nushell/env.nu"
      else config shell/nushell nushell; fi ;;
    fonts)
      if [[ "$platform" == mac ]]; then casks font-jetbrains-mono-nerd-font font-jetbrains-mono
      else packages ttf-jetbrains-mono-nerd ttf-jetbrains-mono; fi ;;
    yazi)
      packages yazi ffmpeg poppler jq fd ripgrep fzf zoxide
      config tools/yazi yazi ;;
    devops)
      if [[ "$platform" == mac ]]; then
        app_cask OrbStack orbstack
        packages lazydocker helm kubectx k9s kubernetes-cli azure-cli azure/kubelogin/kubelogin danielfoehrkn/switch/switcher tfenv hashicorp/tap/terraform-ls hashicorp/tap/vault
        link_file "$repo_root/tools/k9s" "$HOME/Library/Application Support/k9s"
      else
        packages docker docker-compose lazydocker helm kubectx k9s kubectl azure-cli vault
        aur tfenv terraform-ls kubeswitch
        config tools/k9s k9s
      fi ;;
    zsh)
      packages mise television starship atuin zoxide pyenv
      [[ "$platform" == mac ]] || packages zsh
      link_file "$repo_root/shell/zsh/.zshrc" "$HOME/.zshrc" ;;
    desktop)
      casks anomalyco/tap/spaceman sf-symbols font-jetbrains-mono font-jetbrains-mono-nerd-font
      app_cask Raycast raycast
      app_cask Tailscale tailscale-app   # the bar's network popup reads it
      # scripts/update_sketchybar_icon.sh builds a newer font into the same path.
      [[ -e "$HOME/Library/Fonts/sketchybar-app-font.ttf" ]] || casks font-sketchybar-app-font
      packages felixkratz/formulae/sketchybar media-control coreutils
      if ! $links_only; then
        run "$repo_root/desktop/sketchybar/helper/build.sh"   # Swift helpers; needs Xcode Command Line Tools
        install_dotbin   # sketchybar plugins need it for text widths and popup queries
        install_blood_tools
      fi
      link_file "$repo_root/desktop/spaceman/config.toml" "$HOME/Library/Application Support/Spaceman/config.toml"
      config desktop/sketchybar sketchybar
      config raycast raycast ;;
    karabiner) casks karabiner-elements; config desktop/karabiner karabiner ;;
    editors)
      local cursor_user="$HOME/Library/Application Support/Cursor/User" cursor_bin=/Applications/Cursor.app/Contents/Resources/app/bin/cursor file
      if [[ "$platform" == mac ]]; then
        app_cask Cursor cursor
        app_cask Zed zed
      else
        packages zed
        aur cursor-bin
        cursor_user="$config_dir/Cursor/User" cursor_bin=cursor
      fi
      for file in settings.json keybindings.json tasks.json; do
        link_file "$repo_root/editors/cursor/$file" "$cursor_user/$file"
      done
      config editors/zed/mappings.json zed/keymap.json
      config editors/zed/settings.json zed/settings.json
      if ! $links_only; then run "$cursor_bin" --install-extension vscodevim.vim; fi ;;
    apps)
      app_cask Aside aside
      app_cask Homerow homerow
      app_cask "CleanShot X" cleanshot
      app_cask "Scroll Reverser" scroll-reverser
      app_cask "One Switch" one-switch
      app_cask 1Password 1password
      casks 1password-cli
      app_cask Claude claude
      app_cask Slack slack
      app_cask Linear linear-linear
      app_cask Notion notion
      app_cask Inkdrop inkdrop
      app_cask Figma figma ;;
    extras)
      app_cask GoTiengViet gotiengviet
      packages superfile
      link_file "$repo_root/tools/superfile/config.toml" "$HOME/Library/Application Support/superfile/config.toml" ;;
    security) packages nmap openconnect openvpn; info 'Install ZAP manually: https://www.zaproxy.org/download/ (Homebrew cask is disabled).' ;;
    macos)
      $links_only && return 0
      run defaults write -g InitialKeyRepeat -int 10
      run defaults write -g KeyRepeat -int 1
      run defaults write -g NSAutomaticSpellingCorrectionEnabled -bool false
      run defaults write com.apple.AppleMultitouchTrackpad Clicking -bool true
      run defaults write com.apple.finder DisableAllAnimations -bool true
      run defaults write com.apple.dock mru-spaces -bool false
      run mkdir -p "$HOME/Screen Shots"
      run defaults write com.apple.screencapture location -string "$HOME/Screen Shots" ;;
  esac
}

check_platform() {
  case "$platform:$(uname -s)" in
    mac:Darwin) ;;
    arch:Linux) command -v pacman >/dev/null || fail 'Arch setup requires pacman.' ;;
    debian:Linux) command -v apt-get >/dev/null || fail 'Debian/Ubuntu setup requires apt-get.' ;;
    *) fail "Cannot apply $platform setup on $(uname -s). Use --dry-run to preview it." ;;
  esac
  [[ $EUID -ne 0 ]] || fail 'Run as your normal user; package tasks request sudo when needed.'
}

preview=$dry_run
dry_run=true
heading "REVIEW / $platform"
printf '  Repository: %s\n  Config: %s\n  Tasks: %s\n' "$repo_root" "$config_dir" "${selected[*]}"
info 'Existing configs are preserved. No login-shell, SSH-key, hostname, or Spotlight changes.'
info 'Package tasks may request administrator access; downloaded upstream installers/builds are shown below.'
link_file "$repo_root" "$HOME/.dotfiles"
for current_task in "${selected[@]}"; do
  printf '\n  + %s\n' "$current_task"
  apply_task "$current_task"
done
if $preview; then info "Preview complete. Conflicts: $conflicts. No changes made."; exit 0; fi
check_platform
if ((conflicts > 0)) && ! $backup; then
  [[ -t 0 && -t 1 ]] && ! $yes || fail 'Conflicting configs found. Review --dry-run, then pass --backup to preserve them.'
  confirm "Back up $conflicts conflicting configs before linking?" || { info 'Cancelled. No changes made.'; exit 0; }
  backup=true
fi
if ! $yes; then
  [[ -t 0 && -t 1 ]] || fail 'No terminal: use --yes after reviewing --dry-run.'
  confirm 'Apply the selected setup tasks?' || { info 'Cancelled. No changes made.'; exit 0; }
fi

dry_run=false
manager_ready=false
umask 077
heading 'APPLY'
current_task=preflight
link_file "$repo_root" "$HOME/.dotfiles"
step=0
for current_task in "${selected[@]}"; do
  step=$((step+1))
  printf '\n  [%d/%d] %s\n' "$step" "${#selected[@]}" "$current_task"
  apply_task "$current_task"
  success "$current_task complete"
done
success 'Setup complete. Open a new terminal to use the linked configs.'
[[ ! -d "$backup_dir" ]] || info "Backups: $backup_dir"
info 'Manual steps and platform limits: bootstrap/README.md'
