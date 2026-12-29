"use client";

import type { Media } from "../lib/types";
import { ShowCard } from "./show-card";

export function CardGrid({ items, title }: { items: Media[]; title?: string }) {
  return (
    <section>
      {title && <h2 className="text-lg font-semibold text-white mb-4">{title}</h2>}
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3">
        {items.map((m) => (
          <ShowCard key={m.id} media={m} />
        ))}
      </div>
    </section>
  );
}
