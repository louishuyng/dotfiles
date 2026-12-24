const sceneArt = (() => {
  const WIDTH = 640;
  const HEIGHT = 400;
  const TAU = Math.PI * 2;
  const smallestLabel = 10;
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');

  const clamp = (x, low = 0, high = 1) => Math.max(low, Math.min(high, x));
  const lerp = (a, b, t) => a + (b - a) * t;
  const seg = (t, from, to) => clamp((t - from) / (to - from));
  const ease = x => x * x * (3 - 2 * x);
  const move = (t, from, to) => ease(seg(t, from, to));
  const settle = (t, omega) => t <= 0 ? 0 : 1 - (1 + omega * t) * Math.exp(-omega * t);
  const ring = (t, omega, decay) => t <= 0 ? 0 : Math.sin(omega * t) * Math.exp(-decay * t);
  const gray = v => `rgb(${v},${v},${v})`;

  function randoms(seed, count) {
    let value = seed;
    return Float32Array.from({ length: count }, () => (value = Math.imul(value, 16807) >>> 0) / 4294967296);
  }

  function trace(c, points) {
    c.beginPath();
    points.forEach(([x, y], i) => i ? c.lineTo(x, y) : c.moveTo(x, y));
  }

  let shownScale = 1;

  const ink = {
    ellipse(c, x, y, rx, ry, fill, angle = 0) {
      c.fillStyle = fill;
      c.beginPath();
      c.ellipse(x, y, Math.abs(rx), Math.abs(ry), angle, 0, TAU);
      c.fill();
    },
    shape(c, points, fill) {
      c.fillStyle = fill;
      trace(c, points);
      c.closePath();
      c.fill();
    },
    line(c, points, stroke, width) {
      c.strokeStyle = stroke;
      c.lineWidth = width;
      c.lineCap = 'round';
      c.lineJoin = 'round';
      trace(c, points);
      c.stroke();
    },
    lit(c, x, y, radius, bright, dark) {
      const light = c.createRadialGradient(x, y, 0, x, y, radius);
      light.addColorStop(0, gray(bright));
      light.addColorStop(1, gray(dark));
      return light;
    },
    down(c, top, bottom, ...values) {
      const light = c.createLinearGradient(0, top, 0, bottom);
      values.forEach((value, i) => light.addColorStop(i / (values.length - 1), gray(value)));
      return light;
    },
    label(c, text, x, y, { color = '#edece7', align = 'left', size = 14 } = {}) {
      c.fillStyle = color;
      // A label never prints under 10 CSS pixels, however narrow the window.
      c.font = `500 ${Math.max(size, smallestLabel / shownScale)}px "OpenMono Kinky", "IBM Plex Mono", ui-monospace, monospace`;
      c.textAlign = align;
      c.fillText(text, x, y);
    },
  };

  // The scene paints ordinary shapes on a small canvas; every pixel becomes one square of ink,
  // after the staggered screen in https://github.com/anomalyco/blood/blob/dev/site/Halftone.ts
  function createPlate(canvas, step) {
    const cols = Math.ceil(WIDTH / step);
    const rows = Math.ceil(HEIGHT / step);
    const small = document.createElement('canvas');
    small.width = cols;
    small.height = rows;
    const plate = small.getContext('2d', { willReadFrequently: true });
    const screen = canvas.getContext('2d');
    const grain = randoms(314159, cols * rows).map(value => 0.86 + value * 0.28);

    function print(erode) {
      const pixels = plate.getImageData(0, 0, cols, rows).data;
      const paper = new Path2D();
      const pink = new Path2D();
      for (let row = 0; row < rows; row++) {
        const y = (row + 0.5) * step;
        const shift = row % 2 ? step / 2 : 0;
        for (let col = 0; col < cols; col++) {
          const index = row * cols + col;
          const red = pixels[index * 4];
          if (red < 10) continue;
          const x = (col + 0.25) * step + shift;
          const worn = erode ? erode(x, y, grain[index]) : 0;
          if (worn >= 1) continue;
          const size = step * Math.min(1.04, Math.sqrt(red / 255) * grain[index]);
          const layer = worn > 0 || red > pixels[index * 4 + 1] * 1.35 ? pink : paper;
          layer.rect(x - size / 2, y - size / 2, size, size);
        }
      }
      screen.fillStyle = '#edece7';
      screen.fill(paper);
      screen.fillStyle = '#ff8fb1';
      screen.fill(pink);
    }

    return function frame(scene, time, name, shownWidth = canvas.clientWidth || WIDTH) {
      shownScale = shownWidth / WIDTH;
      const scale = canvas.width / WIDTH;
      plate.setTransform(1, 0, 0, 1, 0, 0);
      plate.globalAlpha = 1;
      plate.fillStyle = '#000';
      plate.fillRect(0, 0, cols, rows);
      plate.setTransform(1 / step, 0, 0, 1 / step, 0, 0);
      screen.setTransform(scale, 0, 0, scale, 0, 0);
      screen.globalAlpha = 1;
      screen.fillStyle = '#0a0a0a';
      screen.fillRect(0, 0, WIDTH, HEIGHT);
      const after = scene.draw(plate, time, name) ?? {};
      print(after.erode);
      after.over?.(screen);
    };
  }

  let current = null;

  function define(build) {
    current = build({ TAU, clamp, ease, gray, ink, lerp, move, randoms, ring, seg, settle });
    return current;
  }

  function mount(host, { words = { replay: 'Replay', time: 'Time in the scene' } } = {}) {
    const scene = current;
    const cover = Object.keys(scene.cases)[0];
    const canvas = document.createElement('canvas');
    const beat = document.createElement('p');
    const bar = document.createElement('div');
    const replay = document.createElement('button');
    const slider = document.createElement('input');
    canvas.setAttribute('role', 'img');
    beat.className = 'scene-beat';
    beat.setAttribute('aria-live', 'polite');
    bar.className = 'scene-time';
    replay.type = 'button';
    replay.textContent = words.replay;
    slider.type = 'range';
    slider.max = 1000;
    slider.setAttribute('aria-label', words.time);
    bar.append(replay, slider);
    host.replaceChildren(canvas, beat, bar);

    const frame = createPlate(canvas, scene.step ?? 2.5);
    let name = cover;
    let time = 0;
    let last = null;
    let visible = false;
    let playing = false;
    let request = 0;

    function show() {
      const end = scene.end(name);
      if (canvas.width) frame(scene, time, name);
      slider.value = Math.round(time / end * 1000);
      const text = scene.beats(name).findLast(([from]) => time >= from)[1];
      if (beat.textContent !== text) beat.textContent = text;
    }

    function tick(now) {
      request = 0;
      if (!visible || !playing) return;
      const end = scene.end(name);
      time = Math.min(end, time + (last === null ? 0 : clamp((now - last) / 1000, 0, 0.05)));
      last = now;
      playing = time < end;
      show();
      if (playing) request = requestAnimationFrame(tick);
    }

    function wake() {
      last = null;
      if (visible && playing && !request) request = requestAnimationFrame(tick);
    }

    function rest() {
      playing = false;
      time = scene.end(name);
      show();
    }

    function play(next) {
      name = Object.hasOwn(scene.cases, next) ? next : cover;
      canvas.setAttribute('aria-label', scene.beats(name).map(([, text]) => text).join(' '));
      if (reduced.matches) {
        rest();
        return;
      }
      time = 0;
      playing = true;
      show();
      wake();
    }

    function resize() {
      const width = Math.round(canvas.clientWidth * Math.min(devicePixelRatio || 1, 2));
      if (!width || width === canvas.width) return;
      canvas.width = width;
      canvas.height = Math.round(width * HEIGHT / WIDTH);
      show();
    }

    replay.hidden = reduced.matches;
    replay.addEventListener('click', () => play(name));
    slider.addEventListener('input', () => {
      playing = false;
      time = slider.value / 1000 * scene.end(name);
      show();
    });
    addEventListener('beforeprint', rest);
    new ResizeObserver(resize).observe(canvas);
    new IntersectionObserver(entries => {
      visible = entries.at(-1).isIntersecting;
      wake();
    }, { threshold: 0.35 }).observe(canvas);
    resize();
    play(cover);
    document.fonts.ready.then(show);
    return { play, resize };
  }

  return { WIDTH, HEIGHT, ink, define, mount, createPlate, get scene() { return current; } };
})();
