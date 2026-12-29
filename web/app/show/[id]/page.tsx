"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import type { Media } from "../../lib/types";
import { useLibrary } from "../../lib/use-library";
import { EpisodeList } from "../../components/episode-list";

interface ScraperEpisode {
  number: number;
  title: string;
  image: string;
}

export default function ShowPage() {
  const params = useParams();
  const router = useRouter();
  const id = Number(params.id);
  const [media, setMedia] = useState<Media | null>(null);
  const [episodes, setEpisodes] = useState<ScraperEpisode[]>([]);
  const [expanded, setExpanded] = useState(false);
  const { toggleWatchLater, isInWatchLater, nextEp, library } = useLibrary();
  const [dub, setDub] = useState(library.settings.dub);

  useEffect(() => {
    fetch(`/api/show/${id}`)
      .then((r) => r.json())
      .then((data: Media) => {
        setMedia(data);
        const q = data.title.romaji || data.title.english;
        fetch(`/api/episodes?q=${encodeURIComponent(q)}&id=${id}`)
          .then((r) => r.json())
          .then(setEpisodes)
          .catch(() => {});
      })
      .catch(() => {});
  }, [id]);

  if (!media) {
    return (
      <div className="flex items-center justify-center py-32">
        <div className="animate-pulse text-gray-500">Loading...</div>
      </div>
    );
  }

  const title = media.title.english || media.title.romaji;
  const subtitle = media.title.english && media.title.romaji !== media.title.english ? media.title.romaji : "";
  const score = media.averageScore ? (media.averageScore / 10).toFixed(1) : null;
  const inList = isInWatchLater(id);
  const next = nextEp(id);

  const prequel = media.relations?.edges?.find((e) => e.relationType === "PREQUEL" && e.node.type === "ANIME");
  const sequel = media.relations?.edges?.find((e) => e.relationType === "SEQUEL" && e.node.type === "ANIME");

  const desc = media.description?.replace(/<[^>]*>/g, "") || "";

  return (
    <div className="space-y-6 -mt-6">
      {media.bannerImage && (
        <div className="relative -mx-4 h-[200px] overflow-hidden">
          <img src={media.bannerImage} alt="" className="w-full h-full object-cover" />
          <div className="absolute inset-0 bg-gradient-to-t from-[#0f0d15] via-transparent to-transparent" />
        </div>
      )}

      <div className="flex gap-6">
        <div className="shrink-0 w-[180px]">
          <img
            src={media.coverImage.extraLarge || media.coverImage.large}
            alt={title}
            className="w-full rounded-lg shadow-2xl"
            style={media.bannerImage ? { marginTop: "-80px", position: "relative" } : {}}
          />
        </div>

        <div className="flex-1 min-w-0 space-y-3">
          <div>
            <h1 className="text-2xl font-bold text-white">{title}</h1>
            {subtitle && <p className="text-sm text-gray-400">{subtitle}</p>}
          </div>

          <div className="flex flex-wrap gap-2 text-sm">
            {score && (
              <span className="bg-yellow-500/20 text-yellow-400 px-2 py-0.5 rounded">★ {score}</span>
            )}
            <span className="bg-white/10 text-gray-300 px-2 py-0.5 rounded">{media.status}</span>
            {media.episodes > 0 && (
              <span className="bg-white/10 text-gray-300 px-2 py-0.5 rounded">{media.episodes} eps</span>
            )}
            {media.genres?.map((g) => (
              <span key={g} className="bg-white/5 text-gray-400 px-2 py-0.5 rounded">{g}</span>
            ))}
          </div>

          <div className="text-sm text-gray-400">
            <p className={expanded ? "" : "line-clamp-3"}>{desc}</p>
            {desc.length > 200 && (
              <button onClick={() => setExpanded(!expanded)} className="text-purple-400 text-xs mt-1">
                {expanded ? "Show less" : "Show more"}
              </button>
            )}
          </div>

          <div className="flex flex-wrap gap-2 pt-2">
            <button
              onClick={() => router.push(`/watch/${id}/${next}${dub ? "?dub=true" : ""}`)}
              className="bg-purple-600 hover:bg-purple-500 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            >
              ▶ Play ep {next}
            </button>
            <button
              onClick={() =>
                toggleWatchLater(id, title, media.coverImage.large, media.coverImage.color || "")
              }
              className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors border ${
                inList
                  ? "bg-purple-600/20 border-purple-500 text-purple-400"
                  : "bg-white/5 border-white/10 text-gray-300 hover:border-white/20"
              }`}
            >
              {inList ? "✓ In My List" : "+ My List"}
            </button>
            <button
              onClick={() => setDub(!dub)}
              className="bg-white/5 border border-white/10 text-gray-300 px-4 py-2 rounded-lg text-sm transition-colors hover:border-white/20"
            >
              {dub ? "DUB" : "SUB"}
            </button>
          </div>
        </div>
      </div>

      {(prequel || sequel) && (
        <div className="flex gap-3 items-center text-sm">
          {prequel && (
            <Link href={`/show/${prequel.node.id}`} className="text-purple-400 hover:text-purple-300">
              ◀ {prequel.node.title.english || prequel.node.title.romaji}
            </Link>
          )}
          {prequel && sequel && <span className="text-gray-600">|</span>}
          {sequel && (
            <Link href={`/show/${sequel.node.id}`} className="text-purple-400 hover:text-purple-300">
              {sequel.node.title.english || sequel.node.title.romaji} ▶
            </Link>
          )}
        </div>
      )}

      <div>
        <h2 className="text-lg font-semibold text-white mb-3">Episodes</h2>
        <EpisodeList
          showId={id}
          episodes={media.episodes}
          media={media}
          scraperEpisodes={episodes}
        />
      </div>
    </div>
  );
}
