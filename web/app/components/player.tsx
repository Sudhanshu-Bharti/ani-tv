"use client";

import { useCallback, useEffect, useRef, useState, type ComponentRef, type ReactNode } from "react";
import Link from "next/link";
import { Icon } from "./typicon";
import { useRouter } from "next/navigation";
import Hls, { ErrorDetails, type LoadPolicy } from "hls.js";
import {
  MediaAirplayButton,
  MediaCaptionsButton,
  MediaControlBar,
  MediaController,
  MediaFullscreenButton,
  MediaLoadingIndicator,
  MediaMuteButton,
  MediaPipButton,
  MediaPlayButton,
  MediaPlaybackRateButton,
  MediaSeekBackwardButton,
  MediaSeekForwardButton,
  MediaTimeDisplay,
  MediaTimeRange,
  MediaVolumeRange,
} from "media-chrome/react";
import { isLast, skipAt, type Skip } from "../lib/skips";
import { tapAfter, type Tap } from "../lib/taps";
import { AudioChoice, Picker } from "./ui";

interface PlayerProps {
  /** Empty while an episode is being found: the controls stay up, so sub/dub and fullscreen do too. */
  src?: string;
  /** `src` is one whole video file, not a playlist. */
  file?: boolean;
  subtitles?: string;
  /** Left out when there is no sub or dub to pick from. */
  dub?: boolean;
  quality?: string;
  qualities?: string[];
  onQuality?: (quality: string) => void;
  /** The second to start this stream from. */
  startAt: number;
  title: string;
  previous?: string;
  next?: string;
  nextTitle: string;
  /** Parts a button can jump over. */
  skips?: Skip[];
  /** How long the video turned out to be, in seconds. */
  onLength?: (seconds: number) => void;
  /** Start the next episode by itself when this one ends. */
  autoplay: boolean;
  onProgress: (pos: number, dur: number) => void;
  /** Close enough to the end to count as watched. */
  onWatched?: () => void;
  onError: () => void;
  /** Covers the picture while there is none. */
  children?: ReactNode;
}

const SKIP = { recap: "Skip recap", intro: "Skip intro", outro: "Skip outro" };

// About 7 seconds of retries, then the page moves to another server. The default holds on for half a minute.
const PATIENCE: LoadPolicy = {
  default: {
    maxTimeToFirstByteMs: 10_000,
    maxLoadTimeMs: 60_000,
    timeoutRetry: { maxNumRetry: 1, retryDelayMs: 0, maxRetryDelayMs: 0 },
    errorRetry: {
      maxNumRetry: 3,
      retryDelayMs: 1000,
      maxRetryDelayMs: 4000,
      // 504: the server took 10 seconds over one piece. More than one retry would outlast the video already loaded.
      shouldRetry: (_, tries, __, response, retry) => retry && !(response?.code === 504 && tries > 0),
    },
  },
};

const SWITCH = 2; // hls.js's NetworkErrorAction.SendAlternateToPenaltyBox, which it only exports as a type

// How fast the last stream came in, in bits a second, so the next one starts at a size that fits.
// Before there has been one: what the browser says, up to 3 million, which is about 720p.
const SPEED = "ani-tv-speed";
const speed = () => {
  const said = (navigator as { connection?: { downlink?: number } }).connection?.downlink || 3;
  const guess = Math.min(3, said) * 1_000_000;
  try {
    return Number(localStorage.getItem(SPEED)) || guess;
  } catch {
    return guess;
  }
};
const keepSpeed = (bits: number) => {
  try {
    if (bits > 0) localStorage.setItem(SPEED, `${Math.round(bits)}`);
  } catch {} // storage blocked
};

