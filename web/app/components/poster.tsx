import { ViewTransition, type CSSProperties, type ReactNode } from "react";
import type { Media } from "../lib/types";
import { coverOf, episodesOf, scoreOf, smaller, titleOf } from "../lib/media";
import { ShowLink } from "./show-link";

interface PosterProps {
  id: number;
  title: string;
  cover: string;
  color?: string;
  onShelf?: boolean;
  children?: ReactNode;
}

/** `onShelf`: this show is, or may yet be, higher up the page, and only one of them may carry its cover to the next page. */
export function Poster({ id, title, cover, color, onShelf, children }: PosterProps) {
  const name = onShelf ? undefined : `cover-${id}`;
  return (
    <ShowLink id={id} className="group block min-w-0">
      <span className="case" style={color ? ({ "--tape": color } as CSSProperties) : undefined}>
        <span className="case-box">
          <ViewTransition key={name} name={name} share="tape-out" default="none">
            {/* Phones say 100px, less than it is, so their sharp screens settle for the 230 pixel copy. */}
            <img src={smaller(cover, "medium")} srcSet={`${smaller(cover, "medium")} 230w, ${cover} 460w`} sizes="(width < 640px) 100px, 210px" alt="" loading="lazy" />
          </ViewTransition>
        </span>
      </span>
      <h3 className="mt-4 line-clamp-2 text-[17px] max-sm:mt-2.5 max-sm:text-[14px] leading-snug font-bold group-hover:underline group-hover:decoration-2 group-hover:underline-offset-4">{title}</h3>
      {children}
    </ShowLink>
  );
}

export function MediaPoster({ media, onShelf }: { media: Media; onShelf?: boolean }) {
  const score = scoreOf(media);
  return (
    <Poster id={media.id} title={titleOf(media.title)} cover={coverOf(media)} color={media.coverImage.color} onShelf={onShelf}>
      <p className="mt-1 flex justify-between gap-3 text-[15px] text-soft max-sm:text-[13px]">
        <span className="truncate">{episodesOf(media)}</span>
        {score && <span className="shrink-0 font-bold" aria-label={`Rated ${score} out of 10`}>{score}</span>}
      </p>
    </Poster>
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
