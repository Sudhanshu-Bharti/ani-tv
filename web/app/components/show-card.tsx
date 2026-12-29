"use client";

import Link from "next/link";
import type { Media } from "../lib/types";

export function ShowCard({ media, rank }: { media: Media; rank?: number }) {
  const title = media.title.english || media.title.romaji;
  const score = media.averageScore ? (media.averageScore / 10).toFixed(1) : null;

  return (
    <Link
      href={`/show/${media.id}`}
      className="group relative block overflow-hidden rounded-xl bg-[#12101a] transition-all duration-300 hover:translate-y-[-4px] hover:shadow-xl hover:shadow-purple-500/10"
    >
      <div className="aspect-[3/4] relative overflow-hidden">
        <img
          src={media.coverImage.large}
          alt={title}
          className="absolute inset-0 w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
          loading="lazy"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-black via-black/30 to-transparent opacity-80" />

        {rank && (
          <div className="absolute -left-1 top-3 font-black text-[52px] leading-none text-white/[0.07] select-none pointer-events-none" style={{ fontFamily: "system-ui" }}>
            {String(rank).padStart(2, "0")}
          </div>
        )}

        {score && (
          <div className="absolute top-2.5 right-2.5 flex items-center gap-1 text-[11px] font-semibold bg-black/50 backdrop-blur-md px-2 py-1 rounded-md border border-white/[0.06]">
            <span className="text-yellow-400">★</span>
            <span className="text-white/90">{score}</span>
          </div>
        )}

        <div className="absolute bottom-0 left-0 right-0 p-3 space-y-1.5">
          <h3 className="text-[13px] font-semibold text-white leading-snug line-clamp-2">{title}</h3>
          <div className="flex items-center gap-1.5 text-[10px] text-white/40">
            {media.format && (
              <span className="bg-white/[0.08] px-1.5 py-px rounded font-medium text-white/50">
                {media.format === "TV_SHORT" ? "Short" : media.format}
              </span>
            )}
            {media.episodes > 0 && <span>{media.episodes} ep</span>}
            {media.genres?.length > 0 && (
              <>
                <span className="text-white/20">·</span>
                <span className="truncate">{media.genres[0]}</span>
              </>
            )}
          </div>
        </div>
      </div>
    </Link>
  );
}
