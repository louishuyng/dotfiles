function _louis_intro_stop --description 'Stop a running LOUIS intro player'
    set -q __louis_intro_pid; or return
    # the player exits between frames, so the terminal is never left mid-draw
    kill $__louis_intro_pid 2>/dev/null
    set -l tries 0
    while kill -0 $__louis_intro_pid 2>/dev/null
        # a player blocked on a frozen terminal (ctrl-s) must not hang the shell
        set tries (math $tries + 1)
        test $tries -gt 100; and kill -KILL $__louis_intro_pid 2>/dev/null
        sleep 0.01
    end
    set -e __louis_intro_pid
end
