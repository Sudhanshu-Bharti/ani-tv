"use client";

import { useState } from "react";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../lib/types";
import { nextEpisode, resumeFraction, useLibrary } from "../lib/use-library";

const PAGE = 48;

export function Episodes({ media, scraped, current }: { media: Media; scraped: ScraperEpisode[] | null; current?: number }) {
  const { library } = useLibrary();
  const [picked, setPicked] = useState<number | null>(null);
  const show = library.shows[media.id];
  const airing = media.nextAiringEpisode;

  const known = new Map((scraped || []).map((e) => [e.number, e]));
  for (const s of media.streamingEpisodes || []) {
    const m = s.title.match(/^Episode (\d+)\s*-\s*(.*)$/);
    if (m && !known.has(+m[1])) known.set(+m[1], { number: +m[1], title: m[2], image: s.thumbnail });
  }
  const count = Math.max(media.episodes || 0, airing?.episode || 0, ...known.keys());
  const active = current ?? nextEpisode(library, media.id);
  const pages = Math.ceil(count / PAGE);
  const page = Math.min(picked ?? Math.floor((active - 1) / PAGE), pages - 1);

  if (!count) {
    return <p className="text-[17px] text-soft">{scraped ? "No episodes are listed for this show yet." : "Loading episodes"}</p>;
  }

  const first = page * PAGE + 1;
  const numbers = Array.from({ length: Math.min(PAGE, count - first + 1) }, (_, i) => first + i);

  return (
    <>
      {pages > 1 && (
        <div className="mb-8 flex flex-wrap gap-2" role="group" aria-label="Episode range">
          {Array.from({ length: pages }, (_, i) => (
            <button key={i} className="chip" aria-pressed={i === page} onClick={() => setPicked(i)}>
              {i * PAGE + 1} to {Math.min((i + 1) * PAGE, count)}
            </button>
          ))}
        </div>
      )}
      <ol className="grid grid-cols-1 gap-x-5 gap-y-8 min-[480px]:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        {numbers.map((n) => {
          const ep = known.get(n);
          const locked = airing && n >= airing.episode;
          const watched = show?.watched.includes(n);
          const done = resumeFraction(show, n);
          const title = ep?.title && !/^episode \d+$/i.test(ep.title) ? ep.title : "";
          const body = (
            <>
              <span
                className={`relative grid aspect-video place-items-center overflow-hidden rounded-2xl bg-wash outline-3 outline-offset-3 transition-[outline-color] duration-150 ${
                  n === active ? "outline-disc" : "outline-transparent group-hover:outline-ink"
                }`}
              >
                <span className="text-[44px] font-bold text-soft">{n}</span>
                {ep?.image && !locked && (
                  <img
                    src={ep.image}
                    alt=""
                    loading="lazy"
                    onError={(e) => (e.currentTarget.style.display = "none")}
                    className={`absolute inset-0 h-full w-full object-cover ${watched ? "opacity-45" : ""}`}
                  />
                )}
                {done > 0 && !watched && (
                  <span className="absolute inset-x-3 bottom-3 h-1.5 overflow-hidden rounded-full bg-(--on-set)/60">
                    <span className="block h-full rounded-full bg-disc" style={{ width: `${done * 100}%` }} />
                  </span>
                )}
              </span>
              <span className="mt-3 flex gap-2 text-[16px] leading-snug">
                <span className="font-bold tabular-nums">{n}</span>
                <span className="line-clamp-2 min-w-0">{title || `Episode ${n}`}</span>
              </span>
              {(locked || n === current || watched) && (
                <span className="mt-1 block text-[14px] text-soft">
                  {locked ? (n === airing.episode ? `Airs ${airDate(airing.airingAt)}` : "Not out yet") : n === current ? "Playing now" : "Watched"}
                </span>
              )}
            </>
          );
          return (
            <li key={n}>
              {locked ? (
                <div className="opacity-75">{body}</div>
              ) : (
                <Link href={`/watch/${media.id}/${n}`} aria-current={n === current ? "page" : undefined} className="group block">
                  {body}
                </Link>
              )}
            </li>
          );
        })}
      </ol>
    </>
  );
}

function airDate(seconds: number) {
  return new Date(seconds * 1000).toLocaleString(undefined, { weekday: "short", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });
}
