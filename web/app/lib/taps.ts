export interface Tap {
  time: number;
  /** -1 on the left of the picture, 1 on the right, 0 in the middle, where the play button is. */
  side: number;
  /** What this run of taps has skipped so far. The first tap of a run skips nothing. */
  seconds: number;
}

const STEP = 10;
const WITHIN = 350; // ms between two taps that belong together

/** The tap after `last`, `x` of the way across the picture. A quick second one on the same side skips, and so does each one after it. */
export function tapAfter(last: Tap | null, time: number, x: number): Tap {
  const side = x < 0.4 ? -1 : x > 0.6 ? 1 : 0;
  const again = !!side && last?.side === side && time - last.time < WITHIN;
  return { time, side, seconds: again ? last.seconds + STEP : 0 };
}
