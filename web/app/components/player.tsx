"use client";

import { useEffect, useRef, useCallback } from "react";
import Hls from "hls.js";

interface PlayerProps {
  src: string;
  subtitles?: string;
  audio?: string;
  startAt?: number;
  onProgress: (pos: number, dur: number) => void;
  onEnded: () => void;
  onError: (retryable: boolean) => void;
}

export function Player({ src, subtitles, startAt, onProgress, onEnded, onError }: PlayerProps) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const hlsRef = useRef<Hls | null>(null);
  const lastReport = useRef(0);
  const sought = useRef(false);

  const handleTimeUpdate = useCallback(() => {
    const v = videoRef.current;
    if (!v || !v.duration) return;
    const now = Date.now();
    if (now - lastReport.current > 10_000) {
      lastReport.current = now;
      onProgress(v.currentTime, v.duration);
    }
    if (v.currentTime / v.duration > 0.9) {
      onEnded();
    }
  }, [onProgress, onEnded]);

  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;

    sought.current = false;
    lastReport.current = 0;

    if (Hls.isSupported()) {
      const hls = new Hls({ enableWorker: true });
      hlsRef.current = hls;
      hls.loadSource(src);
      hls.attachMedia(video);

      hls.on(Hls.Events.FRAG_LOADED, () => {
        if (!sought.current && startAt && startAt > 5) {
          video.currentTime = startAt - 5;
          sought.current = true;
        }
      });

      hls.on(Hls.Events.MANIFEST_PARSED, () => {
        video.play().catch(() => {});
      });

      hls.on(Hls.Events.ERROR, (_, data) => {
        if (data.fatal) {
          if (data.type === Hls.ErrorTypes.NETWORK_ERROR) {
            onError(true);
          } else {
            onError(false);
          }
        }
      });

      return () => {
        hls.destroy();
        hlsRef.current = null;
      };
    } else if (video.canPlayType("application/vnd.apple.mpegurl")) {
      video.src = src;
      const onMeta = () => {
        if (startAt && startAt > 5) {
          video.currentTime = startAt - 5;
        }
        video.play().catch(() => {});
      };
      video.addEventListener("loadedmetadata", onMeta);
      return () => video.removeEventListener("loadedmetadata", onMeta);
    }
  }, [src, startAt, onError]);

  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;
    video.addEventListener("timeupdate", handleTimeUpdate);
    video.addEventListener("ended", onEnded);
    return () => {
      video.removeEventListener("timeupdate", handleTimeUpdate);
      video.removeEventListener("ended", onEnded);
    };
  }, [handleTimeUpdate, onEnded]);

  useEffect(() => {
    const handleKey = (e: KeyboardEvent) => {
      const v = videoRef.current;
      if (!v) return;
      switch (e.key) {
        case " ":
          e.preventDefault();
          v.paused ? v.play() : v.pause();
          break;
        case "ArrowLeft":
          v.currentTime = Math.max(0, v.currentTime - 10);
          break;
        case "ArrowRight":
          v.currentTime = Math.min(v.duration || 0, v.currentTime + 10);
          break;
        case "f":
          document.fullscreenElement ? document.exitFullscreen() : v.requestFullscreen();
          break;
      }
    };
    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, []);

  return (
    <div className="relative bg-black rounded-lg overflow-hidden">
      <video
        ref={videoRef}
        controls
        className="w-full aspect-video"
        playsInline
      >
        {subtitles && (
          <track kind="subtitles" src={subtitles} srcLang="en" label="English" default />
        )}
      </video>
    </div>
  );
}
