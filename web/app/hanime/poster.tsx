import Link from "next/link";
import type { HanimeItem } from "./types";

export function HanimePoster({ item, progress }: { item: HanimeItem; progress?: number }) {
  return (
    <Link href={`/hanime/watch/${item.slug}`} className="group block min-w-0">
      <span className="case">
        <span className="case-box">
          <img src={item.cover_url} alt="" loading="lazy" />
          {progress != null && progress > 0 && (
            <span className="absolute inset-x-0 bottom-0 h-1 bg-white/20">
              <span className="block h-full bg-accent" style={{ width: `${Math.round(progress * 100)}%` }} />
            </span>
          )}
        </span>
      </span>
      <h3 className="mt-4 line-clamp-2 text-[17px] leading-snug font-bold group-hover:underline group-hover:decoration-2 group-hover:underline-offset-4">
        {item.name}
      </h3>
    </Link>
  );
}

export function PosterGhosts({ count }: { count: number }) {
  return Array.from({ length: count }, (_, i) => (
    <div key={i} aria-hidden>
      <div className="aspect-[5/7] rounded-[3px] bg-wash" />
      <div className="mt-4 h-4 w-3/4 rounded-[3px] bg-wash" />
    </div>
  ));
}
