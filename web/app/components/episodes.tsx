"use client";

import { useState } from "react";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../lib/types";
import { airDate, askFor, infoOf, lastOut, untilAir } from "../lib/media";
import { stamp } from "../lib/motion";
import { findEarly } from "../lib/streams";
import { nextEpisode, resumeFraction, useLibrary } from "../lib/use-library";
import { PenCircle } from "./opensourceui/pen-circle";
import { Icon } from "./typicon";
import { Choice, Meter, Picker } from "./ui";

const PAGE = 48;

export function Episodes({ media, scraped, current }: { media: Media; scraped: ScraperEpisode[] | null; current?: number }) {
  const { library, setWatched } = useLibrary();
  const [ticked, setTicked] = useState(0);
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
  const Ranges = pages > 5 ? Picker : Choice;
  const earlier = Array.from({ length: Math.max(0, ticked - 1) }, (_, i) => i + 1).filter((n) => !show?.watched.includes(n));
  const numbers = Array.from({ length: Math.min(PAGE, count - first + 1) }, (_, i) => first + i);

  return (
    <>
      {pages > 1 && (
        <div className="mb-8">
          <Ranges
            label="Episode range"
            options={Array.from({ length: pages }, (_, i) => ({ value: `${i}`, label: `${i * PAGE + 1} to ${Math.min((i + 1) * PAGE, count)}` }))}
            value={`${page}`}
            onChange={(v) => setPicked(Number(v))}
          />
        </div>
      )}
      <ol className="grid grid-cols-1 gap-x-5 gap-y-5 min-[480px]:grid-cols-2 min-[480px]:gap-y-8 md:grid-cols-3 lg:grid-cols-4">
        {numbers.map((n) => {
          const ep = known.get(n);
          const locked = n > lastOut(media);
          const upNext = locked && n === airing?.episode;
          const watched = show?.watched.includes(n);
          const done = resumeFraction(show, n);
          const title = ep?.title && !/^episode \d+$/i.test(ep.title) ? ep.title : "";
          const body = (
            <>
              <span
                className={`relative grid aspect-video place-items-center max-[479px]:w-28 max-[479px]:shrink-0 overflow-hidden rounded-[3px] outline-3 outline-offset-4 ${locked && !upNext ? "border-2 border-dashed border-line" : "bg-wash"} ${
                  n === active ? "outline-ink" : "outline-transparent group-hover:outline-line"
                }`}
              >
                <span className={`font-title text-[32px] min-[480px]:text-[52px] ${upNext ? "text-ink" : locked ? "text-line" : "text-soft"}`}>{n}</span>
                {upNext && <span className="absolute inset-x-0 bottom-1 text-center text-[13px] font-bold min-[480px]:bottom-3 min-[480px]:text-[15px]">{untilAir(airing.airingAt)}</span>}
                {ep?.image && !locked && (
                  <img
                    src={ep.image}
                    alt=""
                    loading="lazy"
                    onError={(e) => (e.currentTarget.style.display = "none")}
                    className={`absolute inset-0 h-full w-full object-cover transition-[filter] duration-300 ${watched ? "brightness-60 saturate-0" : ""}`}
                  />
                )}
                {done > 0 && !watched && <Meter value={done} className="absolute inset-x-3 bottom-3" />}
              </span>
              <span className="min-w-0 flex-1">
                <span className="flex gap-2.5 text-[17px] leading-snug max-[479px]:text-[16px] min-[480px]:mt-4">
                  <span className="font-title tabular-nums">{n}</span>
                  <span className="line-clamp-2 min-w-0 font-bold">{title || `Episode ${n}`}</span>
                </span>
                {(locked || n === current || watched) && (
                  <span className="mt-1.5 block text-[15px] text-soft">
                    {!locked ? (n === current ? "Playing now" : "Watched") : upNext ? (
                      <>Airs <span className="ml-1.5 inline-block py-2 font-bold text-ink"><PenCircle>{airDate(airing.airingAt)}</PenCircle></span></>
                    ) : "Not out yet"}
                  </span>
                )}
              </span>
            </>
          );
          return (
            <li key={n} className="relative">
              {locked ? (
                <div className="max-[479px]:flex max-[479px]:gap-3.5">{body}</div>
              ) : (
                <Link href={`/watch/${media.id}/${n}`} onPointerDown={() => n !== current && findEarly({ show: askFor(media), ep: n, ...library.settings })} aria-current={n === current ? "page" : undefined} className="group block max-[479px]:flex max-[479px]:gap-3.5 max-[479px]:pr-12">
                  {body}
                </Link>
              )}
              {!locked && (
                <button
                  onClick={(e) => {
                    stamp(e.currentTarget.firstElementChild);
                    setWatched(infoOf(media), [n], !watched);
                    setTicked(watched ? 0 : n);
                  }}
                  aria-pressed={!!watched}
                  aria-label={`Episode ${n} watched`}
                  title={watched ? "Mark as not watched" : "Mark as watched"}
                  className={`give absolute grid h-11 w-11 place-items-center rounded-md max-[479px]:top-[9px] max-[479px]:right-0 min-[480px]:top-2 min-[480px]:right-2 ${
                    watched ? "bg-ink text-room" : "bg-room text-ink max-[479px]:shadow-[inset_0_0_0_2px_var(--line)]"
                  }`}
                >
                  <Icon name="tick" />
                </button>
              )}
              {n === ticked && earlier.length > 0 && (
                <button onClick={() => setWatched(infoOf(media), earlier, true)} className="more arrive">
                  {earlier.length === 1 ? `Mark episode ${earlier[0]} too` : `Mark the ${earlier.length} before it too`}
                </button>
              )}
            </li>
          );
        })}
      </ol>
    </>
  );
}
