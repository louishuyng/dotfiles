#!/usr/bin/env python3
# Builds the pixel icon PNGs (rev 7) — standard library only. 1pt = 2px (Retina). Theme colors are passed as arguments
#   pixel.py <output dir> <--text> <--text-3> <--warn> [<--err>] [<--fast>]
# port (RJ45 11×11) · ts_on/ts_off (3×3 dots 11×11) · cat_<1-4>[_warn|_fast] (16×10, a cat newly drawn for this config)
import sys, zlib, struct, os
out, TEXT, TEXT3, WARN = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
def rgba(h):  # 0xAARRGGBB
    v = int(h, 16); return ((v >> 16) & 255, (v >> 8) & 255, v & 255, (v >> 24) & 255)
def png(path, rows):  # rows: per row, a list of colors (rgba) or None (in pt) → doubled
    w, h = len(rows[0]) * 2, len(rows) * 2
    raw = b''
    for r in rows:
        line = b''.join(bytes(c if c else (0, 0, 0, 0)) * 2 for c in r)
        raw += (b'\0' + line) * 2
    def chunk(t, d): return struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    open(path, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(raw)) + chunk(b'IEND', b''))
def bitmap(lines, col):
    return [[col if ch == '#' else None for ch in l] for l in lines]
os.makedirs(out, exist_ok=True)
T, T3, W = rgba(TEXT), rgba(TEXT3), rgba(WARN)
F = rgba(sys.argv[6]) if len(sys.argv) > 6 else T
png(f'{out}/port.png', bitmap(['...........', '###########', '#.........#', '#.#.#.#.#.#', '#.........#', '#.........#',
                                '#.........#', '###.....###', '..#.....#..', '..#######..', '...........'], T))
def dots(on):  # 3×3 dots (3pt) · 1pt apart. on = positions of lit dots (row, col)
    g = [[None] * 11 for _ in range(11)]
    for r in range(3):
        for c in range(3):
            col = T if (r, c) in on else T3
            for y in range(3):
                for x in range(3): g[r * 4 + y][c * 4 + x] = col
    return g
png(f'{out}/ts_on.png', dots({(1, 0), (1, 1), (1, 2), (2, 1)}))
png(f'{out}/ts_off.png', dots(set()))
top = ['...........#..#.', '#..........####.', '#..........#.##.', '.#.........####.', '..#############.', '..############..', '..###########...']
legs = {1: ['.##.........##..', '#.............#.', '................'],
        2: ['..#.#.....#.#...', '..#..#...#..#...', '................'],
        3: ['...##.....##....', '....#.....#.....', '....#.....#.....']}
legs[4] = legs[2]
for k in range(1, 5):
    png(f'{out}/cat_{k}.png', bitmap(top + legs[k], T))
    png(f'{out}/cat_{k}_warn.png', bitmap(top + legs[k], W))
    png(f'{out}/cat_{k}_fast.png', bitmap(top + legs[k], F))
# cat circle (rev 8): one 33×33pt image = grass kept only inside the circle + cat (frames 1-4, normal/warn). The circle border and background are the SketchyBar circle (item background)
#   grass: blade tips 21 · stems 22 · ground 23 to the bottom (filled with the blade color), blade = accent 55% + bg 45% = #26795A, 9-cell pattern 0 2 1 0 2 0 1 2 0
GROUND, BLADE = (0x12, 0x28, 0x1F, 255), (0x26, 0x79, 0x5A, 255)
PAT = [0, 2, 1, 0, 2, 0, 1, 2, 0]
def png_px(path, g):  # g: 66×66 px (=33pt@2x) as-is
    w, h = len(g[0]), len(g)
    raw = b''.join(b'\0' + b''.join(bytes(c if c else (0, 0, 0, 0)) for c in row) for row in g)
    def chunk(t, d): return struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    open(path, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(raw)) + chunk(b'IEND', b''))
