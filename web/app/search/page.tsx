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
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row gap-3">
        <input
          type="text"
          placeholder="Search anime..."
          value={query}
          onChange={(e) => handleQuery(e.target.value)}
          className="flex-1 bg-white/5 border border-white/10 rounded-lg px-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-purple-500 transition-colors"
          autoFocus
        />
        <select
          value={genre}
          onChange={(e) => handleGenre(e.target.value)}
          className="bg-white/5 border border-white/10 rounded-lg px-3 py-2.5 text-gray-300 focus:outline-none focus:border-purple-500"
        >
          <option value="">Any genre</option>
          {GENRES.map((g) => (
            <option key={g} value={g}>{g}</option>
          ))}
        </select>
        <select
          value={seasons.find((s) => s.season === season && String(s.year) === year)?.label || ""}
          onChange={(e) => handleSeason(e.target.value)}
          className="bg-white/5 border border-white/10 rounded-lg px-3 py-2.5 text-gray-300 focus:outline-none focus:border-purple-500"
        >
          <option value="">Any season</option>
          {seasons.map((s) => (
            <option key={s.label} value={s.label}>{s.label}</option>
          ))}
        </select>
      </div>

      {loading && <p className="text-gray-500 text-sm">Searching...</p>}
      {!loading && results.length === 0 && !query && !genre && !season && (
        <p className="text-gray-500 text-center py-16">
          Search for an anime or browse by genre and season.
        </p>
      )}
      {!loading && results.length === 0 && (query || genre || season) && (
        <p className="text-gray-500 text-center py-16">No results found.</p>
      )}
      {results.length > 0 && <CardGrid items={results} />}
    </div>
  );
}
