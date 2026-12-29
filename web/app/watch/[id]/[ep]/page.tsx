"use client";

import { useEffect, useState, useCallback, useRef } from "react";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import Link from "next/link";
import type { Media } from "../../../lib/types";
import { useLibrary } from "../../../lib/use-library";
import { Player } from "../../../components/player";
import { EpisodeList } from "../../../components/episode-list";

interface StreamData {
  token: string;
  url: string;
  subs?: string;
  audio?: string;
}

export default function WatchPage() {
  const params = useParams();
  const router = useRouter();
  const searchParams = useSearchParams();
  const id = Number(params.id);
  const ep = Number(params.ep);
  const { library, savePosition, markWatched } = useLibrary();
  const [media, setMedia] = useState<Media | null>(null);
  const [stream, setStream] = useState<StreamData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const markedRef = useRef(false);
  const retries = useRef(0);
  const dub = searchParams.get("dub") === "true" || library.settings.dub;

  const loadStream = useCallback(
    async (show: Media) => {
      const q = show.title.romaji || show.title.english;
      try {
        const r = await fetch(
          `/api/stream?q=${encodeURIComponent(q)}&id=${id}&ep=${ep}&quality=best&dub=${dub}`,
        );
        if (!r.ok) throw new Error(await r.text());
        const data: StreamData = await r.json();
        setStream(data);
        setError("");
      } catch (e: unknown) {
        setError(e instanceof Error ? e.message : "Failed to load stream");
      }
      setLoading(false);
    },
    [id, ep, dub],
  );

  useEffect(() => {
    setLoading(true);
    setStream(null);
    markedRef.current = false;
    retries.current = 0;
    fetch(`/api/show/${id}`)
      .then((r) => r.json())
      .then((data: Media) => {
        setMedia(data);
        loadStream(data);
      })
      .catch(() => {
        setError("Failed to load show data");
        setLoading(false);
      });
  }, [id, ep, loadStream]);

  const title = media ? media.title.english || media.title.romaji : "";
  const total = media?.episodes || 0;
  const resumeAt = library.shows[id]?.resumeEp === ep ? library.shows[id]?.resumeAt : 0;

  const handleProgress = useCallback(
    (pos: number, dur: number) => {
      if (!title) return;
      savePosition(id, title, total, ep, pos, dur);
    },
    [id, title, total, ep, savePosition],
  );

  const handleEnded = useCallback(() => {
    if (!markedRef.current) {
      markedRef.current = true;
      markWatched(id, title, total, ep);
    }
  }, [id, title, total, ep, markWatched]);

  const handleError = useCallback(
    (retryable: boolean) => {
      if (retryable && media && retries.current < 3) {
        retries.current++;
        loadStream(media);
      } else {
        setError(retryable ? "Stream failed after retries" : "Playback error");
      }
    },
    [media, loadStream],
  );

  if (loading) {
    return (
      <div className="pt-16 max-w-[1400px] mx-auto">
        <div className="aspect-video skeleton" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center py-32 gap-5 pt-32">
        <div className="w-14 h-14 rounded-2xl bg-red-500/10 flex items-center justify-center border border-red-500/10">
          <span className="text-red-400/70 text-xl">!</span>
        </div>
        <p className="text-white/30 text-sm max-w-md text-center">{error}</p>
        <button
          onClick={() => media && loadStream(media)}
          className="bg-white/[0.06] hover:bg-white/[0.1] text-white/70 px-5 py-2.5 rounded-xl text-sm font-medium transition-all border border-white/[0.06]"
        >
          Retry
        </button>
      </div>
    );
  }

  return (
    <div className="pt-16">
      <div className="max-w-[1400px] mx-auto">
        <div className="flex flex-col lg:flex-row gap-0">
          {/* Player area */}
          <div className="flex-1 min-w-0">
            {stream && (
              <Player
                src={stream.url}
                subtitles={stream.subs}
                audio={stream.audio}
                startAt={resumeAt}
                onProgress={handleProgress}
                onEnded={handleEnded}
                onError={handleError}
              />
            )}

            <div className="px-6 py-5 space-y-3">
              <div className="flex items-start justify-between gap-4">
                <div>
                  <h1 className="text-lg font-bold text-white tracking-tight">{title}</h1>
                  <p className="text-xs text-white/30 mt-1 font-medium">
                    Episode {ep}{total > 0 ? ` of ${total}` : ""}
                  </p>
                </div>
                <div className="flex gap-2 shrink-0">
                  {ep > 1 && (
                    <Link
                      href={`/watch/${id}/${ep - 1}${dub ? "?dub=true" : ""}`}
                      className="text-xs text-white/40 hover:text-white/70 px-3 py-2 rounded-lg bg-white/[0.04] hover:bg-white/[0.06] transition-all border border-white/[0.04] font-medium"
                    >
                      Prev
                    </Link>
                  )}
                  <Link
                    href={`/watch/${id}/${ep + 1}${dub ? "?dub=true" : ""}`}
                    className="text-xs text-white px-4 py-2 rounded-lg bg-purple-500/80 hover:bg-purple-500 transition-all font-semibold"
                  >
                    Next
                  </Link>
                </div>
              </div>

              <Link
                href={`/show/${id}`}
                className="inline-block text-xs text-white/25 hover:text-white/40 transition-colors font-medium"
              >
                Show details
              </Link>
            </div>
          </div>

          {/* Sidebar */}
          <div className="lg:w-80 shrink-0 border-l border-white/[0.04] bg-[#08070d]">
            <div className="p-4">
              <h2 className="text-xs font-semibold text-white/30 mb-3 uppercase tracking-widest">Episodes</h2>
              {media && (
                <EpisodeList showId={id} episodes={total} media={media} />
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
