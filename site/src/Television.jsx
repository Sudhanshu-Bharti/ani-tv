import { useEffect, useRef, useState } from 'react';

// An isometric TV in hairlines. Each face is flat art placed by a 2D matrix, so every line
// is a real vector stroke; CSS 3D faces have jagged edges.
const W = 1000, H = 580, D = 240, SCREEN = { x: 26, y: 22, w: 808, h: 536 };
const VIEW = { x: -525, y: -440, w: 1050, h: 930 };
const REST = { pitch: -17, yaw: -27, sway: 0 };
const range = (n) => [...Array(n).keys()];

function camera({ pitch, yaw }) {
  const p = (pitch * Math.PI) / 180, t = (yaw * Math.PI) / 180;
  const at = ([x, y, z]) => [x * Math.cos(t) + z * Math.sin(t), y * Math.cos(p) - (z * Math.cos(t) - x * Math.sin(t)) * Math.sin(p)];
  // SVG matrix for art drawn on a face with this corner and these two edge directions
  return (corner, u, v) => [...at(u), ...at(v), ...at(corner)];
}

const X = [1, 0, 0], Y = [0, 1, 0], Z = [0, 0, 1], BACK = [0, 0, -1];

function Cabinet({ view }) {
  const face = camera(view);
  const put = (...args) => `matrix(${face(...args).map((n) => n.toFixed(4)).join(' ')})`;
  const l = -W / 2, t = -H / 2, f = D / 2;
  return (
    <svg className="cabinet" viewBox={Object.values(VIEW).join(' ')} aria-hidden="true">
      {[[l + 60, -80], [-l - 78, -80], [l + 60, 100], [-l - 78, 100]].map(([x, z]) => (
        <path key={`${x} ${z}`} className="plate" transform={put([x, -t, z], X, Y)} d="M0 -4h18l-4 68h-10z" />
      ))}
      <g transform={put([l, t, -f], X, Z)}>
        <rect className="plate lid" width={W} height={D} />
        <rect x="400" y="80" width="200" height="80" />
      </g>
      <g transform={put([-l, t, f], BACK, Y)}>
        <rect className="plate side" width={D} height={H} />
        {range(8).map((i) => <path key={i} d={`M${80 + i * 17} 110v190`} />)}
      </g>
      <g transform={put([l, t, f], X, Y)}>
        <rect className="plate" width={W} height={H} />
        <rect x={SCREEN.x - 9} y={SCREEN.y - 9} width={SCREEN.w + 18} height={SCREEN.h + 18} rx="34" />
        <rect className="glass" x={SCREEN.x - 1} y={SCREEN.y - 1} width={SCREEN.w + 2} height={SCREEN.h + 2} rx="26" />
        <g transform="translate(870 46)">
          <circle cx="50" cy="60" r="38" /><circle cx="50" cy="60" r="28" /><path d="M50 60V36" />
          <circle cx="50" cy="166" r="38" /><circle cx="50" cy="166" r="28" /><path d="M50 166l18 16" />
          {range(9).map((i) => <path key={i} d={`M12 ${258 + i * 24}h76`} />)}
        </g>
      </g>
      <g className="rods" transform={put([0, t, 0], X, Y)}>
        {[-1, 1].map((s) => (
          <g key={s} transform={`translate(${s * 10} 0) rotate(${s * 38 + view.sway})`}><path d="M0 0V-128" /><circle cy="-132" r="6" /></g>
        ))}
      </g>
    </svg>
  );
}

export default function Television() {
  const stage = useRef(null), video = useRef(null);
  const [playing, setPlaying] = useState(false);
  const [view, setView] = useState(REST);

  useEffect(() => {
    // started here, not with autoplay, so people who ask for less motion get the still
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    video.current.play().catch(() => {});

    let frame = 0, before = 0, swing = 0, now = REST;
    const mouse = { x: 0, y: 0 };
    const step = (time) => {
      const dt = Math.min((time - before) / 1000 || 1 / 60, 1 / 30);
      before = time;
      const box = stage.current.getBoundingClientRect();
      // 0 with the set in the middle of the window, 1 a window away: it turns to face you as it arrives
      const away = Math.min(1, Math.abs(box.top + box.height / 2 - innerHeight / 2) / (innerHeight * 0.9));
      const ease = away * away * (3 - 2 * away);
      const yaw = Math.min(-6, -11 - 25 * ease + mouse.x * 5), pitch = Math.min(-5, -8 - 11 * ease - mouse.y * 3);
      const k = 1 - Math.exp(-dt * 7), turn = (yaw - now.yaw) * k;
      // the antenna is on a loose spring, knocked by the turning
      swing += (-now.sway * 130 - swing * 5) * dt - turn * 14;
      now = { yaw: now.yaw + turn, pitch: now.pitch + (pitch - now.pitch) * k, sway: Math.max(-14, Math.min(14, now.sway + swing * dt)) };
      const still = Math.abs(yaw - now.yaw) + Math.abs(pitch - now.pitch) < 0.02 && Math.abs(swing) + Math.abs(now.sway) < 0.1;
      frame = still || box.bottom < 0 ? 0 : requestAnimationFrame(step);
      setView(now);
    };
    const wake = () => { if (!frame) { before = performance.now(); frame = requestAnimationFrame(step); } };
    const point = (e) => {
      if (e.pointerType !== 'mouse') return;
      mouse.x = (e.clientX / innerWidth) * 2 - 1;
      mouse.y = (e.clientY / innerHeight) * 2 - 1;
      wake();
    };
    wake();
    addEventListener('scroll', wake, { passive: true });
    addEventListener('resize', wake);
    addEventListener('pointermove', point, { passive: true });
    return () => {
      cancelAnimationFrame(frame);
      removeEventListener('scroll', wake);
      removeEventListener('resize', wake);
      removeEventListener('pointermove', point);
    };
  }, []);

  const [a, b, c, d, x, y] = camera(view)([SCREEN.x - W / 2, SCREEN.y - H / 2, D / 2], X, Y).map((n) => +n.toFixed(4));
  return (
    <figure className="tv">
      <section className="stage" ref={stage}>
        <Cabinet view={view} />
        <video
          ref={video} src="./tv.mp4" poster="./tv.jpg" width="1470" height="976" muted loop playsInline preload="metadata"
          style={{ transform: `translate(${((x / SCREEN.w) * 100).toFixed(3)}%, ${((y / SCREEN.h) * 100).toFixed(3)}%) matrix(${a}, ${b}, ${c}, ${d}, 0, 0)` }}
          aria-label="ani-tv running: resuming Frieren, browsing trending shows, searching One Piece and saving a show"
          onPlay={() => setPlaying(true)} onPause={() => setPlaying(false)}
        />
      </section>
      <button className="power" type="button" onClick={() => (playing ? video.current.pause() : video.current.play())}>
        {playing ? 'Pause' : 'Play'}
      </button>
    </figure>
  );
}
