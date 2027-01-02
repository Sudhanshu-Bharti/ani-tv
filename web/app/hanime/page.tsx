"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { getJSON } from "./lib";
import { useHanimeHistory } from "./use-history";
import { TabTitle } from "../components/tab-title";
import { HanimePoster, PosterGhosts } from "./poster";
import { Icon } from "../components/typicon";
import type { HanimeRow } from "./types";

export default function HanimePage() {
  const [rows, setRows] = useState<HanimeRow[] | null>(null);
  const [failed, setFailed] = useState(false);
  const { watching } = useHanimeHistory();

  const load = () => {
    setFailed(false);
    getJSON<HanimeRow[]>("/api/hanime/catalog").then(setRows).catch(() => setFailed(true));
  };
  useEffect(load, []);

  const hero = rows?.[0]?.items[0];

  return (
    <>
      <TabTitle name="Hanime" />

      {hero && (
        <section className="wrap mt-6 max-sm:mt-2">
          <Link href={`/hanime/watch/${hero.slug}`} className="group relative block overflow-hidden rounded-md bg-black">
            <img
              src={hero.cover_url}
              alt=""
              className="aspect-[4/5] w-full sm:aspect-[21/9] object-cover opacity-60 transition-transform duration-500 group-hover:scale-105"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/30 to-transparent" />
            <div className="absolute inset-x-0 bottom-0 p-6 sm:p-10">
              <p className="text-[13px] font-bold tracking-widest text-white/60 uppercase">{rows?.[0].title}</p>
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
        <section className="wrap mt-16 max-sm:mt-10">
          <h2 className="mb-8 max-sm:mb-4">Continue watching</h2>
          <div className="posters rail">
            {watching.map((e) => (
              <HanimePoster key={e.slug} item={{ slug: e.slug, name: e.title, cover_url: e.cover }} progress={e.duration > 0 ? e.position / e.duration : 0} />
            ))}
          </div>
        </section>
      )}

      {failed ? (
        <section className="wrap mt-16 py-10">
          <p className="text-[20px]">The shelf didn&rsquo;t load.</p>
          <button onClick={load} className="btn mt-6">Try again</button>
        </section>
      ) : !rows ? (
        <section className="wrap mt-16 max-sm:mt-10" role="status" aria-label="Loading">
          <div className="posters rail"><PosterGhosts count={12} /></div>
        </section>
      ) : (
        rows.map((row, i) => (
          <section key={row.title} className="wrap mt-16 max-sm:mt-10">
            <div className="mb-8 max-sm:mb-4 flex items-baseline justify-between gap-4">
              <h2>{row.title}</h2>
              {i === 0 && <Link href="/hanime/browse" className="more">Search</Link>}
            </div>
            <div className="posters rail">
              {row.items.filter((it) => it !== hero).map((it) => <HanimePoster key={it.slug} item={it} />)}
            </div>
          </section>
        ))
      )}
    </>
  );
}
