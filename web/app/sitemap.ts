import type { MetadataRoute } from "next";
import { SITE } from "./lib/site";

export const revalidate = 86400;

/** The 500 most watched shows, in one request. */
async function popular(): Promise<number[]> {
  const pages = Array.from({ length: 10 }, (_, i) => `p${i}:Page(page:${i + 1},perPage:50){media(type:ANIME,isAdult:false,sort:POPULARITY_DESC,status_not:NOT_YET_RELEASED){id}}`);
  const r = await fetch("https://graphql.anilist.co", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ query: `{${pages.join(" ")}}` }),
  });
  if (!r.ok) throw new Error(`AniList answered ${r.status}`);
  const { data } = (await r.json()) as { data: Record<string, { media: { id: number }[] }> };
  return [...new Set(Object.values(data).flatMap((p) => p.media.map((m) => m.id)))];
}

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  // Without the shows for a day rather than a failed build.
  const ids = await popular().catch((e) => (console.error("[sitemap]", e), []));
  return ["/", "/search", "/schedule", ...ids.map((id) => `/show/${id}`)].map((path) => ({ url: SITE + path }));
}
