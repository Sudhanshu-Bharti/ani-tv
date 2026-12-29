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
      <div className="flex items-center justify-center py-32">
        <div className="animate-pulse text-gray-500">Loading stream...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center py-32 gap-4">
        <p className="text-red-400">{error}</p>
        <button
          onClick={() => media && loadStream(media)}
          className="bg-purple-600 hover:bg-purple-500 text-white px-4 py-2 rounded-lg text-sm"
        >
          Retry
        </button>
      </div>
    );
  }

  return (
    <div className="flex flex-col lg:flex-row gap-4 -mt-6">
      <div className="flex-1 min-w-0 space-y-3">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-lg font-semibold text-white">{title}</h1>
            <p className="text-sm text-gray-400">Episode {ep}</p>
          </div>
          <div className="flex gap-2">
            {ep > 1 && (
              <Link
                href={`/watch/${id}/${ep - 1}`}
                className="text-sm text-gray-400 hover:text-white px-3 py-1.5 rounded bg-white/5 transition-colors"
              >
                ◀ Prev
              </Link>
            )}
            <Link
              href={`/watch/${id}/${ep + 1}`}
              className="text-sm text-gray-400 hover:text-white px-3 py-1.5 rounded bg-white/5 transition-colors"
            >
              Next ▶
            </Link>
          </div>
        </div>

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

        <Link
          href={`/show/${id}`}
          className="inline-block text-sm text-purple-400 hover:text-purple-300"
        >
          ← Back to show
        </Link>
      </div>

      <div className="lg:w-72 shrink-0">
        <h2 className="text-sm font-medium text-gray-400 mb-2">Episodes</h2>
        {media && (
          <EpisodeList showId={id} episodes={total} media={media} />
        )}
      </div>
    </div>
  );
}
