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

  return (
    <div className="space-y-8">
      {cw.length > 0 && (
        <section>
          <h2 className="text-lg font-semibold text-white mb-4">Continue Watching</h2>
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3">
            {cw.map((show) => (
              <Link
                key={show.id}
                href={`/watch/${show.id}/${nextEp(show.id)}`}
                className="group relative block overflow-hidden rounded-lg bg-white/5 transition-transform duration-200 hover:scale-[1.03]"
              >
                <div className="aspect-[2/3] relative">
                  {show.cover ? (
                    <img src={show.cover} alt={show.title} className="absolute inset-0 w-full h-full object-cover" loading="lazy" />
                  ) : (
                    <div className="absolute inset-0" style={{ background: show.color || "#1a1a2e" }} />
                  )}
                  <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent" />
                  <div className="absolute bottom-0 left-0 right-0 p-3">
                    <p className="text-sm font-medium text-white line-clamp-2">{show.title}</p>
                    <p className="text-xs text-gray-400 mt-1">Episode {nextEp(show.id)}</p>
                    {show.resumeDur > 0 && (
                      <div className="mt-1.5 h-0.5 rounded-full bg-white/20">
                        <div
                          className="h-full rounded-full bg-purple-500"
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
      {trending.length > 0 && <CardGrid items={trending} title="Trending" />}
    </div>
  );
}
