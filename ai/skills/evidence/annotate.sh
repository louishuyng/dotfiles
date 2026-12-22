#!/usr/bin/env bash
# Draw numbered boxes on an image and add a legend panel that explains each box.
# Usage: annotate.sh <in.png> <spec.txt> <out.png>
# The spec format is in annotate.md. Works on one screenshot or one video frame.
set -euo pipefail

if [ $# -ne 3 ]; then
  echo "usage: $0 <in.png> <spec.txt> <out.png>" >&2
  exit 2
fi
in=$1 spec=$2 out=$3
command -v magick >/dev/null || { echo "needs ImageMagick 7 (brew install imagemagick)" >&2; exit 1; }

red=${ANNOTATE_COLOR:-#e11d2e}
font=${ANNOTATE_FONT:-/System/Library/Fonts/Supplemental/Arial.ttf}
bold=${ANNOTATE_FONT_BOLD:-/System/Library/Fonts/Supplemental/Arial Bold.ttf}
panel=${ANNOTATE_PANEL_WIDTH:-520}

read -r w h < <(magick identify -format '%w %h\n' "$in")
title="" footer="" legend="" n=0
draw=(-fill none -stroke "$red" -strokewidth 3)
badges=()

while IFS= read -r line || [ -n "$line" ]; do
  case $line in
    ''|'#'*) ;;
    title\ *) title=${line#title } ;;
    footer\ *) footer=${line#footer } ;;
    box\ *)
      read -r _ a b text <<<"$line"
      IFS=, read -r x1 y1 <<<"$a"
      IFS=, read -r x2 y2 <<<"$b"
      if (( x1 < 0 || y1 < 0 || x2 > w || y2 > h || x1 >= x2 || y1 >= y2 )); then
        echo "box '$a $b' is outside the ${w}x${h} image or empty" >&2
        exit 1
      fi
      n=$((n + 1))
      draw+=(-draw "rectangle $x1,$y1 $x2,$y2")
      # Badge left of the box; to the right when there is no room on the left.
      cy=$(( (y1 + y2) / 2 ))
      if (( x1 >= 28 )); then cx=$((x1 - 14)); else cx=$((x2 + 14)); fi
      badges+=(-stroke none -fill "$red" -draw "circle $cx,$cy $((cx + 11)),$cy"
               -fill white -font "$bold" -pointsize 15 -gravity northwest
               -annotate "+$((cx - 4 - (n > 9 ? 4 : 0)))+$((cy - 9))" "$n")
      legend+="$n   $text"$'\n\n'
      ;;
    *) echo "unknown spec line: $line" >&2; exit 1 ;;
  esac
done <"$spec"

(( n > 0 )) || { echo "spec has no box lines" >&2; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

magick "$in" "${draw[@]}" "${badges[@]}" "$tmp/boxed.png"

text_w=$((panel - 48))
parts=()
if [ -n "$title" ]; then
  magick -background white -fill '#111111' -font "$bold" -pointsize 22 -size "${text_w}x" caption:"$title" "$tmp/title.png"
  parts+=("$tmp/title.png" -size "${text_w}x18" xc:white)
fi
magick -background white -fill '#333333' -font "$font" -pointsize 15 -interline-spacing 3 -size "${text_w}x" caption:"${legend%$'\n\n'}" "$tmp/legend.png"
parts+=("$tmp/legend.png")
if [ -n "$footer" ]; then
  magick -background white -fill "$red" -font "$bold" -pointsize 16 -size "${text_w}x" caption:"$footer" "$tmp/footer.png"
  parts+=(-size "${text_w}x24" xc:white "$tmp/footer.png")
fi
magick -background white "${parts[@]}" -append -bordercolor white -border 24 "$tmp/panel.png"

# Panel sits right of the image; the shorter of the two is padded to the taller.
magick -background white "$tmp/boxed.png" "$tmp/panel.png" -gravity north +append "$out"
echo "$out: $n boxes"
