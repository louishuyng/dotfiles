# Plays the LOUIS intro behind a live prompt.
# args: frames file, screen row of the field's first line, skip-flag file, pid of the shell
set -l frames (string split \f -- (tail -n +2 $argv[1] | string collect))

# set by SIGTERM when a new intro starts; checked between frames so a frame is never left half drawn
function stop --on-signal TERM
    set -g stopped 1
end

function draw
    set -l row $argv[1]
    # one small write per row: the shell writes to the terminal too (prompt, typed keys), and a
    # big write can be split around its bytes. Each row saves and restores the cursor for the same reason.
    printf '\e[?2026h'
    for line in (string split \r\n -- $argv[2])
        printf '\e7\e[%s;1H%s\e8' $row $line
        set row (math $row + 1)
    end
    printf '\e[?2026l'
end

# false while a program (nvim from a key binding, say) holds the terminal instead of the shell:
# key bindings fire no fish_preexec, and drawing would land on that program's screen
function shell_in_foreground
    set -l ids (ps -o tpgid=,pgid= -p $argv[1] | string match -rg '(\d+)\s+(\d+)')
    set -q ids[2]; or exit # the shell is gone
    # a foreground group with no live process is a finished job the shell has not reclaimed from yet
    test "$ids[1]" = "$ids[2]"; or not pgrep -g "$ids[1]" >/dev/null
end

for frame in $frames[2..-2]
    set -q stopped; and exit
    test -e $argv[3]; and break
    # never wait for that program to quit: it may run for hours, and this process must not outlive its animation
    shell_in_foreground $argv[4]; or exit
    draw $argv[2] $frame
    sleep 0.025
end
draw $argv[2] $frames[-1]