# cat circle (10-02 rev 3): cat size = midway between the first (1 cell 2px, 16×10pt) and the second (3px, 24×15pt) — 1 cell 2.5px (alternating 2px·3px) → 20×12.5pt
#   there is no integer scale between 2 and 3, so cells alternate 2 and 3px (Retina 1px = 0.5pt, so the unevenness is barely visible)
#   grass too: blade tips 50px · stems 52px · ground 54px~ to the circle edge in the blade color. In px (66×66 = 33pt@2x), only inside the circle (radius 31px)
def inside_px(x, y): return (x + 0.5 - 33) ** 2 + (y + 0.5 - 33) ** 2 <= 31 ** 2
def span(i): return int(i * 2.5), int((i + 1) * 2.5)   # px range covered by cell i
UP = int(os.environ.get('CAT_UP', '1')) * 2   # raises grass and cat together (cell = 1pt = 2px). By request 10-02: 1 cell
for k in range(1, 5):
    for wname, col in (('', T), ('_warn', W), ('_fast', F)):
        g = [[None] * 66 for _ in range(66)]
        for x in range(66):
            for y in range(54 - UP, 66): g[y][x] = BLADE
            h = PAT[(x // 2) % 9]
            if h >= 1: g[52 - UP][x] = g[53 - UP][x] = BLADE
            if h == 2: g[50 - UP][x] = g[51 - UP][x] = BLADE
        X0, Y0 = 13, 27 - UP   # centered 40×25px (13~53), feet end at 52px = above the blade tips
        for r, line in enumerate(top + legs[k]):
            for c, ch in enumerate(line):
                if ch == '#':
                    y0, y1 = span(r); x0, x1 = span(c)
                    for yy in range(Y0 + y0, Y0 + y1):
                        for xx in range(X0 + x0, X0 + x1): g[yy][xx] = col
        g = [[g[y][x] if inside_px(x, y) else None for x in range(66)] for y in range(66)]
        png_px(f'{out}/cc_{k}{wname}.png', g)
# pilo circle (optional): a round face with two arms = the state of your Pilo agents. No mark icons - arm pose, expression and color only
#   16×12 cells (3px each = 48×36px), dead centre of the 66px circle: origin (9, 15) → centre (33, 33). Body 10×10 cells (cols 3~12 · rows 1~10), arms 3 cells on each side
#   pilo_<state>_<frame>.png (66×66) · pilo_s_<state>_<frame>.png (popup rows, 2px cells = 16×12pt)
ERR = rgba(sys.argv[5]) if len(sys.argv) > 5 else W
BODY = ['...####...', '.########.'] + ['##########'] * 6 + ['.########.', '...####...']   # rows 1~10
ARM = {'down': [(6, 2), (7, 1), (8, 1)], 'mid': [(6, 2), (6, 1), (6, 0)], 'up': [(5, 2), (4, 1), (3, 0)], 'upb': [(5, 2), (4, 1), (3, 1)],
       'droop': [(7, 2), (8, 2), (9, 2)], 'head': [(4, 2), (3, 2), (2, 3), (1, 4)], 'headb': [(4, 2), (3, 2), (2, 3)], 'tuck': [(7, 2), (8, 2)], None: []}
EYES = {'open': [(4, 5), (5, 5)], 'shut': [(5, 4), (5, 5)], 'x': [(4, 4), (4, 6), (5, 5), (6, 4), (6, 6)], 'gt': [(4, 4), (5, 5), (6, 4)], 'dot': [(5, 5)]}   # left eye (the right one is mirrored)
MOUTH = {'smile': [(7, 6), (8, 7), (8, 8), (7, 9)], 'o': [(8, 7), (8, 8)], 'flat': [(8, 6), (8, 7), (8, 8), (8, 9)], 'frown': [(8, 6), (7, 7), (7, 8), (8, 9)],
         'low': [(8, 6), (8, 7), (8, 8), (8, 9)], 'low1': [(8, 7), (8, 8), (8, 9)], '': []}   # low/low1 = empty gauge (one cell left ↔ none)
#  state: color, frames [(left arm, right arm, eyes, mouth, breathing)]
POSES = {
  'running': (T,   [('up', 'down', 'open', 'smile', 0), ('mid', 'mid', 'open', 'smile', 0), ('down', 'up', 'open', 'smile', 0), ('mid', 'mid', 'open', 'smile', 0)]),   # arms swinging in turn
  'blocked': (ERR, [('down', 'up', 'open', 'o', 0), ('down', 'upb', 'open', 'o', 0)]),                 # one arm up, waving
  'stalled': (W,   [('droop', 'droop', 'dot', 'frown', 0), ('droop', 'droop', 'shut', 'frown', 0)]),   # arms limp, slow blink
  'failed':  (ERR, [('up', 'up', 'x', 'flat', 0), ('upb', 'upb', 'x', 'flat', 0)]),                    # both arms up, flailing
  'gaveUp':  (ERR, [('head', 'head', 'shut', 'flat', 0), ('headb', 'headb', 'shut', 'flat', 0)]),      # holding its head
  'limited': (T3,  [('down', 'down', 'gt', 'low1', 0), ('down', 'down', 'gt', 'low', 0)]),             # arms down, empty gauge
  'idle':    (T3,  [('tuck', 'tuck', 'shut', '', 0), ('tuck', 'tuck', 'shut', '', 1)]),                # arms tucked, asleep (breathing)
  'unbound': (T3,  [(None, None, None, '', 0)]),                                                      # dim outline
}
def pose(state, k):  # 16×12 cells → color or None
    col, frames = POSES[state]; la, ra, e, m, br = frames[k]
    g = [[None] * 16 for _ in range(12)]
    rows = BODY[1:] if br else BODY   # breathing: one cell shorter (the top comes down)
    for r, line in enumerate(rows):
        for c, ch in enumerate(line):
            if ch == '#': g[r + 1 + br][c + 3] = col
    if e is None:   # no session: outline only
        full = [[bool(x) for x in row] for row in g]
        for r in range(12):
            for c in range(16):
                if full[r][c] and all(0 <= r + dr < 12 and 0 <= c + dc < 16 and full[r + dr][c + dc] for dr, dc in ((1, 0), (-1, 0), (0, 1), (0, -1))): g[r][c] = None
        return g
    for r, c in EYES[e] + MOUTH[m]: g[r][c] = None
    for r, c in EYES[e]: g[r][15 - c] = None
    for r, c in ARM[la]: g[r][c] = col
    for r, c in ARM[ra]: g[r][15 - c] = col
    return g
for st, (_, frames) in POSES.items():
    for k in range(len(frames)):
        g = [[None] * 66 for _ in range(66)]
        for r, row in enumerate(pose(st, k)):
            for c, col in enumerate(row):
                if col:
                    for yy in range(15 + r * 3, 18 + r * 3):
                        for xx in range(9 + c * 3, 12 + c * 3): g[yy][xx] = col
        png_px(f'{out}/pilo_{st}_{k + 1}.png', [[g[y][x] if inside_px(x, y) else None for x in range(66)] for y in range(66)])
    for k in range(len(frames)): png(f'{out}/pilo_s_{st}_{k + 1}.png', pose(st, k))   # popup rows move with the same frames
# DevOps infinity loop (LOGO=loop in config.sh), frames logo/NN.png: 44×18pt, a 2pt stroke in --text-3 and a comet running once around it
#   (head --text, tail --accent fading into the stroke). Only drawn when --accent is passed as the 7th argument
if len(sys.argv) > 7:
    import math
    AC, LW, LH, N, a = rgba(sys.argv[7]), 44, 18, 16, 20.0
    pts = []   # lemniscate of Bernoulli, sampled densely
    for i in range(1440):
        t = 2 * math.pi * i / 1440; d = 1 + math.sin(t) ** 2
        pts.append((21 + a * math.cos(t) / d, 8 + a * math.sin(t) * math.cos(t) / d))
    arc = [0.0]   # arc length up to each sample, so the comet moves at an even speed
    for i in range(1, len(pts)): arc.append(arc[-1] + math.dist(pts[i - 1], pts[i]))
    def at(frac):   # sample index at a fraction of the whole length
        want = (frac % 1.0) * arc[-1]
        return min(range(len(arc)), key=lambda i: abs(arc[i] - want))
    def mix(c1, c2, f): return tuple(round(c1[k] + (c2[k] - c1[k]) * f) for k in range(4))
    def dot(g, p, col):
        x, y = round(p[0]), round(p[1])
        for yy in (y, y + 1):
            for xx in (x, x + 1): g[yy][xx] = col
    os.makedirs(f'{out}/logo', exist_ok=True)
    for k in range(N):
        g = [[None] * LW for _ in range(LH)]
        for p in pts: dot(g, p, T3)
        for s in range(60, 0, -1):   # tail: a quarter of the loop behind the head, far end first
            dot(g, pts[at(k / N - s / 240)], mix(AC, T3, s / 60))
        dot(g, pts[at(k / N)], T)
        png(f'{out}/logo/{k:02d}.png', g)
# Skull logos (LOGO=skull | hoodie), frames logo_<name>/NN.png: 30 cells wide, cells of 2px (30pt wide, 26~30pt tall).
#   skull: tactical helmet (camo patches, night-vision goggles flipped up on the front, headset cups, mic boom) · hoodie: the same face inside a hood with accent drawstrings.
#   The eyes light up inside the sockets: dark → flicker → on (--accent) → peak (near white, the socket around it tinted) → fade.
#   Fixed palette except the glow and the drawstrings; sockets and teeth gaps are a drawn dark, not transparent, so they hold on a light bar too
if len(sys.argv) > 7:
    FACE = ['SSSSSSSSSSSSSSSSSS', 'SSSSSSSSSSSSSSSSSS', 'SSkkkkkSSSSkkkkkSS', 'SkkkkkkkSSkkkkkkkS', 'SkkLLLkkSSkkLLLkkS', 'SkkLLLkkSSkkLLLkkS',
            'SkkkkkkkSSkkkkkkkS', 'SSkkkkkSKKSkkkkkSS', 'SSSSSSSKKKKSSSSSSS', 'sSSSSSSKKKKSSSSSSs', '.SSSSSSSSSSSSSSSS.', '.SSKSKSKSKSKSKSSS.',
            '.SSKSKSKSKSKSKSSS.', '..SSSSSSSSSSSSSS..', '..SSKSKSKSKSKSSS..', '...SKSKSKSKSKSS...', '....sSSSSSSSSs....', '.....ssSSSSss.....']
    # night-vision goggles flipped up on the front of the helmet: mount arm from the top, two tubes side by side, lenses at their lower ends.
    #   Drawn inside the helmet outline — tubes standing above it read as rabbit ears
    HELMET = ['..........HHHHHHHHHH..........', '........HHHHHHmmHHHHHH........', '......HHHHcHHHmmHHHHcHHH......', '.....HHHggggggmmggggggHHH.....',
              '....HHHHmmmmmmmmmmmmmmHHHH....', '....HcHHmmmmmmmmmmmmmmHHcH....', '...HHHHHmmmmmmHHmmmmmmHHHHH...', '...HHcHHmTTTTmHHmTTTTmHHcHH...',
              '...HHHHHmTttTmHHmTttTmHHHHH...', '...HHccHmTTTTmHHmTTTTmHccHH...', '...HHHHHHmmmmHHHHmmmmHHHHHH...', '...hhhhhhhhhhhhhhhhhhhhhhhh...']
    GEAR = [('..ggEE', 'EEgg..'), ('..gEEE', 'EEEg..'), ('..EEEE', 'EEEE..'), ('..EEEE', 'EEEE..'), ('..EEEE', 'EEEE..'), ('..EEEE', 'EEEE..'),
            ('...EEE', 'EEE...'), ('...gE.', '.E....'), ('...g..', '......'), ('...g..', '......'), ('...g..', '......'), ('....g.', '......'),
            ('....gg', '......'), ('.....G', '......')]   # rails, headset cups, mic boom down to the mouth (left side)
    ARMY = HELMET + [(GEAR[i] if i < len(GEAR) else ('......', '......'))[0] + f + (GEAR[i] if i < len(GEAR) else ('......', '......'))[1] for i, f in enumerate(FACE)]
    HOOD = ['...........OOOOOOOO...........', '........OOOOOOOOOOOOOO........', '.....OOOOOOOOOOOOOOOOOOOO.....', '...OOOOOOOooooooooooOOOOOOO...',
            '..OOOOOooooooooooooooooOOOOO..'] + ['.OOOoo' + f.replace('.', 'o') + 'ooOOO.' for f in FACE] + \
           ['.OOOOOOOooooooooooooooOOOOOOO.', 'OOOOOOOOOOOaOOOOOOaOOOOOOOOOOO', 'OOOOOOOOOOOaOOOOOOaOOOOOOOOOOO']
    AC = rgba(sys.argv[7])
    PAL = {'H': (0x6b, 0x73, 0x4a, 255), 'c': (0x49, 0x54, 0x35, 255), 'h': (0x41, 0x47, 0x2d, 255), 'm': (0x25, 0x29, 0x24, 255),
           'g': (0x6e, 0x76, 0x72, 255), 'G': (0xa6, 0xad, 0xa9, 255), 'T': (0x2f, 0xa8, 0xa0, 255), 't': (0xc8, 0xff, 0xf6, 255), 'E': (0xb5, 0xa2, 0x76, 255),
           'O': (0x4a, 0x55, 0x66, 255), 'o': (0x1b, 0x1f, 0x26, 255), 'a': AC,
           'S': (0xe8, 0xe6, 0xdc, 255), 's': (0xa9, 0xa7, 0x9c, 255), 'K': (0x10, 0x12, 0x12, 255)}
    DARK = PAL['K']; PEAK = (0xe6, 0xff, 0xea, 255)
    mix = lambda a, b, t: tuple(round(a[k] + (b[k] - a[k]) * t) for k in range(4))
    def eye(f): return mix(DARK, AC, f) if f <= 1 else mix(AC, PEAK, f - 1)   # 0 off · 1 accent · 2 peak
    for name, art in (('skull', ARMY), ('hoodie', HOOD)):
        assert all(len(l) == 30 for l in art), [len(l) for l in art]
        os.makedirs(f'{out}/logo_{name}', exist_ok=True)
        for k, f in enumerate([0, 0.6, 0, 0.8, 1, 2, 2, 1.5, 1, 1, 0.7, 0.35]):
            cell = dict(PAL, L=eye(f), k=mix(DARK, AC, 0.3 * f))
            png(f'{out}/logo_{name}/{k:02d}.png', [[cell.get(ch) for ch in line] for line in art])
