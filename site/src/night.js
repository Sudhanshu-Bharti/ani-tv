// One night of "just one episode": 24 minutes each, 9:00 pm to 5:24 am.
export const LAST = 21, EPISODE = 24;
export const NIGHT = LAST * EPISODE; // minutes

export const episode = (minutes) => Math.floor(minutes / EPISODE);

export function clock(minutes) {
  const m = 21 * 60 + minutes, h = Math.floor(m / 60) % 24;
  return `${h % 12 || 12}:${String(m % 60).padStart(2, '0')} ${h < 12 ? 'am' : 'pm'}`;
}

// from: the first episode (counting from 0) at which this is how it's going.
// note: what ani-tv is doing for you at that hour; screen: the real frame it shows (public/screens)
const moments = [
  { from: 0, sky: 'dusk', line: 'Just one episode', screen: 'home', note: 'Home has what’s trending and everything you started.' },
  { from: 1, sky: 'dusk', line: 'Okay, one more', screen: 'details', note: 'Every episode by name, and it resumes where you stopped.' },
  { from: 3, sky: 'evening', line: 'It’s not even midnight', screen: 'browse', note: 'Can’t choose? Flip through genres and seasons.' },
  { from: 8, sky: 'late', line: 'It’s only 24 minutes', screen: 'details', note: 'Japanese with subtitles or the English dub, per show.' },
  { from: 11, sky: 'late', line: 'You can’t stop on that cliffhanger', screen: 'details', note: 'Press D to save the next one for later.' },
  { from: 14, sky: 'deep', line: 'Sleep is a filler arc', screen: 'details', note: 'With ani-skip, the opening song skips itself.' },
  { from: 18, sky: 'dawn', line: 'Was that a bird?', screen: 'mylist', note: 'Fall asleep. Tomorrow it starts where you stopped.' },
  { from: LAST, sky: 'morning', line: 'Good morning', screen: 'mylist', note: 'Linked to AniList, your list already knows.' },
];

export const screens = {
  home: 'ani-tv Home: Frieren featured above a row of shows in progress',
  details: 'Frieren’s page in ani-tv: Play, Watch party and Download buttons over a list of named episodes',
  browse: 'ani-tv browsing the Adventure genre: two rows of cover art with scores and years',
  mylist: 'ani-tv My List: shows in progress with the next episode for each',
};

export const moment = (ep) => moments.findLast((m) => m.from <= ep);
