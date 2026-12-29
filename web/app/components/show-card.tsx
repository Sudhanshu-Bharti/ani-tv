"use client";

import Link from "next/link";
import type { Media } from "../lib/types";

export function ShowCard({ media }: { media: Media }) {
  const title = media.title.english || media.title.romaji;
  const score = media.averageScore ? (media.averageScore / 10).toFixed(1) : null;

  return (
    <Link
      href={`/show/${media.id}`}
      className="group relative block overflow-hidden rounded-lg bg-white/5 transition-transform duration-200 hover:scale-[1.03]"
    >
      <div className="aspect-[2/3] relative">
        <img
          src={media.coverImage.large}
          alt={title}
          className="absolute inset-0 w-full h-full object-cover"
          loading="lazy"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent opacity-0 group-hover:opacity-100 transition-opacity" />
        <div className="absolute bottom-0 left-0 right-0 p-3 translate-y-2 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all">
          <p className="text-sm font-medium text-white line-clamp-2">{title}</p>
          <div className="flex gap-1 mt-1 flex-wrap">
            {media.genres.slice(0, 2).map((g) => (
              <span key={g} className="text-[10px] px-1.5 py-0.5 rounded bg-white/20 text-gray-300">
                {g}
              </span>
            ))}
          </div>
        </div>
      </div>
      {score && (
        <div className="absolute top-2 right-2 text-xs font-medium bg-black/60 backdrop-blur-sm px-1.5 py-0.5 rounded text-yellow-400">
          ★ {score}
        </div>
      )}
    </Link>
  );
}
