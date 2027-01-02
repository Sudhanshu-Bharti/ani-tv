"use client";

import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../../lib/types";
import { airDate, episodesURL, getJSON, infoOf, lastOut, titleOf } from "../../lib/media";
import { findSkips, type Skip } from "../../lib/skips";
import { useLibrary } from "../../lib/use-library";
import { useRoom } from "../../lib/use-room";
import { TabTitle } from "../../components/tab-title";
import { Player, Tuning } from "../../components/player";
import { Episodes } from "../../components/episodes";

interface StreamData {
  for: string;
  url: string;
  subs?: string;
  host: string;
  quality: string;
  qualities: string[] | null;
}

function find(media: Media, ep: number, dub: boolean, quality: string, dead: string[]) {
  const q = new URLSearchParams({ q: media.title.romaji || media.title.english, id: `${media.id}`, ep: `${ep}`, quality, dub: `${dub}` });
  for (const host of dead) q.append("failed", host);
  return getJSON<StreamData>(`/api/proxy/stream?${q}`);
}

export default function WatchLayout({ children }: { children: ReactNode }) {
  const params = useParams();
  const id = Number(params.id);
  const ep = Number(params.ep);
  const { library, ready, savePosition, markWatched, setDub, setQuality, setAutoplay } = useLibrary();
  const { dub, quality, autoplay } = library.settings;
  const [media, setMedia] = useState<Media | null>(null);
  const [scraped, setScraped] = useState<ScraperEpisode[] | null>(null);
  const [found, setStream] = useState<StreamData | null>(null);
  // Never play one episode's stream as another: its progress would be saved under the wrong number.
  const keyOf = (n: number) => `${n} ${dub} ${quality}`;
  const wanted = keyOf(ep);
  const stream = found?.for === wanted ? found : null;
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const dead = useRef<string[]>([]); // servers that stopped working; the rest of the show skips them too
  const [switching, setSwitching] = useState(false);
  useRoom(media?.coverImage.color);
  const marked = useRef(false);
  const at = useRef<number | null>(null); // how far into this episode we are, for when only its stream changes
  const ahead = useRef<{ for: string; stream: Promise<StreamData> } | null>(null);

  useEffect(() => {
    let stale = false;
    setScraped(null);
    getJSON<Media>(`/api/show/${id}`)
      .then((m) => {
        if (stale) return;
        setMedia(m);
        getJSON<ScraperEpisode[]>(episodesURL(m))
          .catch(() => [])
          .then((eps) => !stale && setScraped(eps || []));
      })
      .catch(() => !stale && setFailed(true));
    return () => {
      stale = true;
    };
  }, [id]);

  const idMal = media?.id === id ? media.idMal : 0;
  const [length, setLength] = useState({ for: "", seconds: 0 });
  const [skips, setSkips] = useState<Skip[]>([]);
  const handleLength = useCallback((seconds: number) => setLength({ for: wanted, seconds }), [wanted]);
  const known = length.for === wanted ? length.seconds : 0;
  useEffect(() => {
    setSkips([]);
    if (!idMal || !known) return;
    let stale = false;
    findSkips(idMal, ep, known).then((s) => !stale && setSkips(s)).catch(() => {}); // no times, no button
    return () => {
      stale = true;
    };
  }, [idMal, ep, known]);

  useEffect(() => {
    setSwitching(false);
    marked.current = false;
  }, [id, ep, dub, quality]);

  useEffect(() => {
    at.current = null;
  }, [id, ep]);

  useEffect(() => {
    if (!ready || media?.id !== id || ep > lastOut(media)) return;
    let stale = false;
    setStream(null);
    setFailed(false);
    const fetched = ahead.current?.for === wanted ? ahead.current.stream : null;
    ahead.current = null; // a retry has to look again
    (fetched ?? find(media, ep, dub, quality, dead.current))
      .then((s) => !stale && setStream({ ...s, for: wanted }))
      .catch(() => !stale && setFailed(true));
    return () => {
      stale = true;
    };
  }, [ready, media, id, ep, dub, quality, attempt]);

  const last = media ? Math.min(lastOut(media), media.episodes || Infinity) : Infinity;
  const next = ep < last ? `/watch/${id}/${ep + 1}` : undefined;

  const handleProgress = useCallback(
    (pos: number, dur: number) => {
      at.current = pos;
      if (media) savePosition(infoOf(media), ep, pos, dur);
    },
    [media, ep, savePosition],
  );
  const handleWatched = useCallback(() => {
    if (marked.current || !media) return;
    marked.current = true;
    markWatched(infoOf(media), ep);
    if (!next) return;
    const stream = find(media, ep + 1, dub, quality, dead.current);
    stream.catch(() => (ahead.current = null)); // the next page looks again and reports it
    ahead.current = { for: keyOf(ep + 1), stream };
  }, [media, ep, next, dub, quality, markWatched]);
  const host = stream?.host;
  const handleError = useCallback(() => {
    if (host) dead.current.push(host);
    setSwitching(true);
    setAttempt((n) => n + 1);
  }, [host]);

  const retry = () => {
    if (!media) return window.location.reload();
    dead.current = [];
    setSwitching(false);
    setAttempt((n) => n + 1);
  };
  useEffect(() => {
    if (!failed) return;
    window.addEventListener("online", retry);
    return () => window.removeEventListener("online", retry);
  });

  const airing = media?.nextAiringEpisode;
  const early = !!media && ep > lastOut(media);
  const saved = library.shows[id];
  // Coming back to an episode picks it up a little earlier, or from the top if it was finished.
  const resume = saved?.resumeEp === ep && saved.resumeAt < saved.resumeDur * 0.9 ? Math.max(0, saved.resumeAt - 5) : 0;
  const titleFor = (n: number) => scraped?.find((e) => e.number === n)?.title || `Episode ${n}`;
  const epTitle = titleFor(ep);
  const previous = ep > 1 ? `/watch/${id}/${ep - 1}` : undefined;

  return (
    <>
      {children}
      <TabTitle name={media ? `${ep}. ${titleOf(media.title)}` : undefined} />
      <div className="screen sm:px-6 sideways:px-0">
        <div className="relative isolate aspect-video overflow-hidden bg-black text-[#f4efe8] sm:rounded-md sideways:aspect-auto sideways:h-svh sideways:rounded-none">
          <Player
            src={stream?.url}
            subtitles={stream?.subs}
            dub={dub}
            quality={stream?.quality}
            qualities={stream?.qualities ?? []}
            onQuality={setQuality}
            startAt={at.current ?? resume}
            title={media ? `${ep}. ${epTitle}` : ""}
            previous={previous}
            next={next}
            nextTitle={`${ep + 1}. ${titleFor(ep + 1)}`}
            skips={skips}
            onLength={handleLength}
            autoplay={autoplay}
            onProgress={handleProgress}
            onWatched={handleWatched}
            onError={handleError}
          >
            {!stream && !early && !failed && !switching && <Tuning label={`Loading episode ${ep}`} />}
            {!stream && (early || failed || switching) && (
              <>
                <div className="snow" />
                <div className="player-panel" role="status">
                  <p className="player-say">
                    {early ? (airing?.episode === ep ? `Episode ${ep} airs ${airDate(airing.airingAt)}` : `Episode ${ep} isn’t out yet`) : failed ? `No ${dub ? "dub " : ""}signal for episode ${ep}` : "That server stopped. Trying another"}
                  </p>
                  {early && <Link href={`/show/${id}`} className="btn">Back to the show</Link>}
                  {failed && (
                    <div className="flex flex-wrap justify-center gap-3">
                      <button onClick={retry} className="btn">Try again</button>
                      {dub && <button onClick={() => setDub(false)} className="btn btn-line">Watch with subtitles</button>}
                    </div>
                  )}
                </div>
              </>
            )}
          </Player>
        </div>
      </div>

      <div className="wrap mt-8 flex flex-wrap items-start justify-between gap-x-12 gap-y-6 max-sm:mt-5 max-sm:gap-y-5">
        <div className="min-w-0 max-w-[720px]">
          <h1 className="text-[clamp(28px,3.4vw,50px)] break-words">{epTitle}</h1>
          {media && (
            <p className="mt-3 text-[18px]">
              Episode {ep} of <Link href={`/show/${id}`} className="py-2.5 font-bold underline decoration-2 underline-offset-[6px]">{titleOf(media.title)}</Link>
            </p>
          )}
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

      {media && (
        <section className="wrap mt-20 max-sm:mt-10">
          <h2 className="mb-8 max-sm:mb-4">Episodes</h2>
          <Episodes key={id} media={media} scraped={scraped} current={ep} />
        </section>
      )}
    </>
  );
}
