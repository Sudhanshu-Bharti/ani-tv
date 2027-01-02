// Where each tape stands, given how far it is from the open one. All lengths are in tape heights.
export const SPINE = 0.169;
export const COVER = 0.68;
const GAP = 0.03;
export const STEP = SPINE + GAP;

/** Signed distance from the open position, on a shelf that loops after `count` tapes. */
export function offset(index: number, position: number, count: number): number {
  const r = (((index - position) % count) + count) % count;
  return r > count / 2 ? r - count : r;
}

const LEAN = Math.sin((4 * Math.PI) / 180) / 2; // an open tape leans 4 degrees, so its corners reach further

// How long the next tape waits. At this value the two turning tapes take the same room between
// them all the way through, so the rest of the shelf glides instead of pulsing.
const WAIT = 0.24;

/** 0 on the shelf, 1 facing you. */
function openness(r: number) {
  const near = Math.max(0, (1 - Math.abs(r) - WAIT) / (1 - WAIT));
  return near * near * (3 - 2 * near);
}

/** Half the room a tape takes along the shelf at this stage of its quarter turn. */
export function halfWidth(open: number) {
  const turn = (open * Math.PI) / 2;
  return (SPINE * Math.cos(turn) + COVER * Math.sin(turn)) / 2 + LEAN * open;
}

/** Only the two tapes either side of the open position ever turn; the rest stand clear of them. */
export function pose(r: number) {
  const k = Math.ceil(r); // 0 is the tape going home, 1 the one coming out
  const t = k - r;
  const home = halfWidth(openness(t)), out = halfWidth(openness(1 - t));
  const middle = (SPINE / 2 + GAP / 2) * (1 - 2 * t);
  const reach = home + out + GAP / 2;
  if (k === 0) return { open: openness(r), x: middle - reach + home };
  if (k === 1) return { open: openness(r), x: middle + reach - out };
  const clear = reach + GAP + SPINE / 2;
  return { open: 0, x: k < 0 ? middle - clear + (k + 1) * STEP : middle + clear + (k - 2) * STEP };
}

/** A tape's styles there. Sized by CSS, so the server can write them without knowing the screen. */
export function stand(r: number, lift = 0, tiltX = 0, tiltY = 0): Record<string, string> {
  const { open, x } = pose(r);
  return {
    transform:
      `translate3d(calc(var(--H) * ${x.toFixed(4)}), calc(var(--H) * ${(-open * 0.03 - lift * 0.05).toFixed(4)}), calc(var(--H) * ${(open * 0.2).toFixed(4)})) ` +
      `rotateZ(${(-4 * open).toFixed(3)}deg) rotateX(${(tiltX * open).toFixed(3)}deg) rotateY(${((-90 + tiltY) * open).toFixed(3)}deg)`,
    "--spine-shade": (open * 0.55).toFixed(3),
    "--front-shade": ((1 - open) * 0.5).toFixed(3),
  };
}

/** The tape a drag ends at. Let go mid-swipe (`speed`, in tapes per ms) and the shelf runs on; even a short flick turns one. */
export function land(now: number, from: number, speed: number) {
  const run = Math.max(-8, Math.min(8, speed * 180));
  const to = Math.round(now + run);
  return to === from && Math.abs(speed) > 0.003 ? from + Math.sign(speed) : to;
}

/** The name on a spine: the part before the subtitle, unless that says too little. */
export function spineTitle(title: string): string {
  const short = title.split(/: | - /)[0];
  return short.length > 2 ? short : title;
}
