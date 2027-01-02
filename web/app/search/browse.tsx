"use client";

import { useEffect, useRef, useState } from "react";
import { useSearchParams } from "next/navigation";
import type { Media } from "../lib/types";
import { GENRES } from "../lib/genres";
import { getJSON, peek, remember } from "../lib/media";
import { recentSeasons } from "../lib/seasons";
import { useRoom } from "../lib/use-room";
import { MediaPoster, PosterGhosts } from "../components/poster";
import { Choice, Picker } from "../components/ui";

const PAGE = 24; // as many as one request returns
const urlOf = (qs: string, page: number) => `/api/search?${new URLSearchParams([...new URLSearchParams(qs), ["page", `${page}`]])}`;

/** Every page of these results this tab has already loaded. */
function loaded(qs: string, popular: Media[]) {
  const pages: Media[][] = [];
  for (let ms; (ms = peek<Media[]>(urlOf(qs, pages.length + 1))); ) pages.push(ms);
  if (!pages.length && !qs && popular.length) return [popular];
  return pages.length ? pages : null;
}

const GENRE_OPTIONS = GENRES.map((g) => ({ value: g, label: g }));

export const BrowseAddress = ({ popular }: { popular: Media[] }) => <Browse params={useSearchParams()} popular={popular} />;

/** `popular` is the first page without filters, as the server knew it up to a day ago. */
export function Browse({ params = new URLSearchParams(), popular }: { params?: URLSearchParams; popular: Media[] }) {
  const [query, setQuery] = useState(params.get("q") || "");
  const [genre, setGenre] = useState(params.get("genre") || "");
  const [when, setWhen] = useState(params.get("season") ? `${params.get("season")} ${params.get("year")}` : "");
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useRoom();

  const q = query.trim();
  const search = new URLSearchParams();
  if (q) search.set("q", q);
  if (genre) search.set("genre", genre);
  if (when) {
    const [season, year] = when.split(" ");
    search.set("season", season);
    search.set("year", year);
  }
  const qs = search.toString();
  const [pages, setPages] = useState(() => loaded(qs, popular));
  const [more, setMore] = useState<"" | "loading" | "failed">("");
  const shown = useRef(qs);
  const [moved, setMoved] = useState(false); // what is there when the page opens just stands there
  const field = useRef<HTMLInputElement>(null);
  const results = pages && [...new Map(pages.flat().map((m) => [m.id, m])).values()];

  // Ready to type straight away, except on touch screens, where it would throw the keyboard up.
  useEffect(() => {
    if (!location.search && matchMedia("(hover: hover)").matches) field.current?.focus({ preventScroll: true });
  }, []);

  useEffect(() => {
    let stale = false;
    const timer = setTimeout(() => {
      window.history.replaceState(null, "", qs ? `/search?${qs}` : "/search");
      if (shown.current !== qs) {
        scrollTo(0, 0); // phones can filter from halfway down
        setMoved(true);
      }
      shown.current = qs;
      setPages(loaded(qs, popular));
      setMore("");
      setFailed(false);
      getJSON<Media[] | null>(urlOf(qs, 1))
        .then((ms) => {
          if (stale) return;
          remember(ms || []);
          setPages((old) => [ms || [], ...(old?.slice(1) ?? [])]);
        })
        .catch(() => !stale && setFailed(true));
    }, 350);
    return () => {
      clearTimeout(timer);
      stale = true;
    };
  }, [qs, attempt, popular]);

  const showMore = () => {
    if (!pages || more === "loading") return;
    setMore("loading");
    getJSON<Media[] | null>(urlOf(qs, pages.length + 1))
      .then((ms) => {
        if (shown.current !== qs) return;
        remember(ms || []);
        setPages([...pages, ms || []]);
        setMore("");
      })
      .catch(() => shown.current === qs && setMore("failed"));
  };

  const clear = () => {
    setQuery("");
    setGenre("");
    setWhen("");
  };

  return (
    <div className="wrap pt-6 max-sm:pt-0">
      <h1 className="sr-only">Browse anime</h1>
      <div className="finder">
      <label className="block border-b-4 border-ink sm:focus-within:border-b-8">
        <span className="sr-only">Search by title</span>
        <input
          ref={field}
          type="search"
          enterKeyHint="search"
          onKeyDown={(e) => e.key === "Enter" && !e.nativeEvent.isComposing && e.currentTarget.blur()} // puts a phone's keyboard away
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search by title"
          className="h-[1.5em] w-full bg-transparent font-title text-[28px] sm:text-[clamp(32px,7vw,100px)] tracking-[-0.04em] placeholder:text-ink placeholder:opacity-45 focus-visible:outline-none"
        />
      </label>

      <Choice
        label="Genre"
        options={GENRE_OPTIONS}
        value={genre}
        onChange={setGenre}
        clearable
        className="-mx-5 mt-8 max-sm:mt-3 overflow-x-auto px-5 py-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:overflow-visible sm:px-0 sideways:flex-nowrap sideways:overflow-x-auto"
      />
      </div>

      <div className="mt-16 mb-8 max-sm:mt-5 max-sm:mb-4 flex flex-wrap items-end max-sm:items-center justify-between gap-4">
        <h2 className="min-w-0 break-words">{q ? `Results for “${q}”` : genre ? `Popular ${genre.toLowerCase()}` : "Most popular"}</h2>
        <Picker
          label="Season"
          any="Any season"
          options={recentSeasons().map((s) => ({ value: `${s.season} ${s.year}`, label: s.label }))}
          value={when}
          onChange={setWhen}
        />
      </div>

      {failed ? (
        <div className="py-10">
          <p className="text-[20px]">The search didn&rsquo;t load. Check your connection and try again.</p>
          <button onClick={() => setAttempt((n) => n + 1)} className="btn mt-6">Try again</button>
        </div>
      ) : results?.length === 0 ? (
        <div className="py-10">
          <p className="text-[20px]">Nothing matches that. Check the spelling, try just part of the title, or drop a filter.</p>
          <button onClick={clear} className="btn mt-6">Clear search</button>
        </div>
      ) : (
        <>
          <div key={results ? "shows" : "ghosts"} className={`posters ${moved && results ? "arrive" : ""}`}>
            {results ? results.map((m) => <MediaPoster key={m.id} media={m} />) : <PosterGhosts count={12} />}
            {more === "loading" && <PosterGhosts count={6} />}
          </div>
          {pages && pages[pages.length - 1].length === PAGE && (
            <div className="mt-14 flex flex-wrap items-center gap-5">
              <button onClick={showMore} aria-disabled={more === "loading"} className="btn">Show more</button>
              {more === "failed" && <p role="alert" className="text-[17px]">Those didn&rsquo;t load. Try again.</p>}
            </div>
          )}
        </>
      )}
    </div>
  );
}
