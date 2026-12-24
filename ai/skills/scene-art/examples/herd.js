sceneArt.define(({ TAU, clamp, gray, ink, lerp, move, randoms, seg, settle }) => {
  const count = 400;
  const roll = randoms(2024, count * 4);
  const ravine = { left: 392, right: 556, ground: 286 };
  const snap = 2.9;
  const animals = Array.from({ length: count }, (_, i) => {
    const depth = Math.sqrt(roll[i]);
    const first = i < 16;
    return {
      depth: first ? 0.3 + roll[i] * 0.3 : depth,
      size: first ? 0.7 : 0.4 + depth * 0.66,
      rest: first ? 408 + (i % 8) * 19 : -6 + roll[i + count] * (372 - depth * 40),
      arrive: first ? 2 + i * 0.05 : 2.1 + roll[i + count * 2] * 1.5,
      speed: 250 + roll[i + count * 3] * 90,
      phase: roll[i + count * 3] * TAU,
      first,
    };
  }).sort((a, b) => a.depth - b.depth);
  const dust = randoms(5, 240);

  function drawBull(c, x, y, size, gait, running, light, angle = 0, facing = 1) {
    c.save();
    c.translate(x, y);
    c.rotate(angle);
    c.scale(size * facing, size);
    const stride = running ? 1 : 0;
    c.rotate(Math.sin(gait) * 0.07 * stride);
    c.translate(0, -Math.abs(Math.sin(gait)) * 6 * stride);
    for (const [hip, offset, shade] of [[-19, 0.5, 0.35], [15, 3.4, 0.35], [-24, 0, 0.7], [20, 2.9, 0.7]]) {
      const swing = Math.sin(gait + offset) * stride;
      const tuck = Math.max(0, Math.cos(gait + offset)) * 7 * stride;
      ink.line(c, [[hip, -20], [hip + swing * 9 + 2, -10], [hip + swing * 18, -tuck]], gray(light * shade), 5);
    }
    c.beginPath();
    c.moveTo(-32, -34);
    c.quadraticCurveTo(-18, -41, -4, -38);
    c.quadraticCurveTo(6, -54, 20, -47);
    c.lineTo(33, -38);
    c.quadraticCurveTo(45, -31, 46, -19);
    c.quadraticCurveTo(38, -12, 31, -20);
    c.quadraticCurveTo(24, -8, 13, -13);
    c.quadraticCurveTo(-8, -18, -26, -14);
    c.quadraticCurveTo(-37, -22, -32, -34);
    c.closePath();
    c.strokeStyle = '#000';
    c.lineWidth = 5;
    c.stroke();
    c.fillStyle = ink.down(c, -50, -10, light, light * 0.55, light * 0.08);
    c.fill();
    ink.line(c, [[28, -41], [33, -52], [42, -53]], gray(Math.min(255, light * 1.3)), 3.6);
    ink.ellipse(c, 36, -29, 2.4, 2.4, '#000');
    ink.line(c, [[-32, -33], [-41, -36 + Math.sin(gait) * 5], [-47, -30 + Math.sin(gait) * 7]], gray(light * 0.7), 3);
    c.restore();
  }

  const sprites = new Map();
  function spriteOf(gait, running, light) {
    const pose = running ? Math.floor(((gait / TAU) % 1) * 12) : 0;
    const shade = Math.round(light / 20) * 20;
    const id = `${pose}|${running}|${shade}`;
    if (!sprites.has(id)) {
      const image = document.createElement('canvas');
      image.width = 120;
      image.height = 76;
      drawBull(image.getContext('2d'), 56, 68, 1, pose / 12 * TAU, running, shade);
      sprites.set(id, image);
    }
    return sprites.get(id);
  }

  function single(t, name) {
    if (name === 'hit') {
      const out = move(t, 0.2, 1);
      const back = move(t, 1.25, 1.9);
      return { x: -80 + out * 162 - back * 26, facing: t > 1.2 ? -1 : 1, running: (t > 0.2 && t < 1) || (t > 1.25 && t < 1.9) };
    }
    return { x: -80 + 650 * seg(t, 0.2, 3.1), facing: 1, running: t < 3.1 };
  }

  return {
    name: 'herd',
    step: 2.3,
    cases: { stampede: 'Stampede', hit: 'CDN hit', miss: 'Cache miss' },
    end: name => ({ hit: 2.8, miss: 4, stampede: 6 })[name],
    beats: name => ({
      hit: [[0, 'A shopper asks for a results page.'], [1, 'The CDN has it at the gate. 18 ms, and the bridge is never used.']],
      miss: [[0, 'The CDN and Redis have nothing, so one query runs on.'], [1.9, 'One query crosses the bridge. It barely bends.'], [3, 'Answered in 140 ms, inside the 250 ms budget.']],
      stampede: [[0, 'A popular key expires. The gate is gone.'], [0.7, 'Every request in the next second misses together.'], [2.2, '400 queries reach the search index at once.'], [snap, 'It times out. p95 is 920 ms against a budget of 250.'], [4.6, 'Redis is still empty, so the next wave will miss too.']],
    })[name],
    draw(c, t, name) {
      const mob = name === 'stampede';
      const broken = mob && t > snap;
      const since = Math.max(0, t - snap);
      const runner = mob ? null : single(t, name);
      const shake = mob ? Math.sin(t * 61) * 1.6 * seg(t, 1, 2.2) * (1 - seg(t, 3.4, 4.2)) : 0;
      c.translate(0, shake);

      const near = [[ravine.left, ravine.ground], [ravine.left + 9, 318], [ravine.left - 5, 352], [ravine.left + 3, 400]];
      const far = [[ravine.right, ravine.ground], [ravine.right - 8, 326], [ravine.right + 7, 360], [ravine.right - 2, 400]];
      ink.line(c, near, gray(120), 5);
      ink.line(c, far, gray(120), 5);
      ink.line(c, [[ravine.right, ravine.ground], [640, ravine.ground]], gray(150), 4);
      if (!mob) ink.line(c, [[0, ravine.ground + 22], [330, ravine.ground + 22], [ravine.left, ravine.ground]], gray(150), 4);
      for (let i = 0; i < 90; i++) {
        const x = dust[i] * 640;
        const y = 318 + dust[i + 90] * 80;
        if (x < ravine.left - 16 || x > ravine.right + 16) ink.ellipse(c, x, y, 2 + dust[i + 30] * 7, 1.6, gray(70));
      }

      const load = mob ? seg(t, 2, snap) : runner.x > 380 && runner.x < 540 ? Math.sin(seg(runner.x, 380, 540) * Math.PI) * 0.16 : 0;
      const deck = u => ravine.ground + Math.sin(u * Math.PI) * load * 46;
      const planks = 14;
      for (let i = 0; i < planks; i++) {
        const u = (i + 0.5) / planks;
        let x = lerp(ravine.left - 4, ravine.right + 4, u);
        let y = deck(u);
        let angle = 0;
        if (broken) {
          const left = u < 0.5;
          const swing = settle(since, 5) * 1.35;
          const length = (left ? u : 1 - u) * (ravine.right - ravine.left);
          x = left ? ravine.left + Math.cos(swing) * length : ravine.right - Math.cos(swing) * length;
          y = ravine.ground + Math.sin(swing) * length;
          angle = left ? swing : -swing;
        }
        c.save();
        c.translate(x, y);
        c.rotate(angle);
        c.fillStyle = broken && since < 1.6 ? 'rgb(255,80,125)' : gray(215);
        c.fillRect(-4, -3, 8, 7);
        c.restore();
      }
      for (const x of [ravine.left - 4, ravine.right + 4]) ink.line(c, [[x, ravine.ground + 2], [x, ravine.ground - 56]], gray(235), 5);
      if (!broken) ink.line(c, Array.from({ length: 15 }, (_, i) => [lerp(ravine.left - 4, ravine.right + 4, i / 14), ravine.ground - 50 + Math.sin(i / 14 * Math.PI) * (16 + load * 46)]), gray(170), 2.6);

      const gateDown = name === 'hit' ? 0 : mob ? move(t, 0.1, 0.5) : move(t, 0.5, 0.8);
      const standing = 1 - gateDown * 0.94;
      for (const [x, y] of [[150, 286], [168, 306], [186, 326]]) ink.line(c, [[x, y], [x + gateDown * 34, y - 66 * standing]], gray(240), 6);
      for (const height of [54, 30]) ink.line(c, [[146 + gateDown * 26, 282 - height * standing], [190 + gateDown * 26, 330 - height * standing]], gray(190), 5);

      if (mob) {
        for (const animal of animals) {
          const left = animal.arrive - (t - 0.2);
          const x = animal.rest - Math.max(0, left) * animal.speed;
          if (x < -40) continue;
          const running = left > 0;
          let y = 262 + animal.depth * 128;
          let angle = 0;
          if (animal.first) {
            const u = clamp((x - ravine.left) / (ravine.right - ravine.left));
            y = deck(u) - 2;
            if (broken) {
              y += 420 * since * since;
              angle = since * 2.4;
            }
            if (y > 440) continue;
          }
          const sprite = spriteOf(t * 17 + animal.phase, running, 60 + animal.depth * 195);
          c.save();
          c.translate(x, y);
          c.rotate(angle);
          c.drawImage(sprite, -56 * animal.size, -68 * animal.size, 120 * animal.size, 76 * animal.size);
          c.restore();
        }
        for (let i = 0; i < 80; i++) {
          const age = (t * 0.7 + dust[i]) % 1;
          const haze = seg(t, 0.9, 1.8) * (1 - seg(t, 3.6, 5.4));
          c.globalAlpha = 0.13 * Math.sin(age * Math.PI) * haze;
          ink.ellipse(c, dust[i + 80] * 390 - age * 40, 380 - dust[i + 160] * 110 - age * 46, 14 + age * 24, 8 + age * 13, gray(230));
        }
        c.globalAlpha = 1;
      } else {
        const u = clamp((runner.x - ravine.left) / (ravine.right - ravine.left));
        const onBridge = u > 0 && u < 1;
        const base = lerp(ravine.ground + 20, ravine.ground - 2, move(runner.x, 330, ravine.left));
        drawBull(c, runner.x, onBridge ? deck(u) - 2 : base, 1.6, t * 17, runner.running, 255, 0, runner.facing);
      }

      return {
        over(s) {
          const queries = mob ? Math.round(400 * seg(t, 1.9, snap)) : name === 'miss' && t > 1.9 ? 1 : 0;
          const limit = { hit: 18, miss: 140, stampede: 920 }[name];
          const clock = Math.round(limit * (mob ? seg(t, 0.6, 4.4) : name === 'hit' ? seg(t, 0.2, 1) : seg(t, 0.2, 3)));
          ink.label(s, `${queries}`, 24, 62, { size: 44 });
          ink.label(s, queries === 1 ? 'query on the index' : 'queries on the index', 24, 84, { color: '#9e9e9e' });
          ink.label(s, `${clock} ms`, 24, 124, { size: 22, color: clock > 250 ? '#ff8fb1' : '#edece7' });
          const scale = 200 / 920;
          s.fillStyle = '#333';
          s.fillRect(24, 134, 200, 5);
          s.fillStyle = '#edece7';
          s.fillRect(24, 134, Math.min(clock, 250) * scale, 5);
          s.fillStyle = '#dc1f3a';
          if (clock > 250) s.fillRect(24 + 250 * scale, 134, (clock - 250) * scale, 5);
          s.fillRect(24 + 250 * scale, 129, 2, 15);
          ink.label(s, '250 budget', 24 + 250 * scale, 160, { color: '#9e9e9e', size: 13 });
          ink.label(s, 'search index', 474, 212, { align: 'center', color: broken ? '#ff8fb1' : '#9e9e9e' });
          if (gateDown < 0.5) ink.label(s, 'CDN', 168, 206, { align: 'center', color: '#9e9e9e' });
        },
      };
    },
  };
});
