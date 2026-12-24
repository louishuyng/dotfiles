sceneArt.define(({ clamp, ease, gray, ink, lerp, move, randoms, ring, seg }) => {
  const cage = { x: 330, top: 76, floor: 276, half: 78 };
  const buildEnd = { hit: 1, miss: 4, rollback: 1 };
  const minutes = { hit: 3.2, miss: 11.6, rollback: 3.2 };
  const fumes = randoms(77, 120);

  function drawBird(c, x, y, angle, song, dead) {
    c.save();
    c.translate(x, y);
    c.rotate(angle);
    ink.shape(c, [[-14, 18], [-60, 66], [-47, 76], [8, 38]], gray(120));
    ink.line(c, dead ? [[22, 20], [46, 27], [51, 21]] : [[-4, 36], [-3, 54]], gray(200), 3);
    ink.line(c, dead ? [[24, 8], [49, 10], [53, 3]] : [[10, 36], [11, 54]], gray(200), 3);
    ink.ellipse(c, 0, 0, 32, 45, ink.lit(c, 12, -22, 66, 255, 70), 0.42);
    ink.ellipse(c, 19, -46, 24, 23, ink.lit(c, 22, -56, 36, 255, 130));
    ink.ellipse(c, -11, 6, 19, 36, '#000', 0.5);
    ink.ellipse(c, -13, 5, 16, 33, ink.lit(c, -4, -18, 58, 215, 40), 0.5);
    ink.line(c, [[-20, 14], [-28, 34]], '#000', 2.6);
    ink.line(c, [[-11, 18], [-18, 38]], '#000', 2.6);
    const open = song * 6;
    ink.shape(c, [[40, -50], [62, -46 - open], [41, -44]], gray(235));
    ink.shape(c, [[40, -44], [57, -42 + open], [38, -38]], gray(150));
    if (dead) {
      ink.line(c, [[23, -54], [31, -46]], '#000', 3.4);
      ink.line(c, [[31, -54], [23, -46]], '#000', 3.4);
    } else {
      ink.ellipse(c, 27, -51, 4.4, 4.4, '#000');
    }
    c.restore();
  }

  function drawCrate(c, x, y, layers, bad) {
    for (let i = 0; i < 4; i++) {
      const amount = clamp(layers - i);
      if (!amount) continue;
      const top = y - 13 * (i + 1) - (1 - ease(amount)) * 60;
      c.fillStyle = bad ? `rgb(${230 - i * 26},${90 - i * 10},${120 - i * 12})` : gray(230 - i * 34);
      c.fillRect(x - 34, top, 68, 10.5);
    }
  }

  function times(name) {
    const built = buildEnd[name];
    return { built, under: built + 0.9, verdict: built + 2, end: built + 4.2 };
  }

  return {
    name: 'canary',
    step: 2.5,
    cases: { rollback: 'Canary fails', hit: 'Cache hit', miss: 'Cache miss' },
    end: name => times(name).end,
    beats(name) {
      const { built, under, verdict } = times(name);
      if (name === 'rollback') return [[0, 'Four cached layers drop into place. The build takes 3.2 minutes.'], [under, 'The new image goes under the cage. It takes 5% of traffic.'], [verdict - 0.3, 'Errors pass 2%. The canary falls, and the shutter drops.'], [verdict + 1, 'The image is sent back after 9 minutes. Production never ran it.']];
      const opening = name === 'hit' ? 'Four cached layers drop into place. The build takes 3.2 minutes.' : 'No layer matches, so each one is built from scratch. 11.6 minutes, past the 8 minute budget.';
      return [[0, opening], [under, 'The new image goes under the cage. It takes 5% of traffic.'], [verdict - 0.2, 'The canary keeps singing for 10 minutes.'], [verdict + 1, `Production gets the new image, ${name === 'hit' ? '14.0' : '22.4'} minutes after the push.`]];
    },
    draw(c, t, name) {
      const { built, under, verdict } = times(name);
      const bad = name === 'rollback';
      const layers = name === 'miss' ? t / built * 4 : clamp(t / built) * 5.5 - 0.5;
      const arriving = move(t, built, under);
      const leaving = move(t, verdict + 0.9, verdict + 1.9);
      const crateX = lerp(70, cage.x, arriving) + leaving * (bad ? -260 : 234);

      ink.line(c, [[24, 365], [616, 365]], gray(90), 4);
      for (let i = 0; i < 24; i++) ink.ellipse(c, 34 + i * 25, 373, 3, 3, gray(80));

      const promoted = bad ? 0 : move(t, verdict + 1.7, verdict + 2.2);
      for (let i = 0; i < 9; i++) {
        const lit = promoted * 9 > 8 - i;
        c.fillStyle = gray(lit ? 220 : 70);
        c.fillRect(518, 96 + i * 24, 96, 17);
        ink.ellipse(c, 602, 104 + i * 24, 3.4, 3.4, lit ? '#000' : gray(230));
      }

      const spent = clamp(t / built) * minutes[name];
      c.fillStyle = gray(210);
      c.fillRect(14, 360 - Math.min(spent, 8) * 12, 13, Math.min(spent, 8) * 12);
      if (spent > 8) {
        c.fillStyle = 'rgb(255,80,125)';
        c.fillRect(14, 360 - spent * 12, 13, (spent - 8) * 12);
      }

      ink.line(c, [[cage.x, 58], [cage.x, cage.top]], gray(150), 3);
      ink.ellipse(c, cage.x, cage.floor + 4, cage.half + 6, 9, ink.down(c, cage.floor - 5, cage.floor + 13, 180, 60));
      const spread = [-1, -0.62, 0.62, 1];
      ink.line(c, [[cage.x - 50, 238], [cage.x + 50, 238]], gray(150), 4);

      const fall = bad ? seg(t, verdict - 0.25, verdict + 0.2) : 0;
      const sway = bad ? Math.sin(t * 13) * 0.16 * seg(t, under + 0.3, verdict - 0.3) * (1 - fall) : 0;
      const singing = bad ? 0 : seg(t, under, under + 0.2) * (1 - seg(t, verdict + 0.7, verdict + 0.9));
      const song = singing * Math.max(0, Math.sin(t * 17));
      const breath = Math.sin(t * 2.6) * 1.4 * (1 - fall);
      const bounce = Math.abs(ring(t - verdict - 0.2, 15, 7)) * 10;
      drawBird(c, cage.x - 2, lerp(186 + breath, 243, fall * fall) - bounce, sway - ease(fall) * 1.68, song, fall > 0.5);

      for (const side of spread) {
        const points = [];
        for (let k = 0; k <= 12; k++) {
          const angle = k / 12 * Math.PI / 2;
          points.push([cage.x + side * cage.half * Math.sin(angle), cage.top + 66 * (1 - Math.cos(angle))]);
        }
        points.push([cage.x + side * cage.half, cage.floor]);
        ink.line(c, points, gray(Math.abs(side) === 1 ? 190 : 105), 2.6);
      }
      ink.line(c, [[cage.x - cage.half, 142], [cage.x + cage.half, 142]], gray(95), 2.6);

      drawCrate(c, crateX, 360, layers, bad && t > under);
      if (bad) {
        for (let i = 0; i < 40; i++) {
          const start = under + fumes[i] * 1.2;
          const age = seg(t, start, start + 1.3);
          if (age <= 0 || age >= 1) continue;
          const x = cage.x + (fumes[i + 40] - 0.5) * 90 + Math.sin(age * 6 + i) * 8;
          const strength = Math.sin(age * Math.PI);
          c.globalAlpha = 0.5 * strength;
          ink.ellipse(c, x, 312 - age * 150, 9 + age * 13, 7 + age * 10, 'rgb(230,80,115)');
        }
        c.globalAlpha = 1;
        const shut = move(t, verdict + 0.1, verdict + 0.35);
        if (shut) {
          for (let i = 0; i < 12; i++) {
            const y = 78 + i * 24 * shut;
            c.fillStyle = gray(i % 2 ? 150 : 215);
            c.fillRect(452, y, 26, 21);
          }
        }
      }

      return {
        over(s) {
          for (let i = 0; i < 26; i++) {
            const travel = (t * 150 + i * 25) % 650;
            const viaCage = i === 12 && t > under && !(bad && t > verdict);
            s.fillStyle = viaCage ? '#ff8fb1' : '#edece7';
            if (viaCage && travel > cage.x) {
              s.fillRect(cage.x - 3, 40 + Math.min(travel - cage.x, 34), 6, 6);
            } else if (travel < 566) {
              s.fillRect(travel, 37, 5, 5);
            } else {
              s.fillRect(564, 37 + Math.min(travel - 566, 48), 5, 5);
            }
          }
          ink.label(s, 'requests', 14, 24, { color: '#9e9e9e' });
          ink.label(s, 'production', 566, 393, { align: 'center' });
          if (t > under) ink.label(s, bad && t > verdict ? '0%' : '5%', cage.x + 14, 66, { color: '#ff8fb1' });
          ink.line(s, [[10, 264], [31, 264]], '#dc1f3a', 2);
          s.globalAlpha = seg(t, built, built + 0.3);
          ink.label(s, '8 min budget', 38, 269, { color: '#9e9e9e' });
          s.globalAlpha = 1;
          const minute = spent.toFixed(1);
          ink.label(s, `${minute} min`, 36, 392, { color: name === 'miss' && minute > 8 ? '#ff8fb1' : '#edece7' });
          for (let i = 0; i < 3 && singing; i++) {
            const age = (t * 0.9 + i / 3) % 1;
            s.globalAlpha = Math.sin(age * Math.PI) * singing;
            const x = cage.x + 66 + age * 34 + Math.sin(age * 9) * 4;
            const y = 134 - age * 44;
            ink.ellipse(s, x, y, 4.4, 3.2, '#edece7', -0.4);
            ink.line(s, [[x + 4, y], [x + 4, y - 15], [x + 10, y - 11]], '#edece7', 1.6);
            s.globalAlpha = 1;
          }
        },
      };
    },
  };
});
