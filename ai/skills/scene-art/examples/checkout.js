sceneArt.define(({ TAU, clamp, gray, ink, lerp, move, randoms, ring, seg }) => {
  const deck = 252;
  const surface = 276;
  const home = 190;
  const bucketHome = 142;
  const bucketDrop = 56;
  const holder = [252, deck - 6];
  const rodLength = 195;
  const float = { x: 470, y: surface - 3 };
  const splashAt = 0.95;
  const timeout = 3.8;
  const planted = 4.6;
  const unhooked = 2;
  const landed = 2.4;
  const retries = [5.4, 6.1, 7.2];
  const rad = degrees => degrees * TAU / 360;
  const chance = randoms(31, 120);

  const tone = (light, pink) => `rgb(${Math.round(light)},${Math.round(light * (1 - 0.68 * pink))},${Math.round(light * (1 - 0.5 * pink))})`;
  const mix = (a, b, u) => [lerp(a[0], b[0], u), lerp(a[1], b[1], u)];
  const after = (t, start, omega, decay) => t > start ? ring(t - start, omega, decay) : 0;

  function joint(from, to, bone, side) {
    const dx = to[0] - from[0];
    const dy = to[1] - from[1];
    const reach = Math.max(1, Math.hypot(dx, dy));
    const rise = Math.sqrt(Math.max(0, bone * bone - reach * reach / 4)) * side;
    return [from[0] + dx / 2 - dy / reach * rise, from[1] + dy / 2 + dx / reach * rise];
  }

  function limb(c, points, light, width) {
    ink.line(c, points, '#000', width + 6);
    ink.line(c, points, gray(light), width);
  }

  function foot(distance, offset, stride) {
    const phase = (((distance / 84 + offset) % 1) + 1) % 1;
    if (phase < 0.5) return [(21 - phase * 84) * stride, 0];
    const u = (phase - 0.5) * 2;
    return [lerp(-21, 21, u) * stride, -Math.sin(u * Math.PI) * 13 * stride];
  }

  function drawLeg(c, hip, step, light) {
    const ankle = [step[0] + hip[0] * 0.8, step[1] - 9];
    limb(c, [hip, joint(hip, ankle, 34, -1), ankle], light * 0.7, 13);
    c.beginPath();
    c.moveTo(ankle[0] - 9, ankle[1] - 20);
    c.lineTo(ankle[0] + 8, ankle[1] - 20);
    c.lineTo(ankle[0] + 9, ankle[1] - 2);
    c.quadraticCurveTo(ankle[0] + 23, ankle[1], ankle[0] + 22, ankle[1] + 9);
    c.lineTo(ankle[0] - 9, ankle[1] + 9);
    c.closePath();
    c.fillStyle = gray(light);
    c.fill();
  }

  function drawAngler(c, pose) {
    const { x, lean, nod, distance, stride } = pose;
    const facing = Math.sign(pose.facing || 1) * Math.max(0.45, Math.abs(pose.facing));
    const local = hand => [(hand[0] - x) / facing, hand[1] - deck];
    const hip = [0, -70 - Math.abs(Math.sin(distance / 84 * TAU)) * 3 * stride];
    const shoulder = [hip[0] + Math.sin(lean) * 46 + 2, hip[1] - Math.cos(lean) * 46];
    const near = local(pose.near);
    const far = local(pose.far);
    c.save();
    c.translate(x, deck);
    c.scale(facing, 1);
    limb(c, [[shoulder[0] + 4, shoulder[1] + 2], joint(shoulder, far, 38, 1), far], 120, 12);
    ink.ellipse(c, far[0], far[1], 7, 7, gray(170));
    drawLeg(c, [5, hip[1]], foot(distance, 0.5, stride), 120);
    drawLeg(c, [-4, hip[1]], foot(distance, 0, stride), 190);

    c.save();
    c.translate(hip[0], hip[1]);
    c.rotate(lean);
    c.beginPath();
    c.moveTo(-8, -59);
    c.quadraticCurveTo(-23, -52, -22, -26);
    c.quadraticCurveTo(-23, 2, -29, 27);
    c.quadraticCurveTo(-2, 36, 25, 26);
    c.quadraticCurveTo(18, -4, 19, -30);
    c.quadraticCurveTo(19, -52, 9, -59);
    c.closePath();
    c.strokeStyle = '#000';
    c.lineWidth = 6;
    c.stroke();
    c.fillStyle = ink.lit(c, 14, -44, 88, 250, 70);
    c.fill();
    ink.line(c, [[12, -52], [11, -20], [15, 26]], '#000', 2.4);
    for (const y of [-34, -14, 6]) ink.ellipse(c, 5, y, 2.4, 2.4, '#000');

    c.translate(3, -60);
    c.rotate(nod);
    c.beginPath();
    c.moveTo(-9, 2);
    c.lineTo(-11, -20);
    c.lineTo(13, -21);
    c.lineTo(20, -10);
    c.lineTo(13, -7);
    c.quadraticCurveTo(13, 4, 3, 5);
    c.closePath();
    c.lineWidth = 5;
    c.stroke();
    c.fillStyle = gray(215);
    c.fill();
    ink.ellipse(c, 9, -14, 2, 2.4, '#000');
    c.beginPath();
    c.moveTo(-30, -8);
    c.quadraticCurveTo(-18, -20, -14, -24);
    c.quadraticCurveTo(-12, -44, 2, -44);
    c.quadraticCurveTo(15, -43, 16, -25);
    c.quadraticCurveTo(22, -23, 29, -18);
    c.quadraticCurveTo(8, -17, -10, -14);
    c.quadraticCurveTo(-20, -8, -30, -8);
    c.closePath();
    c.stroke();
    c.fillStyle = ink.down(c, -44, -8, 255, 235, 120);
    c.fill();
    ink.line(c, [[-13, -26], [1, -29], [15, -27]], '#000', 2.4);
    c.restore();

    limb(c, [shoulder, joint(shoulder, near, 38, 1), near], 235, 14);
    ink.ellipse(c, near[0], near[1], 8, 8, gray(225));
    c.restore();
  }

  function rodPoints(rod) {
    return Array.from({ length: 19 }, (_, i) => {
      const u = i / 18;
      const along = rodLength * u;
      const droop = rod.bend * u * u;
      return [rod.butt[0] + Math.cos(rod.angle) * along + Math.sin(rod.angle) * droop, rod.butt[1] - Math.sin(rod.angle) * along + Math.cos(rod.angle) * droop];
    });
  }

  function drawRod(c, points, pink) {
    ink.line(c, points, '#000', 11);
    for (let i = 0; i < points.length - 1; i++) {
      ink.line(c, [points[i], points[i + 1]], tone(i < 4 ? 200 : 250, pink), lerp(7, 3, i / 18));
    }
    const reel = mix(points[3], points[4], 0.4);
    ink.ellipse(c, reel[0] + 5, reel[1] + 9, 10, 10, '#000');
    ink.ellipse(c, reel[0] + 5, reel[1] + 9, 7.5, 7.5, tone(220, pink));
    ink.ellipse(c, reel[0] + 5, reel[1] + 9, 2.6, 2.6, '#000');
  }

  function drawFish(c, mouth, angle, facing, wag, size) {
    c.save();
    c.translate(mouth[0], mouth[1]);
    c.rotate(angle);
    c.scale(size * facing, size);
    c.beginPath();
    c.moveTo(0, 0);
    c.quadraticCurveTo(22, -29, 56, -30);
    c.quadraticCurveTo(92, -24, 112, -7 + wag * 0.4);
    c.quadraticCurveTo(128, -16 + wag, 148, -31 + wag);
    c.quadraticCurveTo(136, wag, 148, 31 + wag);
    c.quadraticCurveTo(128, 16 + wag, 112, 7 + wag * 0.4);
    c.quadraticCurveTo(90, 26, 54, 27);
    c.quadraticCurveTo(20, 25, 4, 7);
    c.lineTo(12, 3);
    c.closePath();
    c.strokeStyle = '#000';
    c.lineWidth = 8;
    c.stroke();
    c.fillStyle = ink.down(c, -30, 30, 120, 255, 245, 110);
    c.fill();
    ink.shape(c, [[42, -31], [60, -46], [88, -36], [82, -25]], gray(170));
    ink.shape(c, [[62, 27], [76, 42], [86, 21]], gray(150));
    ink.line(c, [[36, -21], [43, -2], [36, 18]], '#000', 3);
    ink.line(c, [[52, 3], [68, 11 + wag * 0.2], [54, 13]], '#000', 2.6);
    for (const [x, y] of [[62, -12], [76, -8], [90, -4], [70, 0], [84, 5]]) ink.line(c, [[x, y - 4], [x + 4, y], [x, y + 4]], '#000', 1.8);
    ink.ellipse(c, 21, -7, 5.6, 5.6, '#000');
    ink.ellipse(c, 20, -8, 2, 2, gray(255));
    c.restore();
  }

  function drawBucket(c, pose, inside) {
    c.save();
    c.translate(pose.x, pose.y - bucketDrop);
    c.rotate(pose.angle);
    c.translate(0, bucketDrop);
    ink.shape(c, [[-29, -42], [29, -42], [22, 3], [-22, 3]], '#000');
    ink.line(c, Array.from({ length: 13 }, (_, i) => [-Math.cos(i / 12 * Math.PI) * 25, -40 - Math.sin(i / 12 * Math.PI) * 17]), tone(190, pose.pink), 3);
    ink.ellipse(c, 0, -40, 27, 8, tone(240, pose.pink));
    ink.ellipse(c, 0, -40, 22, 5, '#000');
    if (inside) inside();
    c.beginPath();
    c.moveTo(-26, -38);
    c.quadraticCurveTo(0, -26, 26, -38);
    c.lineTo(20, -1);
    c.quadraticCurveTo(0, 4, -20, -1);
    c.closePath();
    const metal = c.createLinearGradient(-26, 0, 26, 0);
    metal.addColorStop(0, tone(110, pose.pink));
    metal.addColorStop(0.35, tone(255, pose.pink));
    metal.addColorStop(1, tone(80, pose.pink));
    c.fillStyle = metal;
    c.fill();
    ink.line(c, [[-23, -20], [0, -15], [23, -20]], '#000', 2.4);
    c.restore();
  }

  function drawPlace(c) {
    c.fillStyle = ink.down(c, surface, 400, 92, 58, 40);
    c.fillRect(0, surface, 640, 400 - surface);
    ink.line(c, [[0, surface], [640, surface]], gray(190), 3);
    for (const x of [44, 156, 262]) {
      c.fillStyle = '#000';
      c.fillRect(x - 11, deck + 8, 22, 162);
      c.fillStyle = ink.down(c, deck, 400, 190, 110, 60);
      c.fillRect(x - 7, deck + 8, 14, 162);
    }
    c.fillStyle = '#000';
    c.fillRect(0, deck - 2, 292, 22);
    for (let i = 0; i < 8; i++) {
      c.fillStyle = gray(150 + chance[i] * 60);
      c.fillRect(i * 36 - 2, deck + 1, 33, 13);
    }
  }

  function drawSplash(c, t, start, x, size) {
    const age = t - start;
    if (age < 0 || age > 0.8) return;
    for (let i = 0; i < 14; i++) {
      const across = (chance[i + 20] - 0.5) * 130 * size;
      const up = (110 + chance[i + 50] * 130) * size;
      const y = surface - up * age + 420 * age * age;
      if (y < surface) ink.ellipse(c, x + across * age, y, 3.4, 3.4, gray(240));
    }
  }

  function castAngle(t) {
    return lerp(lerp(rad(22), rad(43), move(t, 0.1, 0.45)), rad(30), move(t, 0.47, 0.72)) - after(t, 0.72, 16, 5) * 0.1;
  }

  function walk(t, from, to, start, end) {
    const distance = (to - from) * move(t, start, end);
    const stride = clamp(Math.min(seg(t, start, start + 0.25), 1 - seg(t, end - 0.3, end)));
    return { x: from + distance, distance: Math.abs(distance), stride };
  }

  function heldRod(x, angle, bend) {
    return { butt: [x + 20, deck - 94], angle, bend };
  }

  function gripOn(rod, along) {
    return [rod.butt[0] + Math.cos(rod.angle) * along, rod.butt[1] - Math.sin(rod.angle) * along];
  }

  function timeoutPose(t) {
    const closer = walk(t, home, 218, timeout + 0.1, timeout + 0.5);
    const away = walk(t, 218, 58, planted + 0.35, 6.9);
    const leaving = t > planted + 0.2;
    const body = leaving ? away : closer;
    const plant = move(t, 4.15, planted);
    const free = move(t, planted + 0.05, planted + 0.35);
    const facing = lerp(1, -1, move(t, planted + 0.1, planted + 0.4));
    const nudge = retries.reduce((sum, start) => sum + Math.sin(seg(t, start, start + 0.36) * Math.PI), 0);
    const held = heldRod(body.x, castAngle(t), 10);
    const rod = {
      butt: mix(held.butt, holder, plant),
      angle: lerp(held.angle, rad(47), plant) + nudge * 0.1 + after(t, planted, 22, 5) * 0.03,
      bend: 14 + nudge * 12,
    };
    const hope = move(t, 1.7, 2.2) * (1 - move(t, 3.5, 3.8));
    const swing = Math.sin(body.distance / 84 * TAU) * 16 * body.stride;
    const side = leaving ? facing : 1;
    return {
      body: {
        ...body,
        facing,
        lean: hope * 0.16 + plant * (1 - free) * 0.42 + free * 0.07,
        nod: hope * 0.1 + free * 0.24,
        near: mix(gripOn(rod, 8), [body.x + (6 + swing) * side, deck - 48], free),
        far: mix(gripOn(rod, 52), [body.x + (6 - swing) * side, deck - 48], free),
      },
      rod,
      bucket: { x: bucketHome, y: deck, angle: 0, pink: move(t, planted, planted + 0.3) },
      pink: move(t, timeout, timeout + 0.3),
    };
  }

  function answeredPose(t, name) {
    const happy = name === 'happy';
    const turn = 2.65;
    const closer = walk(t, home, 172, turn + 0.05, turn + 0.4);
    const lift = turn + 0.55;
    const away = walk(t, 172, 96, lift + 0.15, lift + 1.45);
    const body = t > lift ? away : closer;
    const facing = lerp(1, -1, move(t, turn, turn + 0.3));
    const shoulderRod = move(t, turn, turn + 0.4);
    const pull = happy ? move(t, 1.5, 1.8) * (1 - move(t, 2.1, 2.5)) : move(t, 1.95, 2.25) * (1 - move(t, 2.3, 2.6));
    const strain = happy ? move(t, 1.25, 1.5) * (1 - move(t, 1.7, 2.1)) : 0;
    const held = heldRod(body.x, castAngle(t) + pull * rad(12), 10 + strain * 74);
    const rod = {
      butt: mix(held.butt, [body.x - 28, deck - 92], shoulderRod),
      angle: lerp(held.angle, rad(33), shoulderRod),
      bend: held.bend,
    };
    const rest = [bucketHome, deck - bucketDrop];
    const carry = [body.x - 43, deck - 72 - Math.abs(Math.sin(body.distance / 84 * TAU)) * 3 * body.stride];
    const reach = move(t, turn + 0.2, lift);
    const raise = move(t, lift, lift + 0.25);
    const hand = mix(rest, carry, raise);
    const jolt = happy ? after(t, landed, 18, 6) * 0.1 : 0;
    const sway = Math.sin(body.distance / 84 * TAU) * (happy ? 0.07 : 0.2) * body.stride;
    return {
      body: {
        ...body,
        facing,
        lean: strain * -0.2 + (reach - raise) * 0.16 + (happy ? 0 : raise * 0.08),
        nod: happy ? 0 : raise * 0.28,
        near: mix(gripOn(rod, 8), hand, reach),
        far: mix(gripOn(rod, 52), gripOn(rod, 6), shoulderRod),
      },
      rod,
      bucket: { x: hand[0], y: hand[1] + bucketDrop, angle: jolt + sway, pink: 0 },
      pink: 0,
    };
  }

  function arc(p0, p1, p2, p3, u) {
    const v = 1 - u;
    const at = axis => v * v * v * p0[axis] + 3 * v * v * u * p1[axis] + 3 * v * u * u * p2[axis] + u * u * u * p3[axis];
    const slope = axis => v * v * (p1[axis] - p0[axis]) + 2 * v * u * (p2[axis] - p1[axis]) + u * u * (p3[axis] - p2[axis]);
    return [[at(0), at(1)], [slope(0), slope(1)]];
  }

  function fishPose(t, name) {
    if (name === 'happy') {
      const come = move(t, 0.75, 1.25);
      const u = seg(t, 1.6, landed);
      const tug = Math.sin(seg(t, 1.25, 1.6) * Math.PI) * 20;
      const start = [lerp(700, 472, come), surface + 60 + tug];
      const [mouth, heading] = arc(start, [455, 0], [170, -15], [bucketHome, deck - 12], u);
      return {
        mouth,
        angle: Math.atan2(-heading[1], -heading[0]) * move(t, 1.5, 1.7),
        facing: 1,
        wag: Math.sin(t * 24) * 9 * (1 - move(t, landed, landed + 0.6)),
        size: lerp(0.84, 0.66, u),
        landed: t > landed,
      };
    }
    const come = move(t, 0.75, 1.3);
    const shake = Math.sin(seg(t, 1.35, 1.7) * TAU * 1.5) * 0.12;
    const turn = lerp(1, -1, move(t, 1.7, 1.95));
    const leave = move(t, 1.85, 3.4);
    const middle = lerp(lerp(780, 556, come), 560, leave);
    const facing = Math.sign(turn || 1) * Math.max(0.2, Math.abs(turn));
    return {
      mouth: [middle - 62 * facing, surface + 60 + leave * 22],
      angle: shake,
      facing,
      wag: Math.sin(t * 15) * 9 * (1 - move(t, 3, 3.5)),
      size: 0.84,
      landed: false,
    };
  }

  function tackle(t, name, tip, fish) {
    const hang = [tip[0], tip[1] + 40];
    const fly = seg(t, 0.52, splashAt);
    const landing = mix(hang, [float.x, float.y], fly);
    landing[1] -= Math.sin(fly * Math.PI) * 34;
    if (name === 'timeout') {
      const hop = retries.reduce((sum, start) => sum + Math.sin(seg(t, start, start + 0.4) * Math.PI), 0);
      return { at: [landing[0], landing[1] - hop * 34], depth: lerp(22, 60, move(t, splashAt, 1.2)) };
    }
    if (name === 'happy') {
      const bite = move(t, 1.25, 1.4);
      const up = move(t, 1.55, 1.7);
      const free = move(t, unhooked, unhooked + 0.3);
      const along = mix([float.x, float.y + bite * 26], mix(fish.mouth, tip, 0.5), up);
      return { at: mix(t < splashAt ? landing : along, hang, free), depth: lerp(lerp(22, 60, move(t, splashAt, 1.2)), 22, free), caught: t > 1.25 && t < unhooked };
    }
    const up = move(t, 1.95, 2.4);
    return { at: mix(landing, hang, up), depth: lerp(22, 60, move(t, splashAt, 1.2) * (1 - up)) };
  }

  function thread(s, from, to, sag, color) {
    s.strokeStyle = color;
    s.lineWidth = 1.3;
    s.beginPath();
    s.moveTo(from[0], from[1]);
    s.quadraticCurveTo((from[0] + to[0]) / 2, (from[1] + to[1]) / 2 + sag, to[0], to[1]);
    s.stroke();
  }

  function ripple(s, t, start, x) {
    const age = seg(t, start, start + 1.1);
    if (age <= 0 || age >= 1) return;
    s.globalAlpha = 1 - age;
    s.strokeStyle = '#edece7';
    s.lineWidth = 1.4;
    for (const width of [70, 40]) {
      s.beginPath();
      s.ellipse(x, surface, 8 + width * age, 2 + width * 0.13 * age, 0, 0, TAU);
      s.stroke();
    }
    s.globalAlpha = 1;
  }

  return {
    name: 'checkout',
    step: 2.3,
    cases: { timeout: 'Provider timeout', happy: 'Happy path', declined: 'Card declined' },
    end: name => ({ timeout: 8, happy: 4.8, declined: 4.8 })[name],
    beats: name => ({
      timeout: [[0, 'The shopper pays, and Checkout API asks the provider for the charge.'], [1.2, 'No answer comes. The shopper is held for the full 3 seconds.'], [timeout, 'The charge times out. The shopper goes, and a pending order stays behind.'], [5.4, 'The charge waits in a retry queue: 3 retries with backoff.']],
      happy: [[0, 'The shopper pays, and Checkout API asks the provider for the charge.'], [1.25, 'The provider accepts.'], [landed, 'Checkout API writes the order and asks Notifier for a receipt.'], [3.4, 'The shopper leaves after 0.4 s, and nothing is left behind.']],
      declined: [[0, 'The shopper pays, and Checkout API asks the provider for the charge.'], [1.35, 'The provider declines the card.'], [2.3, 'The shopper is told after 0.3 s.'], [3.4, 'Nothing is stored and nothing is queued.']],
    })[name],
    draw(c, t, name) {
      const late = name === 'timeout';
      const pose = late ? timeoutPose(t) : answeredPose(t, name);
      const fish = late ? null : fishPose(t, name);
      const rod = rodPoints(pose.rod);
      const tip = rod[rod.length - 1];
      const line = tackle(t, name, tip, fish);
      const showFish = () => drawFish(c, fish.mouth, fish.angle, fish.facing, fish.wag, fish.size);

      drawPlace(c);
      const bracket = [[holder[0] - 4, deck], [holder[0] - 4, holder[1] - 6], [holder[0] + 14, holder[1] - 26]];
      ink.line(c, bracket, '#000', 16);
      ink.line(c, bracket, gray(100), 9);
      if (fish && !fish.landed) showFish();
      const carried = !late && t > 3.05;
      const bucket = () => drawBucket(c, pose.bucket, fish && fish.landed ? () => {
        c.save();
        c.translate(0, -12);
        drawFish(c, [0, 0], rad(-90), 1, fish.wag, fish.size);
        c.restore();
      } : null);
      if (!carried) bucket();
      drawRod(c, rod, pose.pink);
      drawAngler(c, pose.body);
      if (carried) bucket();

      const [fx, fy] = line.at;
      ink.ellipse(c, fx, fy, 13, 15, '#000');
      ink.ellipse(c, fx, fy, 9.5, 11.5, tone(255, pose.pink));
      ink.line(c, [[fx - 8, fy + 1], [fx + 8, fy + 1]], '#000', 3);
      ink.line(c, [[fx, fy - 12], [fx, fy - 19]], tone(230, pose.pink), 3.4);
      drawSplash(c, t, splashAt, float.x, 0.7);
      if (name === 'happy') drawSplash(c, t, 1.68, 455, 1.3);
      if (late) for (const start of retries) drawSplash(c, t, start + 0.4, float.x, 0.6);

      return {
        over(s) {
          const color = pose.pink > 0.5 ? '#ff8fb1' : '#edece7';
          thread(s, tip, [fx, fy - 19], late || t < 1.25 ? 16 * seg(t, splashAt, 1.4) : 0, color);
          const hook = line.caught ? fish.mouth : [fx, fy + line.depth];
          thread(s, [fx, fy + 11], hook, 0, color);
          if (!line.caught) {
            s.lineWidth = 2;
            s.beginPath();
            s.arc(hook[0] - 5, hook[1], 5, 0, Math.PI);
            s.stroke();
          }
          ripple(s, t, splashAt, float.x);
          if (late) for (const start of retries) ripple(s, t, start + 0.4, float.x);

          const total = { timeout: 3.2, happy: 0.4, declined: 0.3 }[name];
          const answered = { timeout: 4, happy: landed, declined: 1.95 }[name];
          const waited = total * seg(t, 0.8, answered);
          const barLeft = 456;
          const scale = 160 / 3.2;
          ink.label(s, `${waited.toFixed(1)} s`, 616, 62, { size: 44, align: 'right', color });
          ink.label(s, 'the shopper waits', 616, 84, { align: 'right', color: '#9e9e9e' });
          s.fillStyle = '#333';
          s.fillRect(barLeft, 96, 160, 5);
          s.fillStyle = color;
          s.fillRect(barLeft, 96, waited * scale, 5);
          s.fillStyle = '#9e9e9e';
          s.fillRect(barLeft + 3 * scale, 91, 2, 15);
          ink.label(s, '3 s timeout', 616, 122, { align: 'right', color: '#9e9e9e', size: 13 });

          if (late) {
            const tries = retries.filter(start => t >= start).length;
            if (t > 6.7) ink.label(s, 'pending order', bucketHome + 16, deck - 74, { align: 'center', color: '#ff8fb1' });
            if (tries) ink.label(s, `retry ${tries} of 3`, 496, surface - 18, { color: '#ff8fb1' });
          }
        },
      };
    },
  };
});
