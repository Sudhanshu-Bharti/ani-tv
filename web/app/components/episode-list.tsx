"use client";

import Link from "next/link";
import type { Media } from "../lib/types";
import { useLibrary } from "../lib/use-library";

interface Episode {
  number: number;
  title: string;
  image: string;
}

export function EpisodeList({
  showId,
  episodes,
  media,
  scraperEpisodes,
}: {
  showId: number;
  episodes: number;
  media: Media;
  scraperEpisodes?: Episode[];
}) {
  const { library, nextEp } = useLibrary();
  const show = library.shows[showId];
  const watched = show?.watched || [];
  const next = nextEp(showId);
  const airing = media.nextAiringEpisode;
  const totalEps = episodes || media.episodes || 0;

  const count = scraperEpisodes?.length || totalEps || 12;
  const items = Array.from({ length: count }, (_, i) => {
    const n = i + 1;
    const scraper = scraperEpisodes?.find((e) => e.number === n);
    const streaming = media.streamingEpisodes?.[i];
    const title = scraper?.title || streaming?.title || `Episode ${n}`;
    return { number: n, title };
  });

  return (
    <div className="space-y-0.5 max-h-[500px] overflow-y-auto pr-1">
      {items.map((ep) => {
        const isWatched = watched.includes(ep.number);
        const isNext = ep.number === next;
        const isLocked = airing && ep.number >= airing.episode;
        const airDate = isLocked
          ? new Date(airing.airingAt * 1000).toLocaleDateString()
          : null;

        return (
          <Link
            key={ep.number}
            href={isLocked ? "#" : `/watch/${showId}/${ep.number}`}
            className={`group flex items-center gap-3 px-3 py-2.5 rounded-lg transition-all duration-200 ${
              isLocked
                ? "opacity-30 cursor-not-allowed"
                : "hover:bg-white/[0.04]"
            } ${isNext ? "bg-purple-500/[0.08] border border-purple-500/20" : "border border-transparent"}`}
            onClick={(e) => isLocked && e.preventDefault()}
          >
            <span className={`text-xs w-7 text-right tabular-nums font-mono ${isNext ? "text-purple-400 font-semibold" : "text-white/25"}`}>
              {String(ep.number).padStart(2, "0")}
            </span>
            <span className="flex-1 text-sm text-white/70 truncate group-hover:text-white/90 transition-colors">
              {ep.title}
            </span>
            {isWatched && (
              <span className="text-[10px] text-emerald-400/70 font-medium">DONE</span>
            )}
            {isNext && !isLocked && (
              <span className="text-[10px] bg-purple-500/80 text-white px-2 py-0.5 rounded font-semibold tracking-wide">
                UP NEXT
              </span>
            )}
            {isLocked && (
              <span className="text-[10px] text-white/20 font-mono">{airDate}</span>
            )}
          </Link>
        );
      })}
    </div>
  );
}
