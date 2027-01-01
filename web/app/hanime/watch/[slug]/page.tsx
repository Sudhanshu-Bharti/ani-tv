"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { getJSON } from "../../lib";
import { useHanimeHistory } from "../../use-history";
import { TabTitle } from "../../../components/tab-title";
import { Player } from "../../../components/player";
import { Icon } from "../../../components/typicon";

interface VideoMeta {
  slug: string;
  title: string;
  poster_url: string;
  description?: string;
  duration?: string;
  next_slug?: string;
  prev_slug?: string;
  tags?: string[];
  watch_url: string;
}

function parseDuration(iso: string): string {
  const m = iso.match(/PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?/);
  if (!m) return "";
  const h = m[1] ? `${m[1]}h ` : "";
  const min = m[2] ? `${m[2]}m ` : "";
  const s = m[3] ? `${m[3]}s` : "";
  return (h + min + s).trim();
}

export default function HanimeWatch() {
  const { slug } = useParams<{ slug: string }>();
  const [streamSrc, setStreamSrc] = useState("");
  const [video, setVideo] = useState<VideoMeta | null>(null);
  const [streamLoading, setStreamLoading] = useState(true);
  const [streamError, setStreamError] = useState(false);
  const [autoplay, setAutoplay] = useState(true);
  const at = useRef(0);
  const dur = useRef(0);
  const { history, saveProgress } = useHanimeHistory();

  useEffect(() => {
    getJSON<VideoMeta>(`/api/hanime/video/${slug}`)
      .then(setVideo).catch(() => {});
  }, [slug]);

  useEffect(() => {
    setStreamSrc("");
    setStreamLoading(true);
    setStreamError(false);
    at.current = 0;
    getJSON<{ stream_url: string }>(`/api/hanime/stream/${slug}`)
      .then((d) => { if (d.stream_url) setStreamSrc(d.stream_url); else setStreamError(true); })
      .catch(() => setStreamError(true))
      .finally(() => setStreamLoading(false));
  }, [slug]);

  const title = video?.title ?? slug.replace(/-/g, " ");
  const next = video?.next_slug ? `/hanime/watch/${video.next_slug}` : undefined;
  const previous = video?.prev_slug ? `/hanime/watch/${video.prev_slug}` : undefined;
  const nextTitle = video?.next_slug?.replace(/-/g, " ") ?? "";

  const saved = history[slug];
  const startAt = saved && saved.duration > 0 && saved.position / saved.duration < 0.9 ? saved.position : 0;

  const handleProgress = useCallback((pos: number, d: number) => {
    at.current = pos;
    dur.current = d;
  }, []);

  useEffect(() => {
    const iv = setInterval(() => {
      if (at.current > 0 && dur.current > 0 && video) {
        saveProgress(slug, video.title, video.poster_url, at.current, dur.current);
      }
    }, 5000);
    return () => clearInterval(iv);
  }, [slug, video, saveProgress]);

  const retry = () => {
    setStreamLoading(true);
    setStreamError(false);
    getJSON<{ stream_url: string }>(`/api/hanime/stream/${slug}`)
      .then((d) => { if (d.stream_url) setStreamSrc(d.stream_url); else setStreamError(true); })
      .catch(() => setStreamError(true))
      .finally(() => setStreamLoading(false));
  };

  return (
    <>
      <TabTitle name={video ? title : undefined} />
      <div className="screen sm:px-6 sideways:px-0">
        <div className="relative isolate aspect-video overflow-hidden bg-black text-[#f4efe8] sm:rounded-md">
          <Player
            src={streamSrc || undefined}
            dub={false}
            quality=""
            qualities={[]}
            onQuality={() => {}}
            startAt={startAt}
            title={title}
            previous={previous}
            next={next}
            nextTitle={nextTitle}
            autoplay={autoplay}
            onProgress={handleProgress}
            onWatched={() => {}}
            onError={retry}
          >
            {!streamSrc && (
              <>
                <div className="snow" />
                <div className="player-panel" role="status">
                  {!streamError && (
                    <div className="h-10 w-10 rounded-full border-3 border-white/20 border-t-white animate-spin" />
                  )}
                  <p className="player-say">
                    {streamError ? "No signal" : ""}
                  </p>
                  {streamError && (
                    <button onClick={retry} className="btn">Try again</button>
                  )}
                </div>
              </>
            )}
          </Player>
        </div>
      </div>

      <div className="wrap mt-8 flex flex-wrap items-start justify-between gap-x-12 gap-y-6">
        <div className="min-w-0 max-w-[720px]">
          <h1 className="text-[clamp(28px,3.4vw,50px)] break-words">{title}</h1>
          {video?.duration && (
            <p className="mt-2 text-[17px] text-soft">{parseDuration(video.duration)}</p>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <button onClick={() => setAutoplay(!autoplay)} aria-pressed={autoplay} className="tag gap-2.5">
            Autoplay <span className="font-medium">{autoplay ? "on" : "off"}</span>
          </button>
          {next && (
            <Link href={next} className="btn">
              <Icon name="right" className="-ml-1 h-5 w-5" />
              Next
            </Link>
          )}
        </div>
      </div>

      {video?.description && (
        <div className="wrap mt-8">
          <p className="max-w-[64ch] text-[17px] leading-relaxed text-soft">{video.description}</p>
        </div>
      )}

      {video?.tags && video.tags.length > 0 && (
        <div className="wrap mt-6 flex flex-wrap gap-2">
          {video.tags.map((t) => (
            <Link key={t} href={`/hanime/browse?q=${encodeURIComponent(t)}`} className="tag">{t}</Link>
          ))}
        </div>
      )}
    </>
  );
}
