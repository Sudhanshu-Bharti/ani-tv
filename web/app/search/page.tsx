import { Suspense } from "react";
import { FIELDS, ask, ifUp } from "../lib/ask-anilist";
import type { Media } from "../lib/types";
import { TabTitle } from "../components/tab-title";
import { Browse, BrowseAddress } from "./browse";

export const revalidate = 86400;
export const metadata = {
  description: "Browse the most popular anime by genre and season, or search for a show by title.",
  alternates: { canonical: "/search" },
};

export default async function SearchPage() {
  const found = await ifUp(ask<{ Page: { media: Media[] } }>(`{Page(perPage:24){media(sort:POPULARITY_DESC,type:ANIME,isAdult:false){${FIELDS}}}}`));
  const popular = found?.Page.media ?? [];
  return (
    <>
      <TabTitle name="Browse" />
      {/* Only the browser knows the address's filters. Until then, and for search engines, this is the page without any. */}
      <Suspense fallback={<div className="unfiltered"><Browse popular={popular} /></div>}>
        <BrowseAddress popular={popular} />
      </Suspense>
    </>
  );
}
