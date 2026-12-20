# Aliases
source ~/.dotfiles/shell/nushell/aliases.nu

# Key Bindings
source ~/.dotfiles/shell/nushell/key-bindings.nu

# Completions
source ~/.dotfiles/shell/nushell/completer.nu

# Starship setup
$env.STARSHIP_SHELL = "nushell"

# the state of the prompt
$env.PROMPT_INDICATOR = ""
$env.PROMPT_INDICATOR_VI_INSERT = ""
$env.PROMPT_INDICATOR_VI_NORMAL = ""
$env.PROMPT_MULTILINE_INDICATOR = ""
$env.config.render_right_prompt_on_last_line = true

mkdir ($nu.data-dir | path join "vendor/autoload")
starship init nu | save -f ($nu.data-dir | path join "vendor/autoload/starship.nu")

# Atuin setup
source ~/.local/share/atuin/init.nu

# Zoxide setup
source ~/.zoxide.nu

# Functions
source ~/.dotfiles/shell/nushell/functions.nu
