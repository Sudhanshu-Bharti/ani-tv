"use client";

import { useRef } from "react";
import { ReachLink } from "./reach-link";
import { Icon } from "./typicon";
import type { Library, LibraryShow } from "../lib/types";
import { smaller } from "../lib/media";
import { takeOut } from "../lib/motion";
import { nextEpisode, resumeFraction, useLibrary } from "../lib/use-library";

/** A tape left in the machine: its reels show how far through the episode you got. */
export function Cassette({ show, library }: { show: LibraryShow; library: Library }) {
  const { stopWatching } = useLibrary();
  const box = useRef<HTMLDivElement>(null);
  const ep = nextEpisode(library, show.id);
  const done = resumeFraction(show, ep);
  const left = done ? Math.max(1, Math.round((show.resumeDur - show.resumeAt) / 60)) : 0;
  return (
    <div ref={box} className="relative">
      <ReachLink href={`/watch/${show.id}/${ep}`} className="cassette" style={{ "--tape": show.color || "var(--show)" } as React.CSSProperties}>
        <span className="flex gap-3 rounded-md bg-[#fffdf7] p-3 text-[#1a1410]">
          {show.cover && <img src={smaller(show.cover, "medium")} alt="" loading="lazy" className="h-20 w-14 shrink-0 rounded-[2px] object-cover" />}
          <span className="flex min-w-0 flex-1 flex-col justify-between">
            <span className="line-clamp-2 pr-9 font-title text-[18px] leading-tight">{show.title}</span>
            <span className="border-t-2 border-[#1a1410]/25 pt-1.5 text-[15px] font-bold">
              Episode {ep}{left ? `, ${left} min left` : show.total ? ` of ${show.total}` : ""}
            </span>
          </span>
        </span>
        <svg viewBox="0 0 300 92" className="mt-3 block w-full" aria-hidden>
          <rect x="44" y="4" width="212" height="84" rx="10" fill="#0c0a0d" stroke="#fff" strokeOpacity="0.16" />
          <Reel x={94} r={37 - 15 * done} />
          <Reel x={206} r={22 + 15 * done} />
          <circle cx="18" cy="46" r="6" fill="#0c0a0d" stroke="#fff" strokeOpacity="0.2" />
          <circle cx="282" cy="46" r="6" fill="#0c0a0d" stroke="#fff" strokeOpacity="0.2" />
        </svg>
      </ReachLink>
      <button
        onClick={() => takeOut(box.current, () => stopWatching(show.id))}
        aria-label={`Remove ${show.title} from Continue watching`}
        title="Remove"
        className="absolute top-3 right-3 grid h-11 w-11 place-items-center rounded-md text-[#1a1410] hover:bg-black/10 focus-visible:!outline-[#1a1410]"
      >
        <Icon name="times" />
      </button>
    </div>
  );
}

function Reel({ x, r }: { x: number; r: number }) {
  return (
    <>
      <circle cx={x} cy="46" r={r} fill="oklch(from var(--tape) 0.5 min(c, 0.14) h)" />
      <circle cx={x} cy="46" r={r - 4} fill="none" stroke="#000" strokeOpacity="0.22" />
      <g className="hub">
        <circle cx={x} cy="46" r="15" fill="#f4efe8" />
        {[0, 60, 120].map((a) => (
          <path key={a} d={`M${x - 12} 46h24`} stroke="#0c0a0d" strokeWidth="4" transform={`rotate(${a} ${x} 46)`} />
        ))}
        <circle cx={x} cy="46" r="6" fill="#0c0a0d" />
      </g>
    </>
  );
}
