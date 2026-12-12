#!/usr/bin/env python3
"""Render the LOUIS intro frames: the art spins to rest inside a drifting
dot field while the text decrypts. Frames go to stdout, separated by \\f;
the field's "width height" in cells goes to stderr.

usage: louis_intro.py [--scale=N] ART DIM_LINE BRIGHT_LINE BRIGHT_LINE INFO_LINE
       louis_intro.py --play FRAMES
ART is braille art (chafa output) or plain ASCII art; --scale enlarges ASCII art.
--play animates a frames file (two header lines, then the frames) in place, in a
terminal of its own: nvim's dashboard.
"""
import math
import random
import sys
import time

FRAMES = 40
AX, AY = 4, 2  # art cell offset inside the field
TEXT_WIDTH = 28
# W, H, TX (text column) and TEXT_ROWS depend on the art's size: set_layout
TEXT_START = (4, 8, 12, 18)  # frame each line starts decrypting
TEXT_SGR = ("38;5;244", "1;39", "1;39", "38;5;244")
NOISE_SGR, GLITCH_SGR = "38;5;22", "38;5;35"
AVATAR_GRAD = (48, 47, 41, 35, 35, 34)  # phosphor greens, top to bottom
# braille dot bit for (dx, dy) inside a cell
BIT = ((0x01, 0x08), (0x02, 0x10), (0x04, 0x20), (0x40, 0x80))
NOISE = " ⠁⠄⠅⠕⢕⢝⢵⢽"  # dot field glyphs, sparse to dense


def load_ascii(rows, scale):
    """One dot column and two dot rows per character, which keeps the art's proportions."""
    width = max(len(row) for row in rows)
    base = [[False] * width for _ in range(len(rows) * 2)]
    for y, row in enumerate(rows):
        for x, ch in enumerate(row):
            if ch != " ":
                base[y * 2][x] = ch not in "_.,"  # low glyphs light only the lower dot
                base[y * 2 + 1][x] = ch not in "'\"`~^"  # high glyphs only the upper
    w = round(width * scale)
    h = round(len(base) * scale)
    px, py = 8, 8  # blank dots around the art, so it doesn't touch the edge of its card
    return [
        [0 <= y < h and 0 <= x < w and base[int(y / scale)][int(x / scale)] for x in range(-px, w + w % 2 + px)]
        for y in range(-py, -(-h // 4) * 4 + py)
    ]


def load_avatar(path, scale):
    rows = [line.rstrip("\n") for line in open(path, encoding="utf-8") if line.strip()]
    if not any(ord(ch) >= 0x2800 for ch in "".join(rows)):
        return load_ascii(rows, scale)
    dots = [[False] * (len(rows[0]) * 2) for _ in range(len(rows) * 4)]
    for cy, row in enumerate(rows):
        for cx, ch in enumerate(row):
            bits = ord(ch) - 0x2800
            for dy in range(4):
                for dx in range(2):
                    dots[cy * 4 + dy][cx * 2 + dx] = bool(bits & BIT[dy][dx])
    return dots


def set_layout(avatar):
    global W, H, TX, TEXT_ROWS
    cols, rows = len(avatar[0]) // 2, len(avatar) // 4
    H = rows + 2 * AY
    TX = AX + cols + 6
    W = TX + TEXT_WIDTH + 2
    TEXT_ROWS = (H // 2 - 3, H // 2 - 2, H // 2 - 1, H // 2 + 3)


def density(x, y, t):
    n = (
        math.sin(x * 0.19 + t)
        + math.sin(y * 0.41 - t * 0.7)
        + math.sin((x + y) * 0.13 + t * 0.5)
        + math.sin((x - 2 * y) * 0.09 - t * 0.3)
    )
    return max(0.0, 0.42 + n * 0.2)


def render(avatar, lines, f):
    last = f == FRAMES - 1
    p = f / (FRAMES - 1)
    scale = math.cos(2 * math.pi * (1 - p) ** 3)  # one eased turn about the vertical axis
    aw, ah = len(avatar[0]), len(avatar)
    mid = (aw - 1) / 2
    rng = random.Random(f)

    text = {}  # (row, col) -> (char, sgr)
    for line, row, start, sgr in zip(lines, TEXT_ROWS, TEXT_START, TEXT_SGR):
        shown = len(line) if last else max(0, min(len(line), (f - start) * 2))
        if not shown:
            continue
        text[row, TX - 1] = (" ", sgr)
        for i in range(shown):
            text[row, TX + i] = (line[i], sgr)
        tail = TX + shown
        if shown < len(line):
            for i in range(2):
                text[row, tail + i] = (rng.choice("~:;=+·"), GLITCH_SGR)
            tail += 2
        text[row, tail] = (" ", sgr)

    out = []
    for cy in range(H):
        cells = []
        for cx in range(W):
            if (cy, cx) in text:
                cells.append(text[cy, cx])
                continue
            ay, ax = (cy - AY) * 4, (cx - AX) * 2
            bits = 0
            in_card = False
            if 0 <= ay < ah:
                in_card = abs(ax + 0.5 - mid) <= mid * abs(scale) + 3
                for dy in range(4):
                    for dx in range(2):
                        if abs(scale) < 0.05:
                            continue
                        sx = round(mid + (ax + dx - mid) / scale)
                        if 0 <= sx < aw and avatar[ay + dy][sx]:
                            bits |= BIT[dy][dx]
            if bits:
                grad = AVATAR_GRAD[(cy - AY) * len(AVATAR_GRAD) // (ah // 4)]
                cells.append((chr(0x2800 + bits), f"38;5;{grad}"))
            elif in_card:
                cells.append((" ", ""))
            else:
                d = density(cx, cy, f * 0.12) + (cx * 7 + cy * 13) % 5 * 0.03
                cells.append((NOISE[min(len(NOISE) - 1, int(d * len(NOISE)))], NOISE_SGR))
        row, cur = "  ", ""
        for ch, sgr in cells:
            if ch != " " and sgr != cur:
                row += f"\x1b[0;{sgr}m"
                cur = sgr
            row += ch
        out.append(row + "\x1b[0m")
    assert len(out) == H
    return "\r\n".join(out)  # \r: the player draws frames at an absolute position


def play(path):
    frames = open(path, encoding="utf-8").read().split("\n", 2)[2].split("\f")
    up = frames[0].count("\n")
    sys.stdout.write("\x1b[?25l")
    for frame in frames[:-1]:
        # no trailing newline: the frame fills the terminal exactly, a newline would scroll it
        sys.stdout.write(f"{frame}\r\x1b[{up}A")
        sys.stdout.flush()
        time.sleep(0.03)
    sys.stdout.write(frames[-1])


def main():
    if sys.argv[1] == "--play":
        return play(sys.argv[2])
    scale = 1.0
    if sys.argv[1].startswith("--scale="):
        scale = float(sys.argv.pop(1).split("=")[1])
    avatar = load_avatar(sys.argv[1], scale)
    set_layout(avatar)
    assert (W, H, TX, TEXT_ROWS) == (72, 20, 42, (7, 8, 9, 13)) or len(avatar) != 64  # the avatar's layout
    sys.stderr.write(f"{W + 2} {H}")
    lines = [line[:TEXT_WIDTH] for line in sys.argv[2:6]]
    sys.stdout.write("\f".join(render(avatar, lines, f) for f in range(FRAMES)))


if __name__ == "__main__":
    main()
