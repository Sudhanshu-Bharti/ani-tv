"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { getJSON } from "./lib";
import { useHanimeHistory } from "./use-history";
import { TabTitle } from "../components/tab-title";
import { HanimePoster, PosterGhosts } from "./poster";
import { Icon } from "../components/typicon";
import type { HanimeItem } from "./types";

export default function HanimePage() {
  const [items, setItems] = useState<HanimeItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(0);
  const [hasMore, setHasMore] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const { watching } = useHanimeHistory();

  useEffect(() => {
    getJSON<HanimeItem[]>("/api/hanime/catalog?page=0")
      .then((ms) => {
        setItems(ms);
        setHasMore(ms.length >= 24);
      })
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  const loadMore = () => {
    const next = page + 1;
    setLoadingMore(true);
    getJSON<HanimeItem[]>(`/api/hanime/catalog?page=${next}`)
      .then((ms) => {
        setItems((prev) => [...prev, ...ms]);
        setHasMore(ms.length >= 24);
        setPage(next);
      })
      .catch(() => {})
      .finally(() => setLoadingMore(false));
  };

  const hero = items[0];
  const trending = items.slice(1, 7);
  const rest = items.slice(7);

  return (
    <>
      <TabTitle name="Hanime" />

      {hero && (
        <section className="wrap mt-6">
          <Link href={`/hanime/watch/${hero.slug}`} className="group relative block overflow-hidden rounded-md bg-black">
            <img
              src={hero.cover_url}
              alt=""
              className="aspect-[21/9] w-full object-cover opacity-60 transition-transform duration-500 group-hover:scale-105"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/30 to-transparent" />
            <div className="absolute inset-x-0 bottom-0 p-6 sm:p-10">
              <p className="text-[13px] font-bold tracking-widest text-white/60 uppercase">Latest</p>
              <h1 className="mt-2 max-w-lg text-[clamp(24px,4vw,48px)] leading-[1.1] font-bold text-white">{hero.name}</h1>
              <span className="mt-4 inline-flex items-center gap-2 rounded-sm bg-white px-5 py-2.5 text-[15px] font-bold text-black transition-transform group-hover:scale-105">
                <Icon name="play" className="-ml-1 h-5 w-5" />
                Watch now
              </span>
            </div>
          </Link>
        </section>
      )}

      {watching.length > 0 && (
        <section className="wrap mt-16">
          <h2 className="mb-8">Continue watching</h2>
          <div className="posters">
            {watching.map((e) => (
              <HanimePoster key={e.slug} item={{ slug: e.slug, name: e.title, cover_url: e.cover }} progress={e.duration > 0 ? e.position / e.duration : 0} />
            ))}
          </div>
        </section>
      )}

      {loading ? (
        <section className="wrap mt-16">
          <div className="posters"><PosterGhosts count={12} /></div>
        </section>
      ) : items.length > 1 ? (
        <>
          {trending.length > 0 && (
            <section className="wrap mt-16">
              <h2 className="mb-8">Trending</h2>
              <div className="posters">
                {trending.map((it) => <HanimePoster key={it.slug} item={it} />)}
              </div>
            </section>
          )}

          <section className="wrap mt-16">
            <div className="mb-8 flex items-baseline justify-between gap-4">
              <h2>New uploads</h2>
              <Link href="/hanime/browse" className="more">Search</Link>
            </div>
            <div className="posters">
              {rest.map((it) => <HanimePoster key={it.slug} item={it} />)}
            </div>
            {hasMore && (
              <div className="mt-12 text-center">
                <button onClick={loadMore} disabled={loadingMore} className="btn">
                  {loadingMore ? "Loading..." : "Load more"}
                </button>
              </div>
            )}
          </section>
        </>
      ) : (
        <section className="wrap mt-16">
          <p className="py-10 text-[18px] text-soft">Could not load catalog. Try refreshing.</p>
        </section>
      )}
    </>
  );
}