export function Player({ src, file, subtitles, dub, quality, qualities = [], onQuality = () => {}, startAt, title, previous, next, nextTitle, skips, onLength, autoplay, onProgress, onWatched, onError, children }: PlayerProps) {
  const router = useRouter();
  const [controller, setController] = useState<ComponentRef<typeof MediaController> | null>(null);
  const videoRef = useRef<HTMLVideoElement>(null);
  const spent = useRef(false); // this tap has done its job, so it must not press anything too
  const lastTap = useRef<Tap | null>(null);
  const [hop, setHop] = useState<Tap | null>(null);
  const [full, setFull] = useState(false);
  // The stream that ran out, not a yes or no: a new episode has a new stream, so its countdown can't carry over.
  const [ended, setEnded] = useState<string>();
  const over = !!src && ended === src;
  const [at, setAt] = useState(0); // whole seconds
  const skip = src && !over && skips ? skipAt(skips, at) : undefined;
  const toNext = !!skip && !!next && isLast(skip, videoRef.current?.duration ?? 0);
  const lastReport = useRef(0);
  // Read through refs: these change while playing, and none may restart the stream.
  const startRef = useRef(startAt);
  startRef.current = startAt;
  const errorRef = useRef(onError);
  errorRef.current = onError;
  const progressRef = useRef(onProgress);
  useEffect(() => {
    progressRef.current = onProgress;
  }, [onProgress]);

  const handleTimeUpdate = useCallback(() => {
    const v = videoRef.current;
    if (!v || !v.duration) return;
    setAt(Math.floor(v.currentTime));
    const now = Date.now();
    if (now - lastReport.current > 10_000) {
      lastReport.current = now;
      onProgress(v.currentTime, v.duration);
    }
    if (v.currentTime / v.duration > 0.9) {
      onWatched?.();
    }
  }, [onProgress, onWatched]);

  useEffect(() => {
    const video = videoRef.current;
    if (!video || !src) return;

    lastReport.current = Date.now();
    const start = startRef.current;
    const report = progressRef.current; // this episode's, even once the next one has begun
    const leave = () => {
      if (video.duration && video.currentTime > 0) report(video.currentTime, video.duration);
      video.defaultPlaybackRate = video.playbackRate; // or the next stream starts at 1x again
    };

    if (!file && Hls.isSupported()) {
      const hls = new Hls({ enableWorker: true, startPosition: start || -1, fragLoadPolicy: PATIENCE, abrEwmaDefaultEstimate: speed() });
      let gaveUp = false;
      hls.loadSource(src);
      hls.attachMedia(video);

      hls.on(Hls.Events.MANIFEST_PARSED, () => {
        video.play().catch(() => {});
      });

      hls.on(Hls.Events.ERROR, (_, data) => {
        // Out of retries, hls.js would try every other size in turn. They're on the same server, so leave it.
        const tired = [ErrorDetails.FRAG_LOAD_ERROR, ErrorDetails.FRAG_LOAD_TIMEOUT].includes(data.details) && data.errorAction?.action === SWITCH;
        if (!data.fatal && !tired) return;
        hls.stopLoad();
        if (!gaveUp) errorRef.current();
        gaveUp = true;
      });

      return () => {
        leave();
        keepSpeed(hls.bandwidthEstimate);
        hls.destroy();
      };
    } else if (file || video.canPlayType("application/vnd.apple.mpegurl")) {
      video.src = src;
      const onMeta = () => {
        if (start) video.currentTime = start;
        video.play().catch(() => {});
      };
      const onFail = () => errorRef.current();
      video.addEventListener("loadedmetadata", onMeta);
      video.addEventListener("error", onFail, { once: true });
      return () => {
        leave();
        video.removeEventListener("loadedmetadata", onMeta);
        video.removeEventListener("error", onFail);
        video.removeAttribute("src");
        video.load();
      };
    }
  }, [src, file]);

  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;
    video.addEventListener("timeupdate", handleTimeUpdate);
    return () => video.removeEventListener("timeupdate", handleTimeUpdate);
  }, [handleTimeUpdate]);

  useEffect(() => {
    // The controller answers keys pressed inside it; pass on the ones pressed with nothing focused.
    const handleKey = (e: KeyboardEvent) => {
      if (e.target !== document.body || e.ctrlKey || e.metaKey || e.altKey) return;
      if ([" ", "ArrowLeft", "ArrowRight"].includes(e.key)) e.preventDefault();
      controller?.keyboardShortcutHandler(e);
    };
    // Phones don't turn a custom player sideways by themselves. Only Android can be asked to.
    const handleFullscreen = () => {
      const orientation = screen.orientation as ScreenOrientation & { lock?: (to: "landscape") => Promise<void> };
      setFull(!!document.fullscreenElement);
      if (document.fullscreenElement) orientation?.lock?.("landscape").catch(() => {});
    };
    window.addEventListener("keydown", handleKey);
    document.addEventListener("fullscreenchange", handleFullscreen);
    return () => {
      window.removeEventListener("keydown", handleKey);
      document.removeEventListener("fullscreenchange", handleFullscreen);
    };
  }, [controller]);

  useEffect(() => {
    // Turning the phone asks for the video, however far down the episodes you were. Same test as `sideways` in globals.css.
    const sideways = matchMedia("(orientation: landscape) and (height < 500px) and (pointer: coarse)");
    const handleTurn = () => {
      if (sideways.matches && !document.fullscreenElement) scrollTo(0, 0);
    };
    sideways.addEventListener("change", handleTurn);
    return () => sideways.removeEventListener("change", handleTurn);
  }, []);

  return (
    <MediaController
      ref={setController}
      hotkeys="noarrowup noarrowdown"
      autohide="3"
      {...{ autohideovercontrols: "" }} // or a mouse left on a button, or a finger that scrolls off one, keeps them up for good
      tabIndex={-1}
      className="player"
      onPointerDownCapture={(e) => {
        spent.current = false;
        const target = e.target as Element;
        // Lists, panels and the skip button stay up when the controls go, and the time line is for dragging.
        if (e.pointerType !== "touch" || !e.isPrimary || target.closest("[role=listbox], .player-hop, .player-panel, media-time-range")) {
          lastTap.current = null;
          return;
        }
        // The tap that brings hidden controls back would otherwise go on to press the one under the finger.
        const waking = e.currentTarget.matches("[userinactive]:not([mediapaused])");
        const box = e.currentTarget.getBoundingClientRect();
        const tap = tapAfter(lastTap.current, e.timeStamp, (e.clientX - box.left) / box.width);
        const onPicture = waking || target === e.currentTarget || target === videoRef.current;
        lastTap.current = onPicture || tap.seconds ? tap : null;
        spent.current = waking || tap.seconds > 0;
      }}
      onPointerUpCapture={(e) => {
        const tap = lastTap.current;
        const video = videoRef.current;
        if (e.pointerType !== "touch" || !tap?.seconds || !video?.duration) return;
        e.stopPropagation(); // the controls stay as the first tap left them
        video.currentTime += tap.side * 10;
        setHop(tap);
      }}
      onTouchEnd={(e) => spent.current && e.preventDefault()}
    >
      <video
        ref={videoRef}
        slot="media"
        playsInline
        tabIndex={-1}
        onEnded={() => {
          onWatched?.();
          setEnded(src);
        }}
        onLoadedMetadata={(e) => Number.isFinite(e.currentTarget.duration) && onLength?.(Math.round(e.currentTarget.duration))}
        onSeeking={() => setEnded(undefined)}
        onPlay={() => setEnded(undefined)}
      >
        {src && subtitles && <track key={subtitles} kind="subtitles" src={subtitles} srcLang="en" label="English" default={!dub} />}
      </video>
      {/* Once there is a picture this is empty, and left in place it would take every click and tap meant for the video */}
      <div slot="top-chrome" {...{ noautohide: "" }} className="absolute inset-0 empty:hidden">
        {children}
      </div>

      {over && next && (
        <div slot="top-chrome" className="absolute inset-0">
          <UpNext href={next} title={nextTitle} autoplay={autoplay} onCancel={() => setEnded(undefined)} />
        </div>
      )}

      {skip && (
        <button
          slot="top-chrome"
          {...{ noautohide: "", keysused: "Space Enter" }}
          className="btn player-hop"
          onClick={() => {
            if (toNext) {
              onWatched?.();
              router.push(next!);
            } else if (videoRef.current) videoRef.current.currentTime = skip.to;
          }}
        >
          {toNext ? "Next episode" : SKIP[skip.kind]}
        </button>
      )}

      {hop && (
        <p key={hop.time} slot="top-chrome" {...{ noautohide: "" }} role="status" className={`player-seek ${hop.side < 0 ? "left-0" : "right-0"}`} onAnimationEnd={() => setHop(null)}>
          {hop.side < 0 ? "−" : "+"}{hop.seconds}s
        </p>
      )}

      <div slot="top-chrome" className="player-top">
        <p className="player-title">{title}</p>
        {src && subtitles && <MediaCaptionsButton noTooltip />}
        <MediaPlaybackRateButton rates={[1, 1.25, 1.5, 2]} noTooltip />
        {quality && qualities.length > 1 && (
          <Picker label="Quality" options={[{ value: "auto", label: "Auto" }, ...qualities.map((q) => ({ value: q, label: `${q}p` }))]} value={quality} onChange={onQuality} container={full ? controller : undefined} />
        )}
        {dub !== undefined && <AudioChoice />}
      </div>

      <MediaLoadingIndicator slot="centered-chrome" {...{ noautohide: "" }} className="absolute" />
      {src && !over && (
        <div slot="centered-chrome" className="player-touch">
          <MediaSeekBackwardButton seekOffset={10} noTooltip />
          <MediaPlayButton noTooltip />
          <MediaSeekForwardButton seekOffset={10} noTooltip />
        </div>
      )}

      <div className="player-bottom">
        {src && <MediaTimeRange />}
        <MediaControlBar>
          <MediaPlayButton className="player-mouse" />
          <MediaSeekBackwardButton seekOffset={10} className="player-mouse" />
          <MediaSeekForwardButton seekOffset={10} className="player-mouse" />
          {previous && <SkipLink href={previous} label="Previous episode" back />}
          {next && <SkipLink href={next} label="Next episode" />}
          <MediaMuteButton className="player-mouse" />
          <MediaVolumeRange className="player-mouse" />
          {src && <MediaTimeDisplay showDuration />}
          <span className="grow" />
          <MediaAirplayButton />
          <MediaPipButton className="player-mouse" />
          <MediaFullscreenButton />
        </MediaControlBar>
      </div>
    </MediaController>
  );
}

