#!/bin/bash
# Screen locked: nobody sees the frame loops (cat, cursor blink, pilo, disc, logo), so they are stopped; unlocking continues them.
# A loop started while locked (reload) just runs. The clock loop is not a frame loop and keeps going.
case "$SENDER" in screen_locked) s=STOP ;; screen_unlocked) s=CONT ;; *) exit 0 ;; esac
pkill -$s -f '^/bin/bash .*/plugins/(cat|blink|pilo_anim|disc|logo)\.sh( |$)'
