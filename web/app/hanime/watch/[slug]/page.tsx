"use client";

import { useEffect, useRef, useState } from "react";
import { useParams, useSearchParams } from "next/navigation";
import Link from "next/link";
import Hls from "hls.js";
import { getJSON } from "../../lib";
import { TabTitle } from "../../../components/tab-title";

interface VideoMeta {
  slug: string;
  title: string;
  poster_url: string;
  description?: string;
  duration?: string;
  next_slug?: string;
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

function HlsPlayer({ src, poster }: { src: string; poster?: string }) {
  const ref = useRef<HTMLVideoElement>(null);
  const hlsRef = useRef<Hls | null>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (el.canPlayType("application/vnd.apple.mpegurl")) {
      el.src = src;
    } else if (Hls.isSupported()) {
      const hls = new Hls();
      hls.loadSource(src);
      hls.attachMedia(el);
      hlsRef.current = hls;
    }
    return () => { hlsRef.current?.destroy(); hlsRef.current = null; };
  }, [src]);

  return (
    <video ref={ref} controls autoPlay playsInline poster={poster}
      className="w-full aspect-video rounded-[3px] bg-black" />
  );
}

export default function HanimeWatch() {
  const { slug } = useParams<{ slug: string }>();
  const searchParams = useSearchParams();
  const [streamSrc, setStreamSrc] = useState(searchParams.get("src") ?? "");
  const [video, setVideo] = useState<VideoMeta | null>(null);
  const [metaLoading, setMetaLoading] = useState(true);
  const [streamLoading, setStreamLoading] = useState(!searchParams.get("src"));
  const [streamError, setStreamError] = useState(false);

  useEffect(() => {
    getJSON<VideoMeta>(`/api/hanime/video/${slug}`)
      .then(setVideo).catch(() => {}).finally(() => setMetaLoading(false));
  }, [slug]);

  useEffect(() => {
    if (streamSrc) return;
    setStreamLoading(true);
    setStreamError(false);
    getJSON<{ stream_url: string }>(`/api/hanime/stream/${slug}`)
      .then((d) => { if (d.stream_url) setStreamSrc(d.stream_url); else setStreamError(true); })
      .catch(() => setStreamError(true))
      .finally(() => setStreamLoading(false));
  }, [slug]);

  const title = video?.title ?? slug.replace(/-/g, " ");
  const poster = video?.poster_url;

  return (
    <>
      <TabTitle name={metaLoading ? undefined : title} />
      <div className="wrap pt-4 pb-24">
        <div className="mx-auto max-w-4xl">
          {streamSrc ? (
            <HlsPlayer src={streamSrc} poster={poster} />
          ) : streamLoading ? (
            <div className="relative w-full aspect-video rounded-[3px] bg-black overflow-hidden">
              {poster && (
                <img src={poster} alt={title}
                  className="absolute inset-0 h-full w-full object-cover opacity-40" />
              )}
              <div className="absolute inset-0 flex flex-col items-center justify-center gap-4">
                <div className="h-10 w-10 rounded-full border-3 border-white/30 border-t-white animate-spin" />
                <p className="text-[15px] text-white/70">Loading stream...</p>
              </div>
            </div>
          ) : streamError ? (
            <div className="relative w-full aspect-video rounded-[3px] bg-black overflow-hidden">
              {poster && (
                <img src={poster} alt={title}
                  className="absolute inset-0 h-full w-full object-cover opacity-40" />
              )}
              <div className="absolute inset-0 flex flex-col items-center justify-center gap-4">
                <p className="text-[15px] text-white/70">Stream unavailable</p>
                <button type="button" onClick={() => {
                  setStreamLoading(true); setStreamError(false);
                  getJSON<{ stream_url: string }>(`/api/hanime/stream/${slug}`)
                    .then((d) => { if (d.stream_url) setStreamSrc(d.stream_url); else setStreamError(true); })
                    .catch(() => setStreamError(true))
                    .finally(() => setStreamLoading(false));
                }} className="btn text-[14px]">Retry</button>
              </div>
            </div>
          ) : null}

          <h1 className="mt-8 text-[clamp(28px,4vw,48px)] font-title">{title}</h1>

          <div className="mt-3 flex flex-wrap gap-4 text-[17px] text-soft">
            {video?.duration && <span>{parseDuration(video.duration)}</span>}
          </div>

          {video?.description && (
            <p className="mt-6 max-w-[64ch] text-[17px] leading-relaxed text-soft">{video.description}</p>
          )}

          {video?.next_slug && (
            <div className="mt-10">
              <h3 className="text-[15px] text-soft mb-3">Next</h3>
              <Link href={`/hanime/watch/${video.next_slug}`} className="btn">
                {video.next_slug.replace(/-/g, " ")}
              </Link>
            </div>
          )}
        </div>
      </div>
    </>
  );
}
