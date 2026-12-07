// One night of "just one episode": 24 minutes each, 9:00 pm to 5:24 am.
export const LAST = 21, EPISODE = 24;
export const NIGHT = LAST * EPISODE; // minutes

export const episode = (minutes) => Math.floor(minutes / EPISODE);

export function clock(minutes) {
  const m = 21 * 60 + minutes, h = Math.floor(m / 60) % 24;
  return `${h % 12 || 12}:${String(m % 60).padStart(2, '0')} ${h < 12 ? 'am' : 'pm'}`;
}

// from: the first episode (counting from 0) at which this is how it's going
const moments = [
  { from: 0, sky: 'dusk', line: 'Just one episode' },
  { from: 1, sky: 'dusk', line: 'Okay, one more' },
  { from: 3, sky: 'evening', line: 'It’s not even midnight' },
  { from: 8, sky: 'late', line: 'It’s only 24 minutes' },
  { from: 11, sky: 'late', line: 'You can’t stop on that cliffhanger' },
  { from: 14, sky: 'deep', line: 'Sleep is a filler arc' },
  { from: 18, sky: 'dawn', line: 'Was that a bird?' },
  { from: LAST, sky: 'morning', line: 'Good morning' },
];

export const moment = (ep) => moments.findLast((m) => m.from <= ep);
