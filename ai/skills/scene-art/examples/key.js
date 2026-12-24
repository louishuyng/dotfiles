sceneArt.define(({ TAU, ink, lerp, move, randoms, ring, seg, settle }) => {
  const cutA = [20, 34, 14, 30, 22];
  const cutB = [32, 16, 30, 18, 34];
  const chips = randoms(42, 1200);
  const bow = { x: 170, y: 128 };
  const card = { x: 236, y: 268, w: 240, h: 104 };
  const string = u => {
    const from = [bow.x, bow.y + 26];
    const by = [150, 330];
    const to = [card.x + 18, card.y + 52];
    return [0, 1].map(k => (1 - u) ** 2 * from[k] + 2 * u * (1 - u) * by[k] + u * u * to[k]);
  };

  function drawKey(c, x, flip, teeth, light) {
    c.save();
    c.translate(x, 0);
    c.translate(0, bow.y);
    c.scale(1, Math.abs(flip) < 0.06 ? 0.06 : flip);
    const metal = ink.down(c, -60, 60, 255 * light, 190 * light, 60 * light);
    ink.ellipse(c, bow.x, 0, 62, 62, metal);
    ink.ellipse(c, bow.x, 0, 34, 34, '#000');
    c.fillStyle = ink.down(c, -14, 14, 250 * light, 200 * light, 70 * light);
    c.fillRect(bow.x + 58, -13, 324, 26);
    c.fillStyle = ink.down(c, -22, 22, 250 * light, 190 * light, 60 * light);
    c.fillRect(bow.x + 74, -21, 12, 42);
    teeth.forEach((depth, i) => {
      c.fillStyle = ink.down(c, 10, 52, 190 * light, 80 * light);
      c.fillRect(bow.x + 262 + i * 23, 8, 18, depth);
    });
    c.restore();
  }

  function traceLostKey(c) {
    const x = bow.x + 34;
    const shaft = x + 60;
    const tip = x + 382;
    const outline = [[shaft, bow.y - 13], [tip, bow.y - 13], [tip, bow.y + 13]];
    for (let i = cutA.length - 1; i >= 0; i--) {
      const left = x + 262 + i * 23;
      const bottom = bow.y + 8 + cutA[i];
      outline.push([left + 18, bow.y + 13], [left + 18, bottom], [left, bottom], [left, bow.y + 13]);
    }
    outline.push([shaft, bow.y + 13]);
    c.beginPath();
    c.arc(x, bow.y, 62, 0.21, TAU - 0.21);
    c.moveTo(x + 34, bow.y);
    c.arc(x, bow.y, 34, 0, TAU);
    c.moveTo(...outline[0]);
    for (const point of outline) c.lineTo(...point);
    c.stroke();
  }

  function drawCard(c, amount) {
    if (!amount) return;
    c.fillStyle = ink.down(c, card.y, card.y + card.h, 205, 120);
    c.beginPath();
    c.roundRect(card.x, card.y, card.w * amount, card.h, 6);
    c.fill();
    ink.ellipse(c, card.x + 18, card.y + 52, 8, 8, '#000');
    c.fillStyle = '#000';
    c.fillRect(card.x + 38, card.y + 16, Math.max(0, card.w * amount - 54), card.h - 32);
  }

  return {
    name: 'key',
    step: 2.6,
    cases: { revoked: 'Revoked', login: 'Fresh login', refresh: 'Silent refresh' },
    end: name => ({ login: 5, refresh: 4.2, revoked: 5.6 })[name],
    beats: name => ({
      login: [[0, 'The gateway trades the code for a token: a blank key.'], [1, 'The provider cuts it for this sign-in only.'], [2.7, 'The gateway writes one session row and ties it to the key.'], [4.2, 'Signed in after 420 ms. One key, one tag.']],
      refresh: [[0, 'The access token has expired. The key is worn out.'], [1, 'It turns once and comes back with a new cut.'], [2.6, 'The tag never moved. 180 ms, and the user saw nothing.']],
      revoked: [[0, 'The gateway tries the key once more.'], [0.8, 'The provider answers invalid_grant. The key cracks.'], [2.7, 'The string carries it to the session row.'], [4.6, 'Nothing is left to clean up: 0 rows. The user signs in again.']],
    })[name],
    draw(c, t, name) {
      const login = name === 'login';
      const revoked = name === 'revoked';
      let teeth = cutA;
      let flip = 1;
      let light = 1;
      let x = 0;
      if (login) {
        x = (1 - settle(t, 6)) * 420;
        teeth = cutA.map((depth, i) => lerp(46, depth, seg(t, 1.1 + i * 0.28, 1.25 + i * 0.28)));
      } else if (name === 'refresh') {
        light = lerp(1, 0.42, move(t, 0.2, 0.9)) + 0.58 * move(t, 1.7, 2.3);
        const turn = settle(t - 1, 4.2) * TAU;
        flip = Math.cos(turn);
        teeth = turn > Math.PI ? cutB : cutA;
      } else {
        x = move(t, 0.1, 0.6) * 34 - Math.max(0, ring(t - 0.75, 38, 6)) * 9;
      }
      drawKey(c, x, flip, teeth, light);
      const written = login ? move(t, 2.8, 3.6) : 1;
      drawCard(c, written);

      const keyFront = lerp(660, 60, seg(t, 1.1, 2.9));
      const cardFront = lerp(card.x - 20, card.x + card.w + 60, seg(t, 3.7, 4.8));
      return {
        erode: revoked && t > 0.8 ? (px, py, grit) => {
          if (py < 210) {
            if (px > keyFront + (grit - 1) * 220) return 1;
            const vein = Math.abs(px - 420 - Math.sin(py * 0.11) * 14) < 4 + seg(t, 0.8, 1.2) * 5;
            return px > keyFront - 34 + (grit - 1) * 160 || vein ? 0.5 : 0;
          }
          if (t < 3.7) return 0;
          const edge = cardFront + (grit - 1) * 200;
          return px < edge - 30 ? 1 : px < edge ? 0.5 : 0;
        } : null,
        over(s) {
          const tied = login ? move(t, 3.5, 4.2) : 1;
          const burnt = revoked ? seg(t, 2.8, 3.8) : 0;
          if (tied > burnt) {
            const points = [];
            for (let i = 0; i <= 40; i++) points.push(string(lerp(burnt, tied, i / 40)));
            ink.line(s, points, '#edece7', 2);
          }
          if (burnt > 0 && burnt < 1) {
            const [sx, sy] = string(burnt);
            for (let i = 0; i < 14; i++) {
              const angle = chips[i] * TAU + t * 9;
              const reach = 4 + chips[i + 20] * 13;
              s.fillStyle = i % 3 ? '#dc1f3a' : '#ff8fb1';
              s.fillRect(sx + Math.cos(angle) * reach, sy + Math.sin(angle) * reach, 3, 3);
            }
          }
          if (login) {
            for (let i = 0; i < 60; i++) {
              const age = t - 1.1 - (i % 5) * 0.28 - chips[i] * 0.12;
              if (age < 0 || age > 0.8) continue;
              s.fillStyle = '#edece7';
              s.fillRect(441 + (i % 5) * 23 + (chips[i + 60] - 0.5) * 90 * age, 166 + (chips[i + 120] - 0.9) * 70 * age + 260 * age * age, 2.4, 2.4);
            }
          }
          if (revoked) {
            for (let i = 0; i < 380; i++) {
              const fromCard = i % 3 === 0;
              const px = fromCard ? card.x + chips[i] * card.w : 110 + chips[i] * 440;
              const release = fromCard ? 3.7 + (px - card.x) / card.w : 1.1 + (660 - px) / 600 * 1.8;
              const age = t - release - chips[i + 400] * 0.25;
              if (age < 0) continue;
              const start = fromCard ? card.y + chips[i + 800] * card.h : bow.y - 12 + chips[i + 800] * 26;
              const py = Math.min(start + 170 * age * age, 392 - chips[i + 400] * 5);
              s.fillStyle = age < 0.35 ? '#ff8fb1' : '#77756f';
              s.fillRect(px + (chips[i + 401] - 0.5) * 30 * Math.min(age, 1.4), py, 2.2, 2.2);
            }
          }
          const cardThere = revoked ? 1 - seg(t, 3.7, 4) : seg(written, 0.7, 1);
          if (cardThere) {
            s.globalAlpha = cardThere;
            ink.label(s, 'session row', card.x + 52, card.y + 48, { size: 17 });
            ink.label(s, 'one per sign-in', card.x + 52, card.y + 71, { color: '#9e9e9e' });
            s.globalAlpha = 1;
          }
          const gone = revoked ? seg(t, 4.7, 5.2) : 0;
          if (gone) {
            s.globalAlpha = gone;
            s.setLineDash([4, 6]);
            s.strokeStyle = '#6a6a6a';
            s.lineWidth = 1.5;
            s.strokeRect(card.x, card.y, card.w, card.h);
            traceLostKey(s);
            s.setLineDash([]);
            ink.label(s, 'invalid_grant', 292, 100, { color: '#ff8fb1' });
            ink.label(s, '0 rows left', card.x + card.w / 2, card.y + 58, { align: 'center', size: 18 });
            s.globalAlpha = 1;
          }
          if (!revoked || t < 1.4) ink.label(s, 'refresh token', 292, 100, { color: '#9e9e9e' });
        },
      };
    },
  };
});
