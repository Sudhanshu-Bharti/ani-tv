import Link from "next/link";
import type { Media } from "../lib/types";
import { episodesOf, scoreOf, titleOf } from "../lib/media";

export function Poster({
  href,
  title,
  cover,
  color,
  children,
}: {
  href: string;
  title: string;
  cover: string;
  color?: string;
  children?: React.ReactNode;
}) {
  return (
    <Link href={href} className="group block min-w-0">
      <div
        className="aspect-[5/7] overflow-hidden rounded-2xl bg-wash outline-3 outline-offset-3 outline-transparent transition-[outline-color] duration-150 group-hover:outline-ink"
        style={color ? { background: color } : undefined}
      >
        {cover && <img src={cover} alt="" loading="lazy" className="h-full w-full object-cover" />}
      </div>
      <h3 className="mt-3 line-clamp-2 text-[16px] leading-snug font-bold">{title}</h3>
      {children}
    </Link>
  );
}

export function MediaPoster({ media }: { media: Media }) {
  const score = scoreOf(media);
  return (
    <Poster
      href={`/show/${media.id}`}
      title={titleOf(media.title)}
      cover={media.coverImage.extraLarge || media.coverImage.large}
      color={media.coverImage.color}
    >
      <p className="mt-1 flex justify-between gap-3 text-[14px] text-soft">
        <span className="truncate">{episodesOf(media)}</span>
        {score && <span className="shrink-0" aria-label={`Rated ${score} out of 10`}>★ {score}</span>}
      </p>
    </Poster>
  );
}

export function PosterGhosts({ count }: { count: number }) {
  return Array.from({ length: count }, (_, i) => (
    <div key={i} aria-hidden>
      <div className="aspect-[5/7] rounded-2xl bg-wash" />
      <div className="mt-3 h-4 w-3/4 rounded-full bg-wash" />
    </div>
  ));
}
