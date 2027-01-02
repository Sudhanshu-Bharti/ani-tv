"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { Media } from "./lib/types";
import { episodesOf, getJSON, infoOf, peek, remember, synopsisOf, titleOf } from "./lib/media";
import type { Season } from "./lib/seasons";
import { useLibrary } from "./lib/use-library";
import { useRoom } from "./lib/use-room";
import { Cassette } from "./components/cassette";
import { Icon } from "./components/typicon";
import { Genres } from "./components/genres";
import { NewEpisodes } from "./components/new-episodes";
import { MediaPoster } from "./components/poster";
import { PlayButton } from "./components/play-button";
import { Shelf } from "./components/shelf";
import { AudioChoice } from "./components/ui";

const BLANKS = Array.from({ length: 20 }, (_, i) => ({ id: -i, title: { english: "", romaji: "" }, coverImage: {} }) as Media);

let lastAt = 0; // coming back from a show finds its tape still out

/** `found` is what the server knew when it made the page, up to an hour ago. */
export function Home({ season, found }: { season: Season; found: { trending: Media[]; popular: Media[] } }) {
  const popularURL = `/api/search?season=${season.season}&year=${season.year}`;
  const [trending, setTrending] = useState(() => peek<Media[]>("/api/trending") ?? found.trending);
  const [popular, setPopular] = useState(() => peek<Media[]>(popularURL) ?? found.popular);
  const [failed, setFailed] = useState(false);
  const { library, watching } = useLibrary();

  const load = useCallback(() => {
    setFailed(false);
    getJSON<Media[]>("/api/trending")
      .then((ms) => {
        remember(ms);
        setTrending(ms);
      })
      .catch(() => setFailed(true));
  }, []);

  useEffect(load, [load]);
  useEffect(() => {
    getJSON<Media[]>(popularURL)
      .then((ms) => {
        remember(ms);
        setPopular(ms);
      })
      .catch(() => {});
  }, [popularURL]);

  return (
    <>
      <title>ani-tv | Watch anime in your browser</title>
      <Trending shows={trending} failed={failed && !trending.length} onRetry={load} />

      <NewEpisodes className="wrap mt-20 max-sm:mt-12" />

      {watching.length > 0 && (
        <section className="wrap mt-24 max-sm:mt-12">
          <h2 className="mb-8 max-sm:mb-4">No need to rewind</h2>
          <div className="rail rail-wide grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {watching.slice(0, 6).map((show) => <Cassette key={show.id} show={show} library={library} />)}
          </div>
        </section>
      )}

      {popular.length > 0 && (
        <section className="wrap mt-24 max-sm:mt-12">
          <div className="mb-8 max-sm:mb-4 flex flex-wrap items-baseline justify-between gap-x-8 gap-y-3">
            <h2>Big in {season.label.toLowerCase()}</h2>
            <Link href={`/search?season=${season.season}&year=${season.year}`} className="more">
              <span className="max-sm:hidden">The whole season</span>
              <span className="sm:hidden">See all</span>
            </Link>
          </div>
          <div className="posters rail">
            {popular.slice(0, 12).map((m) => <MediaPoster key={m.id} media={m} onShelf={!trending.length || trending.some((t) => t.id === m.id)} />)}
          </div>
        </section>
      )}

      <Genres isShown={(id) => !trending.length || !popular.length || [...trending, ...popular.slice(0, 12)].some((m) => m.id === id)} />

      <section className="wrap mt-24 max-sm:mt-12">
        <h2>Watch anime in your browser</h2>
        <p className="mt-5 max-w-[60ch] text-[18px] leading-relaxed">
          ani-tv plays anime subbed or dubbed, with no account and no ads. It remembers the episode you stopped at, and keeps your list on this device or in step with AniList.
        </p>
      </section>
    </>
  );
}

