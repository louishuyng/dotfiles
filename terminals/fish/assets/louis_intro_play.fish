# Plays the LOUIS intro behind a live prompt.
# args: frames file, screen row of the field's first line, skip-flag file
set -l frames (string split \f -- (tail -n +2 $argv[1] | string collect))

function draw
    # one synchronized update; the cursor is saved and restored so typing at the prompt is undisturbed
    printf '\e[?2026h\e7\e[%s;1H%s\e8\e[?2026l' $argv
end

for frame in $frames[2..-2]
    test -e $argv[3]; and break
    draw $argv[2] $frame
    sleep 0.03
end
draw $argv[2] $frames[-1]
