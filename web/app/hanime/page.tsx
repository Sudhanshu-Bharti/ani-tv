"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { getJSON } from "./lib";
import { TabTitle } from "../components/tab-title";
import { HanimePoster } from "./poster";
import type { HanimeItem } from "./types";


export default function HanimePage() {
  const [items, setItems] = useState<HanimeItem[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getJSON<HanimeItem[]>("/api/hanime/catalog")
      .then(setItems)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  return (
    <>
      <TabTitle name="Hanime" />
      <div className="wrap pt-8">
        <section>
          <div className="mb-8 flex items-baseline justify-between gap-4">
            <h2>Catalog</h2>
            <Link href="/hanime/browse" className="more">Search</Link>
          </div>
          {loading ? (
            <div className="posters">
              {Array.from({ length: 12 }, (_, i) => (
                <div key={i} className="aspect-[2/3] rounded-[3px] bg-wash" />
              ))}
            </div>
          ) : items.length ? (
            <div className="posters">
              {items.map((it) => <HanimePoster key={it.slug} item={it} />)}
            </div>
          ) : (
            <p className="py-10 text-[18px] text-soft">Could not load catalog. Try refreshing.</p>
          )}
        </section>

      </div>
    </>
  );
}
