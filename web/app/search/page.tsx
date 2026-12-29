"use client";

import { useState, useRef, useCallback, useEffect } from "react";
import type { Media } from "../lib/types";
import { CardGrid } from "../components/card-grid";

const GENRES = [
  "Action", "Adventure", "Comedy", "Drama", "Ecchi", "Fantasy",
  "Horror", "Mahou Shoujo", "Mecha", "Music", "Mystery", "Psychological",
  "Romance", "Sci-Fi", "Slice of Life", "Sports", "Supernatural",
];

function recentSeasons(): { label: string; season: string; year: number }[] {
  const seasons = ["WINTER", "SPRING", "SUMMER", "FALL"];
  const now = new Date();
  const month = now.getMonth();
  let idx = month < 3 ? 0 : month < 6 ? 1 : month < 9 ? 2 : 3;
  let year = now.getFullYear();
  const out: { label: string; season: string; year: number }[] = [];
  for (let i = 0; i < 8; i++) {
    out.push({ label: `${seasons[idx]} ${year}`, season: seasons[idx], year });
    idx--;
    if (idx < 0) {
      idx = 3;
      year--;
    }
  }
  return out;
}

export default function SearchPage() {
  const [query, setQuery] = useState("");
  const [genre, setGenre] = useState("");
  const [season, setSeason] = useState("");
  const [year, setYear] = useState("");
  const [results, setResults] = useState<Media[]>([]);
  const [loading, setLoading] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(null);
  const seasons = recentSeasons();

  const doSearch = useCallback(
    (q: string, g: string, s: string, y: string) => {
      if (!q && !g && !s) {
        setResults([]);
        return;
      }
      setLoading(true);
      const params = new URLSearchParams();
      if (q) params.set("q", q);
      if (g) params.set("genre", g);
      if (s) params.set("season", s);
      if (y) params.set("year", y);
      fetch(`/api/search?${params}`)
        .then((r) => r.json())
        .then(setResults)
        .catch(() => setResults([]))
        .finally(() => setLoading(false));
    },
    [],
  );

  const scheduleSearch = useCallback(
    (q: string, g: string, s: string, y: string) => {
      if (timer.current) clearTimeout(timer.current);
      timer.current = setTimeout(() => doSearch(q, g, s, y), 400);
    },
    [doSearch],
  );

  useEffect(() => () => { if (timer.current) clearTimeout(timer.current); }, []);

  const handleQuery = (v: string) => {
    setQuery(v);
    scheduleSearch(v, genre, season, year);
  };
  const handleGenre = (v: string) => {
    setGenre(v);
    doSearch(query, v, season, year);
  };
  const handleSeason = (v: string) => {
    const entry = seasons.find((s) => s.label === v);
    setSeason(entry?.season || "");
    setYear(entry ? String(entry.year) : "");
    doSearch(query, genre, entry?.season || "", entry ? String(entry.year) : "");
  };

  return (
    <div className="max-w-[1400px] mx-auto px-6 pt-24 pb-12 space-y-8">
      <div className="space-y-1">
        <h1 className="text-3xl font-bold text-white tracking-tight">Browse</h1>
        <p className="text-sm text-white/30">Search anime by name, genre, or season</p>
      </div>

      <div className="flex flex-col sm:flex-row gap-3">
        <div className="relative flex-1">
          <svg className="absolute left-4 top-1/2 -translate-y-1/2 w-4 h-4 text-white/20" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
          <input
            type="text"
            placeholder="Search anime..."
            value={query}
            onChange={(e) => handleQuery(e.target.value)}
            className="w-full bg-white/[0.04] border border-white/[0.06] rounded-xl pl-11 pr-4 py-3.5 text-white placeholder-white/20 focus:outline-none focus:border-purple-500/40 focus:bg-white/[0.06] transition-all text-sm"
            autoFocus
          />
        </div>
        <select
          value={genre}
          onChange={(e) => handleGenre(e.target.value)}
          className="bg-white/[0.04] border border-white/[0.06] rounded-xl px-4 py-3.5 text-white/60 focus:outline-none focus:border-purple-500/40 cursor-pointer text-sm"
        >
          <option value="">All Genres</option>
          {GENRES.map((g) => (
            <option key={g} value={g}>{g}</option>
          ))}
        </select>
        <select
          value={seasons.find((s) => s.season === season && String(s.year) === year)?.label || ""}
          onChange={(e) => handleSeason(e.target.value)}
          className="bg-white/[0.04] border border-white/[0.06] rounded-xl px-4 py-3.5 text-white/60 focus:outline-none focus:border-purple-500/40 cursor-pointer text-sm"
        >
          <option value="">All Seasons</option>
          {seasons.map((s) => (
            <option key={s.label} value={s.label}>{s.label}</option>
          ))}
        </select>
      </div>

      {loading && (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
          {Array.from({ length: 12 }).map((_, i) => (
            <div key={i} className="aspect-[3/4] skeleton" />
          ))}
        </div>
      )}
      {!loading && results.length === 0 && !query && !genre && !season && (
        <div className="text-center py-24">
          <div className="text-white/[0.06] text-7xl mb-4">
            <svg className="w-16 h-16 mx-auto" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
          <p className="text-white/20 text-sm">Search for an anime or browse by genre and season</p>
        </div>
      )}
      {!loading && results.length === 0 && (query || genre || season) && (
        <div className="text-center py-24">
          <p className="text-white/20 text-sm">No results found</p>
        </div>
      )}
      {results.length > 0 && <CardGrid items={results} />}
    </div>
  );
}
