function fish_user_key_bindings
    fish_vi_key_bindings
    fzf_bindings
    atuin_bindings
    custom_bindings
end

function fzf_bindings
    fzf_configure_bindings --directory=\cf --git_log=\cg --process=\cp --variables=\cv --git_status=\cs
end

function custom_bindings
    # the greeting comes back after nvim quits, not before it: its player stops when nvim takes the terminal
    bind --mode insert \cn 'command clear; nvim; clear; commandline -f repaint'

    # C-e to edit the current command line in nvim
    bind --mode insert \ce edit_command_buffer

    bind --mode insert \cy yazi

    # C-l clears the screen AND re-renders the LOUIS start page
    bind \cl 'clear; commandline -f repaint'
    bind --mode insert \cl 'clear; commandline -f repaint'
end

function atuin_bindings
    bind \cr _atuin_search
    bind -M insert \cr _atuin_search
end
