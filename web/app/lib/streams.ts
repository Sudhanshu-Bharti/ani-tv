export interface StreamData {
  url: string;
  subs?: string;
  /** One whole video file, not a playlist. */
  file?: boolean;
  host: string;
  quality: string;
  qualities: string[] | null;
}

interface Wanted {
  /** From askFor(). */
  show: string;
  ep: number;
  dub: boolean;
  quality: string;
}

const KEEP = 10 * 60_000; // the video site's links don't last
const early = new Map<string, { at: number; stream: Promise<StreamData> }>();

const urlOf = ({ show, ep, dub, quality }: Wanted) => `/api/proxy/stream?${show}&ep=${ep}&quality=${quality}&dub=${dub}`;

async function ask(url: string, dead: string[]): Promise<StreamData> {
  const r = await fetch(url + dead.map((host) => `&failed=${encodeURIComponent(host)}`).join(""));
  if (!r.ok) throw new Error(`${r.status}`);
  return r.json();
}

/** Starts looking for an episode that is about to be played. */
export function findEarly(wanted: Wanted, dead: string[] = []) {
  const url = urlOf(wanted);
  const had = early.get(url);
  if (had && Date.now() - had.at < KEEP) return;
  const found = { at: Date.now(), stream: ask(url, dead) };
  early.set(url, found);
  found.stream.catch(() => early.get(url) === found && early.delete(url)); // the player looks again and reports it
}

/** An episode's stream, already on its way if findEarly was called. Each is handed out once, so a retry looks again. */
export function findStream(wanted: Wanted, dead: string[] = []): Promise<StreamData> {
  const url = urlOf(wanted);
  const had = early.get(url);
  early.delete(url);
  return had && Date.now() - had.at < KEEP ? had.stream : ask(url, dead);
}
