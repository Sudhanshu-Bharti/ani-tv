"use client";

import type { Media } from "../lib/types";
import { ShowCard } from "./show-card";

export function CardGrid({
  items,
  title,
  ranked,
  scroll,
}: {
  items: Media[];
  title?: string;
  ranked?: boolean;
  scroll?: boolean;
}) {
  return (
    <section>
      {title && (
        <div className="flex items-center justify-between mb-5">
          <div className="flex items-center gap-3">
            <div className="w-1 h-5 rounded-full bg-purple-500" />
            <h2 className="text-lg font-bold text-white tracking-tight">{title}</h2>
          </div>
        </div>
      )}
      {scroll ? (
        <div className="scroll-row">
          {items.map((m, i) => (
            <div key={m.id} className="w-[160px] sm:w-[180px]">
              <ShowCard media={m} rank={ranked ? i + 1 : undefined} />
            </div>
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
          {items.map((m, i) => (
            <ShowCard key={m.id} media={m} rank={ranked ? i + 1 : undefined} />
          ))}
        </div>
      )}
    </section>
  );
}