function Trending({ shows, failed, onRetry }: { shows: Media[]; failed: boolean; onRetry: () => void }) {
  const router = useRouter();
  const { library, ready, toggleWatchLater } = useLibrary();
  const [at, setAt] = useState(lastAt);
  const n = shows.length;
  const show: Media | undefined = shows[((at % n) + n) % n];

  const turnTo = useCallback((to: number) => setAt((lastAt = Math.round(to))), []);
  const open = () => show && router.push(`/show/${show.id}`);
  useRoom(show?.coverImage.color);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey || scrollY > innerHeight / 2) return;
      if (e.target instanceof Element && e.target.closest("input, [role=group], [role=listbox]")) return;
      if (e.key === "ArrowLeft") turnTo(lastAt - 1);
      if (e.key === "ArrowRight") turnTo(lastAt + 1);
    };
    addEventListener("keydown", onKey);
    return () => removeEventListener("keydown", onKey);
  }, [turnTo]);

  if (failed) {
    return (
      <section className="wrap py-24">
        <h1 className="text-[clamp(40px,6vw,88px)]">The shelf is empty</h1>
        <p className="mt-4 text-[19px]">The trending list didn&rsquo;t load. Check your connection and try again.</p>
        <button onClick={onRetry} className="btn mt-8">Try again</button>
      </section>
    );
  }

  const title = show ? titleOf(show.title) : "";
  const saved = show ? library.watchLater.includes(show.id) : false;

  return (
    <section aria-label="Trending now">
      <Shelf shows={ready && n ? shows : BLANKS} at={at} onTurn={turnTo} onOpen={open} />
      <div className="wrap mt-6 grid items-start gap-x-14 gap-y-6 short:mt-4 short:gap-y-4 sideways:grid-cols-2 lg:min-h-[270px] lg:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
        {!show && (
          <div aria-hidden>
            <div className="h-[clamp(38px,5.6vw,84px)] max-w-xl rounded-[3px] bg-wash" />
            <div className="mt-5 h-5 w-48 rounded-[3px] bg-wash" />
          </div>
        )}
        {show && (
          <>
            <div aria-live="polite">
              <h1 className={`overflow-hidden pb-[0.12em] ${title.length > 34 ? "text-[clamp(30px,3.7vw,54px)]" : "text-[clamp(38px,5.6vw,84px)]"}`}>
                <Link key={show.id} href={`/show/${show.id}`} className="rise line-clamp-3">{title}</Link>
              </h1>
              <p className="mt-2 text-[17px] font-bold">
                Trending no. {shows.indexOf(show) + 1}
                {episodesOf(show) && <span className="font-medium text-soft">, {episodesOf(show)}</span>}
              </p>
            </div>
            <div className="grid gap-5 lg:pt-2">
              <p className="line-clamp-3 max-w-[60ch] text-[17px] leading-relaxed short:hidden">{synopsisOf(show)}</p>
              <div className="actions flex flex-wrap gap-3">
                <PlayButton media={show} />
                <button onClick={() => toggleWatchLater(infoOf(show))} aria-pressed={saved} className="btn btn-line max-sm:w-[60px] max-sm:!flex-none max-sm:px-0">
                  <Icon name={saved ? "tick" : "plus"} className="h-6 w-6 sm:-ml-1" />
                  <span className="max-sm:sr-only">{saved ? "In my list" : "Add to my list"}</span>
                </button>
              </div>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <AudioChoice />
                <div className="flex gap-2">
                  <Arrow label="Previous show" icon="left" onClick={() => turnTo(at - 1)} />
                  <Arrow label="Next show" icon="right" onClick={() => turnTo(at + 1)} />
                </div>
              </div>
            </div>
          </>
        )}
      </div>
    </section>
  );
}

function Arrow({ label, icon, onClick }: { label: string; icon: "left" | "right"; onClick: () => void }) {
  return (
    <button onClick={onClick} aria-label={label} className="tag w-14 justify-center !px-0">
      <Icon name={icon} />
    </button>
  );
}
