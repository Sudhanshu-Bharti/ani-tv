"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Tabs } from "radix-ui";
import type { Media } from "../lib/types";
import { GENRES } from "../lib/genres";
import { getJSON, peek, remember } from "../lib/media";
import { MediaPoster, PosterGhosts } from "./poster";

const COUNT = 8;
const urlOf = (genre: string) => `/api/search?genre=${encodeURIComponent(genre)}`;

let lastGenre = GENRES[0]; // coming back from a show finds its genre still open

/** Every genre down the side, the open one's most popular shows beside it. */
export function Genres({ isShown }: { isShown: (id: number) => boolean }) {
  const [genre, setGenre] = useState(lastGenre);
  const [shows, setShows] = useState<Media[] | null>(() => peek<Media[]>(urlOf(genre)));
  const [failed, setFailed] = useState(false);
  const [moved, setMoved] = useState(false); // what is there when the page opens just stands there
  const all = `/search?genre=${encodeURIComponent(genre)}`;

  useEffect(() => {
    let stale = false;
    lastGenre = genre;
    setFailed(false);
    setShows(peek<Media[]>(urlOf(genre)));
    getJSON<Media[]>(urlOf(genre))
      .then((ms) => {
        if (stale) return;
        remember(ms);
        setShows(ms);
      })
      .catch(() => !stale && setFailed(true));
    return () => {
      stale = true;
    };
  }, [genre]);

  return (
    <section className="wrap mt-24 max-sm:mt-12">
      <div className="mb-8 max-sm:mb-4 flex flex-wrap items-baseline justify-between gap-x-8 gap-y-3">
        <h2>Pick a genre</h2>
        <Link href={all} className="more">All {genre.toLowerCase()}</Link>
      </div>
      <Tabs.Root value={genre} onValueChange={(g) => {
        setGenre(g);
        setMoved(true);
      }} orientation="vertical" activationMode="manual" className="grid grid-cols-[minmax(0,1fr)] gap-x-14 gap-y-8 max-sm:gap-y-4 lg:grid-cols-[230px_minmax(0,1fr)]">
        <Tabs.List aria-label="Genres" className="genres">
          {GENRES.map((g) => (
            <Tabs.Trigger key={g} value={g} className="genre">{g}</Tabs.Trigger>
          ))}
        </Tabs.List>
        <Tabs.Content value={genre} className="rounded-[3px]">
          {failed && !shows ? (
            <p className="text-[19px]">These didn&rsquo;t load. <Link href={all} className="font-bold underline decoration-2 underline-offset-[6px]">Open {genre.toLowerCase()} in Browse</Link></p>
          ) : (
            <div key={shows ? genre : ""} className={`genre-shows rail ${moved && shows ? "arrive" : ""}`}>
              {shows ? shows.slice(0, COUNT).map((m) => <MediaPoster key={m.id} media={m} onShelf={isShown(m.id)} />) : <PosterGhosts count={COUNT} />}
            </div>
          )}
        </Tabs.Content>
      </Tabs.Root>
    </section>
  );
}
