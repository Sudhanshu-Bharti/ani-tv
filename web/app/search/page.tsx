"use client";

import { Suspense, useEffect, useState } from "react";
import { useSearchParams } from "next/navigation";
import type { Media } from "../lib/types";
import { recentSeasons } from "../lib/seasons";
import { MediaPoster, PosterGhosts } from "../components/poster";

const GENRES = [
  "Action", "Adventure", "Comedy", "Drama", "Ecchi", "Fantasy",
  "Horror", "Mahou Shoujo", "Mecha", "Music", "Mystery", "Psychological",
  "Romance", "Sci-Fi", "Slice of Life", "Sports", "Supernatural",
];

export default function SearchPage() {
  return (
    <Suspense>
      <Browse />
    </Suspense>
  );
}

function Browse() {
  const params = useSearchParams();
  const seasons = recentSeasons();
  const [query, setQuery] = useState(params.get("q") || "");
  const [genre, setGenre] = useState(params.get("genre") || "");
  const [when, setWhen] = useState(params.get("season") ? `${params.get("season")} ${params.get("year")}` : "");
  const [results, setResults] = useState<Media[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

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

  useEffect(() => {
    const abort = new AbortController();
    const timer = setTimeout(() => {
      window.history.replaceState(null, "", qs ? `/search?${qs}` : "/search");
      setResults(null);
      setFailed(false);
      fetch(`/api/search?${qs}`, { signal: abort.signal })
        .then((r) => {
          if (!r.ok) throw new Error(`${r.status}`);
          return r.json();
        })
        .then((ms) => setResults(ms || []))
        .catch(() => !abort.signal.aborted && setFailed(true));
    }, 350);
    return () => {
      clearTimeout(timer);
      abort.abort();
    };
  }, [qs, attempt]);

  const clear = () => {
    setQuery("");
    setGenre("");
    setWhen("");
  };

  return (
    <div className="wrap pt-6 pb-24">
      <h1 className="sr-only">Browse anime</h1>
      <label className="flex h-[72px] items-center gap-4 rounded-full border-2 border-ink px-6 focus-within:outline-3 focus-within:outline-offset-3 focus-within:outline-ink sm:h-20 sm:px-8">
        <svg viewBox="0 0 24 24" className="h-6 w-6 shrink-0" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" aria-hidden>
          <circle cx="10.5" cy="10.5" r="7" />
          <path d="m16 16 5 5" />
        </svg>
        <span className="sr-only">Search by title</span>
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search by title"
          className="h-full min-w-0 flex-1 bg-transparent text-[20px] font-bold placeholder:font-medium placeholder:text-soft focus-visible:outline-none sm:text-[26px]"
        />
      </label>

      <div className="-mx-5 mt-6 flex gap-2 overflow-x-auto px-5 py-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:overflow-visible sm:px-0" role="group" aria-label="Genre">
        {GENRES.map((g) => (
          <button key={g} className="chip" aria-pressed={genre === g} onClick={() => setGenre(genre === g ? "" : g)}>
            {g}
          </button>
        ))}
      </div>

      <div className="mt-12 mb-6 flex flex-wrap items-center justify-between gap-4">
        <h2 className="text-[32px]">{q ? `Results for “${q}”` : genre ? `Popular ${genre.toLowerCase()}` : "Most popular"}</h2>
        <select aria-label="Season" value={when} onChange={(e) => setWhen(e.target.value)} className="chip pr-3 [&>option]:bg-sky">
          <option value="">Any season</option>
          {seasons.map((s) => (
            <option key={s.label} value={`${s.season} ${s.year}`}>{s.label}</option>
          ))}
        </select>
      </div>

      {failed ? (
        <div className="py-16">
          <p className="text-[20px]">The search didn&rsquo;t load. Check your connection and try again.</p>
          <button onClick={() => setAttempt((n) => n + 1)} className="btn mt-6">Try again</button>
        </div>
      ) : results?.length === 0 ? (
        <div className="py-16">
          <p className="text-[20px]">Nothing matches that. Try the Japanese title, or drop a filter.</p>
          <button onClick={clear} className="btn mt-6">Clear search</button>
        </div>
      ) : (
        <div className="posters">
          {results ? results.map((m) => <MediaPoster key={m.id} media={m} />) : <PosterGhosts count={12} />}
        </div>
      )}
    </div>
  );
}
