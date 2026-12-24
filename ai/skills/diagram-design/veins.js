// The wet shapes below are ported from bloodyframes, examples/brand/blood.blood:
// https://github.com/tuancookiez-hub/bloodyframes/blob/37c7ce6c7e5212a2bab13ef2ae8f6d0eed4538ee/examples/brand/blood.blood
/*
MIT License

Copyright (c) 2026 tuancookiez-hub

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/
function createPool(canvas) {
  const BLOOD = '#dc1f3a'
  const LIGHT = '#ff4258'
  const DARK = '#7a0f20'
  const GLINT = '#ffe3dc'
  const CELL = 3
  const SOFT = 12
  const DOTS = 5
  const FAR = -1000
  const NOWHERE = -1
  const context = canvas.getContext('2d')
  const clamp = (v, low = 0, high = 1) => Math.max(low, Math.min(high, v))
  let across = 0
  let down = 0
  let depth = new Float32Array(0)

  function resize(width, height) {
    const ratio = Math.min(devicePixelRatio || 1, 2)
    canvas.width = Math.round(width * ratio)
    canvas.height = Math.round(height * ratio)
    context.setTransform(ratio, 0, 0, ratio, 0, 0)
    across = Math.ceil(width / CELL) + 1
    down = Math.ceil(height / CELL) + 1
    depth = new Float32Array(across * down)
  }

  function empty() {
    depth.fill(FAR)
  }

  // Empties everything outside the band from y0 to y1.
  function keepBand(y0, y1) {
    depth.fill(FAR, 0, across * clamp(Math.ceil(y0 / CELL), 0, down))
    depth.fill(FAR, across * clamp(Math.floor(y1 / CELL), 0, down))
  }

  // Two shapes closer than `melt` pull on each other.
  function join(a, b, melt) {
    const near = melt - Math.abs(a - b)
    return Math.max(a, b) + (near > 0 ? near * near / (4 * melt) : 0)
  }

  function each(x0, y0, x1, y1, change) {
    const left = Math.max(0, Math.floor(x0 / CELL))
    const top = Math.max(0, Math.floor(y0 / CELL))
    const right = Math.min(across - 1, Math.ceil(x1 / CELL))
    const bottom = Math.min(down - 1, Math.ceil(y1 / CELL))
    for (let row = top; row <= bottom; row++) {
      for (let col = left; col <= right; col++) {
        const at = row * across + col
        depth[at] = change(depth[at], col * CELL, row * CELL)
      }
    }
  }

  function ball(cx, cy, r, melt = 10) {
    const reach = r + melt
    each(cx - reach, cy - reach, cx + reach, cy + reach, (d, x, y) => join(d, r - Math.hypot(x - cx, y - cy), melt))
  }

  function line(x0, y0, x1, y1, radius) {
    const dx = x1 - x0
    const dy = y1 - y0
    const long = dx * dx + dy * dy
    if (long < 1) return
    const margin = 22
    each(Math.min(x0, x1) - margin, Math.min(y0, y1) - margin, Math.max(x0, x1) + margin, Math.max(y0, y1) + margin, (d, x, y) => {
      const u = clamp(((x - x0) * dx + (y - y0) * dy) / long)
      const away = Math.hypot(x - x0 - u * dx, y - y0 - u * dy)
      return away > margin ? d : join(d, radius(u) - away, 6)
    })
  }

  // Fills a box up to the line surface(x).
  function tank(x, y, width, height, surface) {
    const round = 5
    const cx = x + width / 2
    const cy = y + height / 2
    each(x - 4, y - 4, x + width + 4, y + height + 4, (d, px, py) => {
      const ox = Math.abs(px - cx) - width / 2 + round
      const oy = Math.abs(py - cy) - height / 2 + round
      const box = round - Math.hypot(Math.max(ox, 0), Math.max(oy, 0)) - Math.min(Math.max(ox, oy), 0)
      return join(d, Math.min(box, py - surface(px)), 4)
    })
  }

  function crossing(field, id) {
    const along = across * down
    const upright = id >= along
    const i = upright ? id - along : id
    const from = field[i]
    const to = field[upright ? i + across : i + 1]
    const k = clamp(-from / (to - from), 0.02, 0.98)
    return [(i % across + (upright ? 0 : k)) * CELL, (Math.floor(i / across) + (upright ? k : 0)) * CELL]
  }

  // Walks the edge of everything above 0. `next` leads from one crossed cell side to the following one.
  function outline(field) {
    const along = across * down
    const next = new Int32Array(2 * along).fill(NOWHERE)
    const found = []
    const link = (from, to) => {
      next[from] = to
      found.push(from)
    }
    for (let row = 0; row < down - 1; row++) {
      let a = false
      let d = false
      for (let col = 0; col < across - 1; col++) {
        const i = row * across + col
        const b = row > 0 && col + 2 < across && field[i + 1] > 0
        const c = row + 2 < down && col + 2 < across && field[i + across + 1] > 0
        if (a !== b || b !== c || c !== d) {
          const top = i
          const bottom = i + across
          const left = along + i
          const right = along + i + 1
          if (a && !b) link(top, d ? (c ? right : bottom) : (c ? right : left))
          if (b && !c) link(right, a ? (d ? bottom : left) : (d ? bottom : top))
          if (c && !d) link(bottom, b ? (a ? left : top) : (a ? left : right))
          if (d && !a) link(left, c ? (b ? top : right) : (b ? top : bottom))
        }
        a = b
        d = c
      }
    }
    const path = new Path2D()
    for (const first of found) {
      const ring = []
      let id = first
      while (next[id] !== NOWHERE) {
        ring.push(crossing(field, id))
        const to = next[id]
        next[id] = NOWHERE
        id = to
      }
      const count = ring.length
      if (count < 4) continue
      path.moveTo((ring[0][0] + ring[1][0]) / 2, (ring[0][1] + ring[1][1]) / 2)
      for (let n = 1; n <= count; n++) {
        const here = ring[n % count]
        const after = ring[(n + 1) % count]
        path.quadraticCurveTo(here[0], here[1], (here[0] + after[0]) / 2, (here[1] + after[1]) / 2)
      }
      path.closePath()
    }
    return path
  }

  function mixed(field, i, a, b) {
    const top = field[i] * (1 - a) + field[i + 1] * a
    const bottom = field[i + across] * (1 - a) + field[i + across + 1] * a
    return top * (1 - b) + bottom * b
  }

  // A flat shape, dark and light halftone dots that follow the light, and hard glints.
  function paint(ripple) {
    const high = new Float32Array(depth.length)
    const shade = new Float32Array(depth.length)
    const shine = new Float32Array(depth.length).fill(-1)
    for (let i = 0; i < depth.length; i++) {
      if (depth[i] < -CELL) continue
      const k = 1 - clamp(depth[i] / SOFT)
      const up = depth[i] > 0 ? ripple(i % across * CELL, Math.floor(i / across) * CELL) : 0
      high[i] = SOFT * Math.sqrt(1 - k * k) + up
    }
    const dark = new Path2D()
    const light = new Path2D()
    for (let row = 1; row < down - 1; row++) {
      for (let col = 1; col < across - 1; col++) {
        const i = row * across + col
        if (depth[i] < -CELL) continue
        const nx = (high[i - 1] - high[i + 1]) / (2 * CELL)
        const ny = (high[i - across] - high[i + across]) / (2 * CELL)
        const size = Math.sqrt(nx * nx + ny * ny + 1)
        shade[i] = (-0.5 * nx - 0.62 * ny + 0.6) / size
        if (depth[i] <= 1.5) continue
        const x = col * CELL
        const y = row * CELL
        const wave = Math.sin(x * 0.031 + y * 0.023 + ripple(x, y) * 0.5) + Math.sin(x * 0.017 - y * 0.041 + 2)
        shine[i] = 0.13 - Math.abs((-0.62 * nx - 0.78 * ny) / size - 0.6) - Math.max(0, 0.5 - wave) * 0.16
      }
    }
    const step = DOTS * Math.SQRT1_2
    for (let n = 1; n * step < (down - 1) * CELL; n++) {
      for (let m = n & 1; m * step < (across - 1) * CELL; m += 2) {
        const x = m * step
        const y = n * step
        const col = Math.floor(x / CELL)
        const row = Math.floor(y / CELL)
        const i = row * across + col
        if (depth[i] < -CELL) continue
        const a = x / CELL - col
        const b = y / CELL - row
        const room = mixed(depth, i, a, b)
        if (room < 0.8) continue
        const s = mixed(shade, i, a, b)
        const isDark = s < 0.57
        const r = Math.min(DOTS * 0.62 * Math.sqrt(clamp(isDark ? (0.57 - s) * 1.7 : (s - 0.66) * 2.4)), room)
        if (r <= 0.35) continue
        const dots = isDark ? dark : light
        dots.moveTo(x + r, y)
        dots.arc(x, y, r, 0, Math.PI * 2)
      }
    }
    for (const [path, fill] of [[outline(depth), BLOOD], [dark, DARK], [light, LIGHT], [outline(shine), GLINT]]) {
      context.fillStyle = fill
      context.fill(path)
    }
  }

  return { context, resize, empty, keepBand, ball, line, tank, paint }
}
