sceneArt.define(({ gray, ink, lerp, move, randoms, ring, seg }) => {
  const glass = { x: 190, y: 74, w: 230, h: 226 };
  const full = 56;
  const heightOf = lag => lag / full * glass.h;
  const drift = randoms(9, 90);

  function lagAt(t, name) {
    if (name === 'normal') return 1.2;
    if (name === 'poison') return 1.2 + 0.3 * (move(t, 1.4, 2) - move(t, 5.6, 6.2));
    return lerp(1.2, 48, seg(t, 0.8, 3.8)) - 46.8 * move(t, 4.4, 6.8);
  }

  function poisonAt(t) {
    const drop = seg(t, 0.4, 1.2);
    if (drop < 1) return [305, lerp(54, 306, drop * drop)];
    const tries = [1.2, 2, 3.5];
    for (let i = 2; i >= 0; i--) {
      if (t < tries[i]) continue;
      if (i === 2 && t > 3.75) break;
      const length = [0.8, 1.5, 0.25][i];
      const hop = seg(t, tries[i], tries[i] + length);
      return [305, 306 - Math.sin(hop * Math.PI) * [46, 78, 8][i]];
    }
    const slide = move(t, 3.75, 4.6);
    const land = seg(t, 4.6, 4.9);
    return [lerp(305, 534, slide), lerp(306, 262, slide) - Math.sin(slide * Math.PI) * 54 + land * land * 86];
  }

  return {
    name: 'tank',
    step: 2.6,
    cases: { backpressure: 'Backpressure', poison: 'Poison message', normal: 'Normal flow' },
    end: name => ({ normal: 4, backpressure: 7.6, poison: 7.2 })[name],
    beats: name => ({
      normal: [[0, 'Events pour in and drain out at the same rate. Lag sits at 1.2 k.']],
      backpressure: [[0, 'Events pour in and drain out at the same rate.'], [0.8, 'The warehouse throttles. The valve shuts, and lag climbs.'], [2.7, 'Lag passes 30 k. The team channel gets a warning.'], [4.4, 'The valve opens at 48 k. Everything held comes out.'], [6.9, 'Lag is back at 1.2 k. Late, but nothing was lost.']],
      poison: [[0, 'One event has a schema nobody can read.'], [1.2, 'It is rejected. Try again after 1 s, then after 2 s.'], [3.5, 'Third rejection. It goes to the dead-letter jar.'], [4.9, 'On-call is paged. The rest flows on.'], [6.2, 'The jar stays shut until a person opens it.']],
    })[name],
    draw(c, t, name) {
      const lag = lagAt(t, name);
      const open = name === 'backpressure' ? 1 - move(t, 0.6, 0.8) + move(t, 4.3, 4.5) : 1;
      const flood = name === 'backpressure' && t > 4.4 ? 1 - move(t, 6.4, 6.9) : 0;
      const surface = glass.y + glass.h - heightOf(lag) - 5;

      c.fillStyle = ink.down(c, 8, 50, 220, 90);
      c.fillRect(290, 8, 30, 40);
      c.fillRect(282, 42, 46, 10);
      const stir = seg(lag, 3, 20);
      const pour = 9 + Math.sin(t * 21) * 1.4;
      ink.shape(c, [[305 - pour, 52], [305 + pour, 52], [305 + pour * 0.7, surface], [305 - pour * 0.7, surface]], gray(215));

      const wet = name === 'backpressure' ? seg(t, 4.4, 4.6) : 0;
      if (wet) {
        const tide = glass.y + glass.h - heightOf(48) - 5;
        c.fillStyle = gray(52 * wet);
        c.fillRect(glass.x, tide, glass.w, surface - tide);
        for (let i = 0; i < 18; i++) {
          const top = tide + drift[i] * 40;
          const drip = Math.min(surface - top, 14 + drift[i + 30] * 70);
          if (drip > 0) ink.line(c, [[glass.x + 8 + i * 12.6, top], [glass.x + 8 + i * 12.6, top + drip]], gray(130 * wet), 3);
        }
      }

      c.beginPath();
      c.moveTo(glass.x, glass.y + glass.h);
      for (let x = 0; x <= glass.w; x += 5) {
        const wave = Math.sin(x * 0.06 + t * 5) * 3.4 + Math.sin(x * 0.13 - t * 7) * 1.8;
        const splash = 9 * Math.exp(-(((x - 115) / 22) ** 2)) * Math.sin(t * 19);
        c.lineTo(glass.x + x, surface + (wave + splash) * stir);
      }
      c.lineTo(glass.x + glass.w, glass.y + glass.h);
      c.closePath();
      c.fillStyle = ink.down(c, surface - 4, glass.y + glass.h + 1, 245, 150, 85);
      c.fill();
      for (let i = 0; i < 30; i++) {
        const y = glass.y + glass.h - ((t * 26 * (0.5 + drift[i]) + drift[i + 30] * 300) % 226);
        if (y > surface + 12) ink.ellipse(c, glass.x + 12 + drift[i + 60] * (glass.w - 24), y, 2 + drift[i] * 4, 2 + drift[i] * 4, gray(35));
      }

      ink.line(c, [[glass.x - 5, glass.y - 14], [glass.x - 5, glass.y + glass.h + 4], [290, glass.y + glass.h + 4]], gray(200), 5);
      ink.line(c, [[320, glass.y + glass.h + 4], [glass.x + glass.w + 5, glass.y + glass.h + 4], [glass.x + glass.w + 5, glass.y - 14]], gray(130), 5);
      c.fillStyle = ink.down(c, 304, 336, 190, 90);
      c.fillRect(286, 304, 38, 30);
      c.save();
      c.translate(305, 319);
      c.rotate(open * Math.PI / 2);
      ink.line(c, [[-26, 0], [26, 0]], gray(255), 7);
      c.restore();
      const out = open * (6 + flood * 7);
      if (open > 0.05) ink.shape(c, [[305 - out, 334], [305 + out, 334], [305 + out * 1.3, 378], [305 - out * 1.3, 378]], gray(215));
      ink.shape(c, [[200, 366], [410, 366], [394, 392], [216, 392]], ink.down(c, 366, 392, 170, 60));

      const parked = name === 'poison';
      ink.line(c, [[496, 288], [496, 372], [572, 372], [572, 288]], gray(parked ? 215 : 80), 4);
      const lid = parked ? move(t, 5, 5.4) : 1;
      c.fillStyle = gray(parked ? 235 : 90);
      c.fillRect(490, 278 - (1 - lid) * 60, 88, 10);

      const alarm = parked ? t - 4.9 : name === 'backpressure' ? t - 2.7 : -1;
      const swing = alarm > 0 ? ring(alarm, 17, 1.3) * 0.5 : 0;
      const lively = alarm > 0 && alarm < 3;
      c.save();
      c.translate(534, 70);
      c.rotate(swing);
      const bell = lively ? 255 : 110;
      c.fillStyle = ink.lit(c, -10, 24, 62, bell, bell * 0.3);
      c.beginPath();
      c.moveTo(-34, 62);
      c.quadraticCurveTo(-24, 50, -22, 28);
      c.quadraticCurveTo(-18, 2, 0, 0);
      c.quadraticCurveTo(18, 2, 22, 28);
      c.quadraticCurveTo(24, 50, 34, 62);
      c.fill();
      ink.ellipse(c, -swing * 22, 68, 7, 7, gray(bell * 0.8));
      c.restore();

      if (parked) {
        const [px, py] = poisonAt(t);
        const squash = 1 + 0.18 * Math.sin(t * 16) * (1 - seg(t, 5, 6.4));
        ink.ellipse(c, px, py, 15 * squash, 15 / squash, 'rgb(255,70,120)');
        ink.ellipse(c, px - 5, py - 5, 4, 4, '#000');
        ink.ellipse(c, px + 5, py - 5, 4, 4, '#000');
      }

      return {
        over(s) {
          const line = glass.y + glass.h - heightOf(30);
          s.setLineDash([5, 5]);
          ink.line(s, [[glass.x - 5, line], [glass.x + glass.w + 6, line]], '#dc1f3a', 1.8);
          s.setLineDash([]);
          ink.label(s, 'warn 30 k', glass.x + glass.w + 14, line + 5, { color: '#9e9e9e' });
          ink.label(s, `${lag.toFixed(1)} k`, glass.x - 30, Math.min(surface + 5, 306), { align: 'right', size: 19 });
          if (wet) {
            s.globalAlpha = seg(t, 5.6, 6);
            ink.label(s, 'peak 48 k', glass.x - 30, glass.y + glass.h - heightOf(48) + 5, { align: 'right', color: '#9e9e9e' });
            s.globalAlpha = 1;
          }
          ink.label(s, 'topic', 334, 32, { color: '#9e9e9e' });
          ink.label(s, 'warehouse', 188, 386, { align: 'right', color: '#9e9e9e' });
          ink.label(s, 'dead letters', 534, 393, { align: 'center', color: parked ? '#edece7' : '#6a6a6a' });
          ink.label(s, name === 'backpressure' ? 'team channel' : 'on-call', 534, 164, { align: 'center', color: lively ? '#edece7' : '#6a6a6a' });
          if (parked && t > 1.2) {
            const tries = t > 3.5 ? 3 : t > 2 ? 2 : 1;
            for (let i = 0; i < tries; i++) ink.line(s, [[436 + i * 11, 326], [433 + i * 11, 346]], '#ff8fb1', 3);
          }
        },
      };
    },
  };
});
