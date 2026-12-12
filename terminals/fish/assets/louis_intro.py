#!/usr/bin/env python3
"""Render the LOUIS intro frames: the avatar spins to rest inside a drifting
dot field while the text decrypts. Frames go to stdout, separated by \\f.

usage: louis_intro.py avatar.ansi DIM_LINE BRIGHT_LINE BRIGHT_LINE INFO_LINE
"""
import math
import random
import sys

W, H, FRAMES = 72, 20, 40
AX, AY = 4, 2  # avatar cell offset inside the field
TX = 42  # text column
TEXT_ROWS = (7, 8, 9, 13)
TEXT_START = (4, 8, 12, 18)  # frame each line starts decrypting
TEXT_SGR = ("38;5;244", "1;39", "1;39", "38;5;244")
NOISE_SGR, GLITCH_SGR = "38;5;22", "38;5;35"
AVATAR_GRAD = (48, 47, 41, 35, 35, 34)  # phosphor greens, top to bottom
# braille dot bit for (dx, dy) inside a cell
BIT = ((0x01, 0x08), (0x02, 0x10), (0x04, 0x20), (0x40, 0x80))
NOISE = " ⠁⠄⠅⠕⢕⢝⢵⢽"  # dot field glyphs, sparse to dense


def load_avatar(path):
    rows = [line.rstrip("\n") for line in open(path, encoding="utf-8") if line.strip()]
    dots = [[False] * (len(rows[0]) * 2) for _ in range(len(rows) * 4)]
    for cy, row in enumerate(rows):
        for cx, ch in enumerate(row):
            bits = ord(ch) - 0x2800
            for dy in range(4):
                for dx in range(2):
                    dots[cy * 4 + dy][cx * 2 + dx] = bool(bits & BIT[dy][dx])
    return dots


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


def main():
    avatar = load_avatar(sys.argv[1])
    lines = [line[: W - TX - 2] for line in sys.argv[2:6]]
    sys.stdout.write("\f".join(render(avatar, lines, f) for f in range(FRAMES)))


if __name__ == "__main__":
    main()
