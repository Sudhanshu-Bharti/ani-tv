// Where openings and endings are, from AniSkip (https://aniskip.com), timed by its users.
export interface Skip {
  kind: "recap" | "intro" | "outro";
  from: number;
  to: number;
}

interface Answer {
  results: { skipType: string; interval: { startTime: number; endTime: number } }[];
}

// "mixed-op" and "mixed-ed" are left out: the story goes on under those.
const KINDS: Record<string, Skip["kind"]> = { recap: "recap", op: "intro", ed: "outro" };

export const skipsOf = ({ results }: Answer, length: number): Skip[] =>
  results
    .filter((r) => r.skipType in KINDS)
    .map((r) => ({ kind: KINDS[r.skipType], from: Math.max(0, r.interval.startTime), to: Math.min(length, r.interval.endTime) }))
    .filter((s) => s.to - s.from > 5);

/** The length matters: AniSkip only answers with times taken from a video about as long as this one. */
export async function findSkips(idMal: number, ep: number, length: number): Promise<Skip[]> {
  const types = Object.keys(KINDS).map((k) => `types=${k}`).join("&");
  const r = await fetch(`https://api.aniskip.com/v2/skip-times/${idMal}/${ep}?${types}&episodeLength=${length}`);
  return r.ok ? skipsOf(await r.json(), length) : []; // 404 when nobody has timed the episode
}

/** The part playing now, unless it's as good as over. */
export const skipAt = (skips: Skip[], at: number) => skips.find((s) => at >= s.from && at < s.to - 2);

/** Nothing but the ending is left, so the next episode can start. A scene after the credits says no. */
export const isLast = (skip: Skip, length: number) => skip.kind === "outro" && length - skip.to < 15;
