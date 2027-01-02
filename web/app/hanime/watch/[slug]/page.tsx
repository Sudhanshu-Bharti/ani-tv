"use client";

import { useCallback, useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { getJSON } from "../../lib";
import type { HanimeItem } from "../../types";
import { unfinished, useHanimeHistory } from "../../use-history";
import { useLibrary } from "../../../lib/use-library";
import { TabTitle } from "../../../components/tab-title";
import { Player, Tuning } from "../../../components/player";

interface Video extends HanimeItem {
  tags: string[];
  next?: HanimeItem;
  previous?: HanimeItem;
}

export default function HanimeWatch() {
  const { slug } = useParams<{ slug: string }>();
  const [video, setVideo] = useState<Video | null>(null);
  const [src, setSrc] = useState("");
  const [failed, setFailed] = useState<"" | "gone" | "signal">("");
  const [attempt, setAttempt] = useState(0);
  const { history, saveProgress, forget } = useHanimeHistory();
  const { library, setAutoplay } = useLibrary();
  const { autoplay } = library.settings;

  useEffect(() => {
    let stale = false;
    setSrc("");
    setFailed("");
    // The title comes first: progress is saved under it.
    getJSON<Video>(`/api/hanime/video/${slug}`)
      .then(async (v) => {
        if (stale) return;
        setVideo(v);
        const { stream_url } = await getJSON<{ stream_url: string }>(`/api/hanime/stream/${slug}${attempt ? "?fresh" : ""}`);
        if (!stale) setSrc(stream_url);
      })
      .catch((e: Error) => {
        if (stale) return;
        const gone = e.message === "404";
        if (gone) forget(slug);
        setFailed(gone ? "gone" : "signal");
      });
    return () => {
      stale = true;
    };
  }, [slug, attempt, forget]);

  const handleProgress = useCallback(
    (pos: number, dur: number) => {
      if (video) saveProgress(video.slug, video.name, video.cover_url, pos, dur);
    },
    [video, saveProgress],
  );
  const handleError = () => {
    setSrc("");
    setFailed("signal");
  };

  const saved = history[slug];
  const title = video?.name ?? "";
  const hrefOf = (it?: HanimeItem) => it && `/hanime/watch/${it.slug}`;
  const next = hrefOf(video?.next);

  return (
    <>
      <TabTitle name={title || undefined} />
      <div className="screen sm:px-6 sideways:px-0">
        <div className="relative isolate aspect-video overflow-hidden bg-black text-[#f4efe8] sm:rounded-md sideways:aspect-auto sideways:h-svh sideways:rounded-none">
          <Player
            src={src || undefined}
            startAt={unfinished(saved) ? Math.max(0, saved.position - 5) : 0}
            title={title}
            previous={hrefOf(video?.previous)}
            next={next}
            nextTitle={video?.next?.name ?? ""}
            autoplay={autoplay}
            onProgress={handleProgress}
            onError={handleError}
          >
            {failed ? (
              <>
                <div className="snow" />
                <div className="player-panel" role="status">
                  <p className="player-say">{failed === "gone" ? "This tape isn’t on the shelf" : "No signal"}</p>
                  <div className="flex flex-wrap justify-center gap-3">
                    {failed === "signal" && <button onClick={() => setAttempt((n) => n + 1)} className="btn">Try again</button>}
                    <Link href="/hanime" className="btn btn-line">Back to the shelf</Link>
                  </div>
                </div>
              </>
            ) : (
              !src && <Tuning label={`Loading ${title}`} />
            )}
          </Player>
        </div>
      </div>

      {video && (
        <div className="wrap mt-8 flex flex-wrap items-start justify-between gap-x-12 gap-y-6 max-sm:mt-5 max-sm:gap-y-5">
          <div className="min-w-0 max-w-[720px]">
            <h1 className="text-[clamp(28px,3.4vw,50px)] break-words">{title}</h1>
            <div className="mt-6 flex flex-wrap gap-2">
              {video.tags.map((t) => (
                <Link key={t} href={`/hanime/browse?q=${encodeURIComponent(t)}`} className="tag">{t}</Link>
              ))}
            </div>
          </div>
          {next && (
            <div className="actions flex flex-wrap items-center gap-3 max-sm:w-full">
              <button onClick={() => setAutoplay(!autoplay)} aria-pressed={autoplay} className="tag gap-2.5">
                Autoplay <span className="font-medium">{autoplay ? "on" : "off"}</span>
              </button>
              <Link href={next} className="btn">Next episode</Link>
            </div>
          )}
        </div>
      )}
    </>
  );
}
