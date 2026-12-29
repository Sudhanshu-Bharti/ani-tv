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
      <div className="pt-16">
        <div className="h-[350px] skeleton" />
        <div className="max-w-[1400px] mx-auto px-6 -mt-24 relative z-10 flex gap-8">
          <div className="w-[200px] aspect-[3/4] skeleton shrink-0" />
          <div className="flex-1 space-y-4 pt-8">
            <div className="h-8 w-64 skeleton" />
            <div className="h-4 w-96 skeleton" />
            <div className="h-4 w-72 skeleton" />
          </div>
        </div>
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
    <div className="animate-in">
      {/* Banner */}
      <div className="relative">
        {media.bannerImage ? (
          <div className="relative h-[350px] w-full overflow-hidden">
            <img src={media.bannerImage} alt="" className="w-full h-full object-cover scale-105" />
            <div className="absolute inset-0 bg-gradient-to-t from-[#06050a] via-[#06050a]/40 to-[#06050a]/20" />
            <div className="absolute inset-0 bg-gradient-to-r from-[#06050a]/70 to-transparent" />
            <div className="absolute bottom-0 left-0 right-0 h-32 bg-gradient-to-t from-[#06050a] to-transparent" />
          </div>
        ) : (
          <div className="h-32" />
        )}

        {/* Info overlay */}
        <div className={`max-w-[1400px] mx-auto px-6 ${media.bannerImage ? "-mt-36 relative z-10" : "pt-20"}`}>
          <div className="flex gap-8">
            <div className="shrink-0 w-[200px]">
              <img
                src={media.coverImage.extraLarge || media.coverImage.large}
                alt={title}
                className="w-full rounded-xl shadow-2xl shadow-black/60 ring-1 ring-white/[0.06]"
              />
            </div>

            <div className="flex-1 min-w-0 space-y-4 pt-6">
              <div>
                <h1 className="text-3xl font-bold text-white leading-tight tracking-tight">{title}</h1>
                {subtitle && <p className="text-sm text-white/30 mt-1 font-medium">{subtitle}</p>}
              </div>

              <div className="flex flex-wrap gap-2 text-xs">
                {score && (
                  <span className="bg-yellow-500/10 text-yellow-400/80 px-3 py-1.5 rounded-lg font-semibold flex items-center gap-1.5 border border-yellow-500/10">
                    <span>★</span> {score}
                  </span>
                )}
                <span className="bg-white/[0.04] text-white/40 px-3 py-1.5 rounded-lg border border-white/[0.04] font-medium">
                  {media.status === "RELEASING" ? "Airing" : media.status === "FINISHED" ? "Completed" : media.status}
                </span>
                {media.episodes > 0 && (
                  <span className="bg-white/[0.04] text-white/40 px-3 py-1.5 rounded-lg border border-white/[0.04] font-medium">
                    {media.episodes} episodes
                  </span>
                )}
                {media.format && (
                  <span className="bg-purple-500/10 text-purple-400/70 px-3 py-1.5 rounded-lg border border-purple-500/10 font-medium">
                    {media.format}
                  </span>
                )}
              </div>

              <div className="flex flex-wrap gap-1.5">
                {media.genres?.map((g) => (
                  <span key={g} className="text-[11px] text-white/30 border border-white/[0.06] px-2.5 py-1 rounded-md">
                    {g}
                  </span>
                ))}
              </div>

              <div className="text-sm text-white/40 leading-relaxed max-w-2xl">
                <p className={expanded ? "" : "line-clamp-3"}>{desc}</p>
                {desc.length > 200 && (
                  <button onClick={() => setExpanded(!expanded)} className="text-purple-400/70 hover:text-purple-400 text-xs mt-1.5 font-medium">
                    {expanded ? "Show less" : "Read more"}
                  </button>
                )}
              </div>

              <div className="flex flex-wrap gap-3 pt-2">
                <button
                  onClick={() => router.push(`/watch/${id}/${next}${dub ? "?dub=true" : ""}`)}
                  className="bg-white text-black px-6 py-2.5 rounded-xl text-sm font-bold transition-all hover:bg-white/90 hover:shadow-lg hover:shadow-white/10 flex items-center gap-2"
                >
                  <svg className="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 24 24">
                    <path d="M8 5v14l11-7z" />
                  </svg>
                  Episode {next}
                </button>
                <button
                  onClick={() =>
                    toggleWatchLater(id, title, media.coverImage.large, media.coverImage.color || "")
                  }
                  className={`px-5 py-2.5 rounded-xl text-sm font-medium transition-all border ${
                    inList
                      ? "bg-purple-500/10 border-purple-500/30 text-purple-400/80"
                      : "bg-white/[0.04] border-white/[0.06] text-white/50 hover:border-white/10 hover:bg-white/[0.06]"
                  }`}
                >
                  {inList ? "In My List" : "+ My List"}
                </button>
                <button
                  onClick={() => setDub(!dub)}
                  className={`px-4 py-2.5 rounded-xl text-xs font-semibold transition-all border tracking-wide ${
                    dub
                      ? "bg-blue-500/10 border-blue-500/30 text-blue-400/80"
                      : "bg-white/[0.04] border-white/[0.06] text-white/40 hover:border-white/10"
                  }`}
                >
                  {dub ? "DUB" : "SUB"}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="max-w-[1400px] mx-auto px-6 py-10 space-y-8">
        {/* Related */}
        {(prequel || sequel) && (
          <div className="flex gap-4 items-center text-sm bg-white/[0.02] rounded-xl p-4 border border-white/[0.04]">
            <span className="text-white/20 text-[10px] font-semibold uppercase tracking-widest">Related</span>
            {prequel && (
              <Link href={`/show/${prequel.node.id}`} className="text-purple-400/60 hover:text-purple-400 transition-colors text-sm">
                {prequel.node.title.english || prequel.node.title.romaji}
              </Link>
            )}
            {prequel && sequel && <span className="text-white/10">|</span>}
            {sequel && (
              <Link href={`/show/${sequel.node.id}`} className="text-purple-400/60 hover:text-purple-400 transition-colors text-sm">
                {sequel.node.title.english || sequel.node.title.romaji}
              </Link>
            )}
          </div>
        )}

        {/* Episodes */}
        <div>
          <div className="flex items-center gap-3 mb-5">
            <div className="w-1 h-5 rounded-full bg-purple-500" />
            <h2 className="text-lg font-bold text-white tracking-tight">Episodes</h2>
            {episodes.length > 0 && (
              <span className="text-[11px] text-white/20 bg-white/[0.04] px-2 py-0.5 rounded-md font-medium">{episodes.length}</span>
            )}
          </div>
          <EpisodeList
            showId={id}
            episodes={media.episodes}
            media={media}
            scraperEpisodes={episodes}
          />
        </div>
      </div>
    </div>
  );
}
