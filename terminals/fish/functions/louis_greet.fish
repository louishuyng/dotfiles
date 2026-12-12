# args: cache slot, then the text lines
# prints the path of the cached intro frames, rendering them when the generator, avatar or text changed
function _louis_intro_cache
    set -l dir $__fish_config_dir/assets
    set -l cache ~/.cache/fish/louis_intro.$argv[1].frames
    set -e argv[1]
    set -l key (string join ' | ' -- $argv)
    if not test $cache -nt $dir/louis_intro.py -a $cache -nt $dir/louis_avatar.ansi; or test "$(head -n1 $cache)" != "$key"
        mkdir -p (builtin path dirname $cache)
        begin
            echo $key
            python3 $dir/louis_intro.py $dir/louis_avatar.ansi $argv
        end >$cache.tmp 2>/dev/null; and command mv -f $cache.tmp $cache; or return 1
    end
    echo $cache
end

# prints the screen row the cursor is on; fails when the terminal does not answer
function _louis_cursor_row
    set -l saved (stty -g </dev/tty)
    stty -icanon -echo min 0 time 2 </dev/tty
    printf '\e[6n' >/dev/tty
    set -l row (dd bs=32 count=1 </dev/tty 2>/dev/null | string match -rg '\e\[(\d+);\d+R')
    stty $saved </dev/tty
    echo $row
    test -n "$row"
end

function louis_greet --description 'Cyberpunk LOUIS start page'
    _louis_intro_stop
    echo
    # one per line of the intro: dim|bright|bright, 28 characters each at most
    set -l taglines \
        'WAKE UP|LOUIS|THE NET IS VAST' \
        'HELLO, FRIEND|LOUIS|JACK IN' \
        'WAKE UP, SAMURAI|WE HAVE A CITY|TO BURN' \
        'THE STREET|FINDS ITS OWN USES|FOR THINGS' \
        'INFORMATION|WANTS TO BE|FREE' \
        'REALITY IS|A THING OF|THE PAST' \
        'I NEVER|ASKED|FOR THIS' \
        'ALL THOSE MOMENTS|LOST IN TIME|LIKE TEARS IN RAIN'
    set -l pick (random 1 (count $taglines))
    set -l lines (string split '|' -- $taglines[$pick]) "$USER@"(prompt_hostname)" · fish $FISH_VERSION"

    # regenerate the avatar from the GitHub one:
    #   magick avatar.png -colorspace Gray -level 15%,75% g.png
    #   chafa --format symbols --symbols braille --colors none --bg white --fg black --size 32x16 g.png
    set -l frames
    if test "$COLUMNS" -ge 78; and set -l cache (_louis_intro_cache $pick $lines)
        set frames (string split \f -- (tail -n +2 $cache | string collect))
    end
    if set -q frames[1]
        if isatty stdout
            set -l height (count (string split \n -- $frames[-1]))
            # scroll now to leave room for the prompt: the player draws at a fixed screen row
            printf '%s\n\n\n\n\n\e[4A' $frames[1]
            if set -l row (_louis_cursor_row)
                set -l skip ~/.cache/fish/louis_intro.$fish_pid.skip
                fish -N $__fish_config_dir/assets/louis_intro_play.fish $cache (math $row - $height) $skip $fish_pid &
                set -l pid $last_pid
                set -g __louis_intro_pid $pid
                disown $pid

                # command output scrolls the field away from that row, so finish the animation first
                function _louis_intro_finish --on-event fish_preexec --inherit-variable pid --inherit-variable skip
                    functions -e _louis_intro_finish
                    kill -0 $pid 2>/dev/null; or return
                    echo >$skip
                    set -l tries 0
                    while kill -0 $pid 2>/dev/null
                        # a player blocked on a frozen terminal (ctrl-s) must not hang the shell
                        set tries (math $tries + 1)
                        test $tries -gt 100; and kill -KILL $pid 2>/dev/null
                        sleep 0.01
                    end
                    command rm -f $skip
                end
                return
            end
            printf '\e[%sA' $height
        end
        printf '%s\n' $frames[-1]
    else
        printf '  %s\n' $lines
    end
end