const WAIT = 8;

function UpNext({ href, title, autoplay, onCancel }: { href: string; title: string; autoplay: boolean; onCancel: () => void }) {
  const router = useRouter();
  const [left, setLeft] = useState(WAIT);

  useEffect(() => {
    if (!autoplay) return;
    if (left === 0) return router.push(href);
    const timer = setTimeout(() => setLeft(left - 1), 1000);
    return () => clearTimeout(timer);
  }, [autoplay, left, href, router]);

  return (
    <div className="player-panel">
      <p className="text-[15px] font-bold sm:text-[18px]" aria-hidden={autoplay}>{autoplay ? `Next episode in ${left}` : "Next episode"}</p>
      <p className="player-say line-clamp-2" role="status">{title}</p>
      <div className="flex flex-wrap justify-center gap-3">
        <Link href={href} className="btn"><Icon name="play" className="-ml-2 h-7 w-7" />Play now</Link>
        <button onClick={onCancel} className="btn btn-line">{autoplay ? "Cancel" : "Close"}</button>
      </div>
    </div>
  );
}

/** Snow with a spinner, while a stream is being found. */
export function Tuning({ label }: { label: string }) {
  return (
    <>
      <div className="snow" />
      <div className="player-panel" role="status">
        <span className="h-12 w-12 animate-spin rounded-full border-4 border-white/25 border-t-white" aria-hidden />
        <span className="sr-only">{label}</span>
      </div>
    </>
  );
}

function SkipLink({ href, label, back }: { href: string; label: string; back?: boolean }) {
  return (
    <Link href={href} aria-label={label} title={label} className="player-skip">
      <svg viewBox="0 0 24 24" className={`h-6 w-6 ${back ? "-scale-x-100" : ""}`} fill="currentColor" aria-hidden>
        <path d="M5 5v14l10-7zM16.5 5H19v14h-2.5z" />
      </svg>
    </Link>
  );
}
