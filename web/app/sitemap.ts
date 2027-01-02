import type { MetadataRoute } from "next";
import { ask, ifUp } from "./lib/ask-anilist";
import { SITE } from "./lib/site";

export const revalidate = 86400;

/** The 500 most watched shows, in one request. */
async function popular(): Promise<number[]> {
  const pages = Array.from({ length: 10 }, (_, i) => `p${i}:Page(page:${i + 1},perPage:50){media(type:ANIME,isAdult:false,sort:POPULARITY_DESC,status_not:NOT_YET_RELEASED){id}}`);
  const data = (await ask<Record<string, { media: { id: number }[] }>>(`{${pages.join(" ")}}`))!;
  return [...new Set(Object.values(data).flatMap((p) => p.media.map((m) => m.id)))];
}

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const ids = (await ifUp(popular())) ?? [];
  return ["/", "/search", "/schedule", ...ids.map((id) => `/show/${id}`)].map((path) => ({ url: SITE + path }));
}
