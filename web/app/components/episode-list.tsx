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
    <div className="space-y-1 max-h-[500px] overflow-y-auto pr-1">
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
            className={`flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors ${
              isLocked
                ? "opacity-50 cursor-not-allowed"
                : "hover:bg-white/5"
            } ${isNext ? "bg-purple-500/10 border border-purple-500/30" : ""}`}
            onClick={(e) => isLocked && e.preventDefault()}
          >
            <span className="text-sm text-gray-500 w-8 text-right tabular-nums">
              {ep.number}
            </span>
            <span className="flex-1 text-sm text-gray-200 truncate">
              {ep.title}
            </span>
            {isWatched && <span className="text-green-500 text-xs">✓</span>}
            {isNext && !isLocked && (
              <span className="text-xs bg-purple-500 text-white px-1.5 py-0.5 rounded">
                ▶ Next
              </span>
            )}
            {isLocked && (
              <span className="text-xs text-gray-500">🔒 {airDate}</span>
            )}
          </Link>
        );
      })}
    </div>
  );
}
