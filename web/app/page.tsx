"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import type { Media } from "./lib/types";
import { useLibrary } from "./lib/use-library";
import { CardGrid } from "./components/card-grid";

export default function Home() {
  const [trending, setTrending] = useState<Media[]>([]);
  const { continueWatching, nextEp, library } = useLibrary();

  useEffect(() => {
    fetch("/api/trending")
      .then((r) => r.json())
      .then(setTrending)
      .catch(() => {});
  }, []);

  const cw = continueWatching();
  const hero = trending[0];

  return (
    <div>
      {/* Hero */}
      {hero ? (
        <section className="relative h-[560px] w-full overflow-hidden">
          <img
            src={hero.bannerImage || hero.coverImage.extraLarge || hero.coverImage.large}
            alt=""
            className="absolute inset-0 w-full h-full object-cover scale-105"
          />
          <div className="absolute inset-0 bg-gradient-to-r from-[#06050a] via-[#06050a]/60 to-transparent" />
          <div className="absolute inset-0 bg-gradient-to-t from-[#06050a] via-transparent to-[#06050a]/40" />
          <div className="absolute bottom-0 left-0 right-0 h-32 bg-gradient-to-t from-[#06050a] to-transparent" />

          <div className="relative h-full max-w-[1400px] mx-auto px-6 flex items-end pb-16">
            <div className="max-w-xl space-y-5 animate-in">
              <div className="flex items-center gap-3 text-xs font-medium tracking-wide uppercase">
                <span className="bg-purple-500/90 text-white px-3 py-1 rounded-md backdrop-blur-sm">
                  #1 Trending
                </span>
                {hero.averageScore && (
                  <span className="text-yellow-400/90 flex items-center gap-1">
                    <span>★</span> {(hero.averageScore / 10).toFixed(1)}
                  </span>
                )}
                {hero.format && (
                  <span className="text-white/30">{hero.format}</span>
                )}
                {hero.episodes > 0 && (
                  <span className="text-white/30">{hero.episodes} EP</span>
                )}
              </div>

              <h1 className="text-5xl font-black text-white leading-[1.1] tracking-tight">
                {(hero.title.english || hero.title.romaji).toUpperCase()}
              </h1>

              <p className="text-white/50 text-sm leading-relaxed line-clamp-2 max-w-md">
                {hero.description?.replace(/<[^>]*>/g, "").slice(0, 180)}
              </p>

              <div className="flex items-center gap-2 flex-wrap">
                {hero.genres?.slice(0, 4).map((g) => (
                  <span key={g} className="text-[11px] text-white/35 border border-white/[0.08] px-2.5 py-1 rounded-md">
                    {g}
                  </span>
                ))}
              </div>

              <div className="flex gap-3 pt-2">
                <Link
                  href={`/watch/${hero.id}/1`}
                  className="group bg-white text-black px-7 py-3 rounded-xl font-bold text-sm transition-all hover:bg-white/90 hover:shadow-2xl hover:shadow-white/10 flex items-center gap-2"
                >
                  <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
                    <path d="M8 5v14l11-7z" />
                  </svg>
                  Watch Now
                </Link>
                <Link
                  href={`/show/${hero.id}`}
                  className="bg-white/[0.08] hover:bg-white/[0.12] text-white px-6 py-3 rounded-xl font-medium text-sm transition-all backdrop-blur-sm border border-white/[0.06]"
                >
                  Details
                </Link>
              </div>
            </div>
          </div>
        </section>
      ) : (
        <div className="h-[560px] skeleton" />
      )}

      {/* Content */}
      <div className="max-w-[1400px] mx-auto px-6 space-y-12 pb-16 -mt-4 relative z-10">
        {/* Continue Watching */}
        {cw.length > 0 && (
          <section className="animate-in">
            <div className="flex items-center justify-between mb-5">
              <div className="flex items-center gap-3">
                <div className="w-1 h-5 rounded-full bg-emerald-500" />
                <h2 className="text-lg font-bold text-white tracking-tight">Continue Watching</h2>
                <span className="text-xs text-white/20 bg-white/[0.04] px-2 py-0.5 rounded-md">{cw.length}</span>
              </div>
            </div>
            <div className="scroll-row">
              {cw.map((show) => (
                <Link
                  key={show.id}
                  href={`/watch/${show.id}/${nextEp(show.id)}`}
                  className="group relative block w-[280px] overflow-hidden rounded-xl bg-[#12101a] transition-all duration-300 hover:translate-y-[-2px] hover:shadow-lg hover:shadow-emerald-500/5"
                >
                  <div className="flex gap-3 p-3">
                    <div className="w-[72px] h-[96px] rounded-lg overflow-hidden shrink-0 relative">
                      {show.cover ? (
                        <img src={show.cover} alt={show.title} className="w-full h-full object-cover" loading="lazy" />
                      ) : (
                        <div className="w-full h-full" style={{ background: show.color || "#1a1a2e" }} />
                      )}
                    </div>
                    <div className="flex-1 min-w-0 flex flex-col justify-between py-0.5">
                      <div>
                        <p className="text-sm font-semibold text-white/90 line-clamp-2 leading-snug">{show.title}</p>
                        <p className="text-[11px] text-white/30 mt-1">Episode {nextEp(show.id)}</p>
                      </div>
                      {show.resumeDur > 0 && (
                        <div className="h-1 rounded-full bg-white/[0.06] overflow-hidden">
                          <div
                            className="h-full rounded-full bg-emerald-500/80"
                            style={{ width: `${Math.min(100, (show.resumeAt / show.resumeDur) * 100)}%` }}
                          />
                        </div>
                      )}
                    </div>
                  </div>
                </Link>
              ))}
            </div>
          </section>
        )}

        {/* Trending carousel */}
        {trending.length > 1 && (
          <CardGrid items={trending.slice(1)} title="Trending Now" ranked scroll />
        )}

        {/* Trending grid for more */}
        {trending.length > 8 && (
          <CardGrid items={trending.slice(8)} title="Popular This Season" />
        )}
      </div>
    </div>
  );
}
