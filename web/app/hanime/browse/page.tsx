"use client";

import { Suspense, useEffect, useRef, useState } from "react";
import { useSearchParams } from "next/navigation";
import { getJSON } from "../lib";
import { HanimePoster, PosterGhosts } from "../poster";
import { TabTitle } from "../../components/tab-title";
import type { HanimeItem } from "../types";

export default function HanimeBrowse() {
  return (
    <>
      <TabTitle name="Browse" />
      <Suspense>
        <Browse />
      </Suspense>
    </>
  );
}

function Browse() {
  const params = useSearchParams();
  const [query, setQuery] = useState(params.get("q") || "");
  const [results, setResults] = useState<HanimeItem[] | null>(null);
  const field = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!matchMedia("(hover: hover)").matches) return;
    if (!params.get("q")) field.current?.focus({ preventScroll: true });
  }, [params]);

  useEffect(() => {
    let stale = false;
    const timer = setTimeout(() => {
      const q = query.trim();
      if (q) {
        window.history.replaceState(null, "", `/hanime/browse?q=${encodeURIComponent(q)}`);
        getJSON<HanimeItem[]>(`/api/hanime/search?q=${encodeURIComponent(q)}`)
          .then((ms) => !stale && setResults(ms))
          .catch(() => !stale && setResults([]));
      } else {
        window.history.replaceState(null, "", "/hanime/browse");
        getJSON<HanimeItem[]>("/api/hanime/search")
          .then((ms) => !stale && setResults(ms))
          .catch(() => !stale && setResults([]));
      }
    }, 350);
    return () => { clearTimeout(timer); stale = true; };
  }, [query]);

  return (
    <div className="wrap pt-6 max-sm:pt-0">
      <h1 className="sr-only">Browse hanime</h1>
      <div className="finder">
      <label className="block border-b-4 border-ink sm:focus-within:border-b-8">
        <span className="sr-only">Search by title</span>
        <input
          ref={field}
          type="search"
          enterKeyHint="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search"
          className="h-[1.5em] w-full bg-transparent font-title text-[28px] sm:text-[clamp(32px,7vw,100px)] tracking-[-0.04em] placeholder:text-ink placeholder:opacity-45 focus-visible:outline-none"
        />
      </label>
      </div>

      <div className="mt-16 mb-8 max-sm:mt-5 max-sm:mb-4">
        <h2>{query.trim() ? `Results for "${query.trim()}"` : "All"}</h2>
      </div>

      {results?.length === 0 ? (
        <div className="py-10">
          <p className="text-[20px]">Nothing matches that.</p>
          {query && <button onClick={() => setQuery("")} className="btn mt-6">Clear search</button>}
        </div>
      ) : (
        <div className="posters">
          {results ? results.map((it) => <HanimePoster key={it.slug} item={it} />) : <PosterGhosts count={12} />}
        </div>
      )}
    </div>
  );
}
