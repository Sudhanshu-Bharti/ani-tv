import Link from "next/link";
import type { HanimeItem } from "./types";

export function HanimePoster({ item }: { item: HanimeItem }) {
  return (
    <Link href={`/hanime/watch/${item.slug}`} className="group block min-w-0">
      <span className="case">
        <span className="case-box">
          <img src={item.cover_url} alt="" loading="lazy" />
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
