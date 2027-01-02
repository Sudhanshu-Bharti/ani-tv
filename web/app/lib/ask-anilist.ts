// For pages made on the server, so search engines find shows in them. The browser asks our own /api.
import { cache } from "react";
import { unstable_cache } from "next/cache";
import type { Media } from "./types";

/** What AniList answers; null when it has no such show. */
export async function ask<T>(query: string, variables: object = {}): Promise<T | null> {
  const r = await fetch("https://graphql.anilist.co", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ query, variables }),
    signal: AbortSignal.timeout(8000),
  });
  if (r.status === 404) return null;
  if (!r.ok) throw new Error(`AniList answered ${r.status}`);
  return (await r.json()).data;
}

const aMinute = unstable_cache(async () => true, ["a minute"], { revalidate: 60 });

/** Undefined when AniList couldn't answer: the page goes out without it, the browser asks again, and a new page is made after a minute. */
export const ifUp = <T>(answer: Promise<T>) =>
  answer.catch(async (e) => {
    console.error("[anilist]", e);
    await aMinute(); // a page is kept as briefly as the shortest-lived thing in it
    return undefined;
  });

// The same as golib/anilist/client.go asks for.
export const FIELDS = "id title{romaji english native} description episodes averageScore genres status season seasonYear coverImage{large extraLarge color} bannerImage nextAiringEpisode{episode airingAt}";
const RELATED = "id type format status episodes seasonYear title{romaji english} coverImage{large extraLarge color} nextAiringEpisode{episode airingAt} isAdult";

/** A show by the number in its address; null when there is none. */
export const showBy = cache(async (id: string) => {
  if (!/^\d{1,9}$/.test(id)) return null;
  const data = await ask<{ Media: Media & { isAdult: boolean } }>(
    `query($id:Int){Media(id:$id,type:ANIME){${FIELDS} isAdult idMal streamingEpisodes{title thumbnail} relations{edges{relationType node{${RELATED}}}} recommendations(sort:RATING_DESC,perPage:12){nodes{rating mediaRecommendation{${RELATED}}}}}}`,
    { id: Number(id) },
  );
  return data && data.Media;
});
