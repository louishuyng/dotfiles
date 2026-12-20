function clear --description 'Clear the screen and re-render the LOUIS start page'
    # before clearing: a second player would draw over the first, and this one over the cleared screen
    _louis_intro_stop
    command clear $argv
    louis_greet
end
