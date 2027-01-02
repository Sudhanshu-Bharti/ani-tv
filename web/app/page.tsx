import { FIELDS, ask, ifUp } from "./lib/ask-anilist";
import { recentSeasons } from "./lib/seasons";
import type { Media } from "./lib/types";
import { Home } from "./home";

export const revalidate = 3600;
export const metadata = { alternates: { canonical: "/" } };

export default async function HomePage() {
  const [season] = recentSeasons(1);
  const found = await ifUp(
    ask<Record<"trending" | "popular", { media: Media[] }>>(
      `query($s:MediaSeason,$y:Int){
        trending:Page(perPage:20){media(type:ANIME,sort:TRENDING_DESC,isAdult:false){${FIELDS}}}
        popular:Page(perPage:12){media(type:ANIME,season:$s,seasonYear:$y,sort:POPULARITY_DESC,isAdult:false){${FIELDS}}}
      }`,
      { s: season.season, y: season.year },
    ),
  );
  return <Home season={season} found={{ trending: found?.trending.media ?? [], popular: found?.popular.media ?? [] }} />;
}
