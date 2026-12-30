"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../../../lib/types";
import { getJSON, infoOf, titleOf } from "../../../lib/media";
import { useLibrary } from "../../../lib/use-library";
import { Player } from "../../../components/player";
import { Episodes } from "../../../components/episodes";
import { Antennas } from "../../../components/tv";

interface StreamData {
  url: string;
  subs?: string;
}

const MAX_RETRIES = 3;

export default function WatchPage() {
  const params = useParams();
  const id = Number(params.id);
  const ep = Number(params.ep);
  const { library, ready, savePosition, markWatched, setDub } = useLibrary();
  const { dub, quality } = library.settings;
  const [media, setMedia] = useState<Media | null>(null);
  const [scraped, setScraped] = useState<ScraperEpisode[] | null>(null);
  const [stream, setStream] = useState<StreamData | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const retries = useRef(0);
  const marked = useRef(false);

  useEffect(() => {
    let stale = false;
    setScraped(null);
    getJSON<Media>(`/api/show/${id}`)
      .then((m) => {
        if (stale) return;
        setMedia(m);
        getJSON<ScraperEpisode[]>(`/api/episodes?q=${encodeURIComponent(m.title.romaji || m.title.english)}&id=${id}`)
          .catch(() => [])
          .then((eps) => !stale && setScraped(eps || []));
      })
      .catch(() => !stale && setFailed(true));
    return () => {
      stale = true;
    };
  }, [id]);

  useEffect(() => {
    retries.current = 0;
    marked.current = false;
  }, [id, ep, dub]);

  useEffect(() => {
    if (!ready || media?.id !== id) return;
    let stale = false;
    setStream(null);
    setFailed(false);
    const q = new URLSearchParams({ q: media.title.romaji || media.title.english, id: `${id}`, ep: `${ep}`, quality, dub: `${dub}` });
    getJSON<StreamData>(`/api/proxy/stream?${q}`)
      .then((s) => !stale && setStream(s))
      .catch(() => !stale && setFailed(true));
    return () => {
      stale = true;
    };
  }, [ready, media, id, ep, dub, quality, attempt]);

  const handleProgress = useCallback(
    (pos: number, dur: number) => media && savePosition(infoOf(media), ep, pos, dur),
    [media, ep, savePosition],
  );
  const handleEnded = useCallback(() => {
    if (marked.current || !media) return;
    marked.current = true;
    markWatched(infoOf(media), ep);
  }, [media, ep, markWatched]);
  const handleError = useCallback((retryable: boolean) => {
    if (retryable && retries.current < MAX_RETRIES) {
      retries.current++;
      setAttempt((n) => n + 1);
    } else {
      setStream(null);
      setFailed(true);
    }
  }, []);

  const retry = () => {
    if (!media) return window.location.reload();
    retries.current = 0;
    setAttempt((n) => n + 1);
  };

  const saved = library.shows[id];
  const last = media?.nextAiringEpisode ? media.nextAiringEpisode.episode - 1 : media?.episodes || Infinity;
  const epTitle = scraped?.find((e) => e.number === ep)?.title;

  return (
    <div className="pb-24">
      <div className="mx-auto px-3 sm:px-6" style={{ maxWidth: "max(640px, min(1280px, calc((100svh - 270px) * 1.7778)))" }}>
        <Antennas />
        <div className="cabinet max-sm:rounded-[28px] max-sm:p-2">
          <div className="glass aspect-video max-sm:rounded-[20px]">
            {stream ? (
              <Player
                src={stream.url}
                subtitles={stream.subs}
                startAt={saved?.resumeEp === ep ? saved.resumeAt : 0}
                onProgress={handleProgress}
                onEnded={handleEnded}
                onError={handleError}
              />
            ) : (
              <>
                <div className="snow" />
                <div className="absolute inset-0 grid place-content-center justify-items-center gap-5 bg-(--set)/65 p-6 text-center" role="status">
                  {failed ? (
                    <>
                      <p className="max-w-[34ch] text-[clamp(17px,2.4vw,24px)] font-bold">
                        No signal for episode {ep}{dub ? " in English" : ""}
                      </p>
                      <div className="flex flex-wrap justify-center gap-3">
                        <button onClick={retry} className="btn !bg-(--on-set) !text-(--set)">Try again</button>
                        {dub && <button onClick={() => setDub(false)} className="btn btn-line !text-(--on-set)">Watch with subtitles</button>}
                      </div>
                    </>
                  ) : (
                    <p className="text-[clamp(17px,2.4vw,24px)] font-bold">Tuning in to episode {ep}</p>
                  )}
                </div>
              </>
            )}
          </div>
        </div>
      </div>

      <div className="wrap mt-8 flex flex-wrap items-start justify-between gap-x-12 gap-y-6">
        <div className="min-w-0 max-w-[46ch]">
          <h1 className="text-[clamp(26px,3vw,38px)] leading-[1.15]">{epTitle || `Episode ${ep}`}</h1>
          {media && (
            <p className="mt-2 text-[17px]">
              Episode {ep} of <Link href={`/show/${id}`} className="font-bold underline underline-offset-4">{titleOf(media.title)}</Link>
            </p>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <button onClick={() => setDub(!dub)} className="btn btn-line">{dub ? "Switch to sub" : "Switch to dub"}</button>
          {ep > 1 && <Link href={`/watch/${id}/${ep - 1}`} className="btn btn-line">Previous</Link>}
          {ep < last && <Link href={`/watch/${id}/${ep + 1}`} className="btn">Next episode</Link>}
        </div>
      </div>

      {media && (
        <section className="wrap mt-16">
          <h2 className="mb-6 text-[28px]">Episodes</h2>
          <Episodes key={id} media={media} scraped={scraped} current={ep} />
        </section>
      )}
    </div>
  );
}
