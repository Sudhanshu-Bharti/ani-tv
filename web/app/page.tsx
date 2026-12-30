"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import type { Media } from "./lib/types";
import { episodesOf, getJSON, infoOf, scoreOf, synopsisOf, titleOf } from "./lib/media";
import { recentSeasons } from "./lib/seasons";
import { nextEpisode, resumeFraction, useLibrary } from "./lib/use-library";
import { MediaPoster, PosterGhosts } from "./components/poster";
import { Antennas, DubKnob } from "./components/tv";

const CHANNELS = 8;

export default function Home() {
  const [trending, setTrending] = useState<Media[]>([]);
  const [popular, setPopular] = useState<Media[]>([]);
  const [failed, setFailed] = useState(false);
  const { library, watching } = useLibrary();
  const [season] = recentSeasons(1);

  const load = useCallback(() => {
    setFailed(false);
    getJSON<Media[]>("/api/trending").then(setTrending).catch(() => setFailed(true));
  }, []);

  useEffect(load, [load]);
  useEffect(() => {
    getJSON<Media[]>(`/api/search?season=${season.season}&year=${season.year}`).then(setPopular).catch(() => {});
  }, [season.season, season.year]);

  return (
    <div className="pb-24">
      <Television shows={trending.filter((m) => m.bannerImage).slice(0, CHANNELS)} failed={failed} onRetry={load} />

      {watching.length > 0 && (
        <section className="wrap mt-20">
          <h2 className="mb-6 text-[32px]">Pick up where you stopped</h2>
          <div className="grid gap-x-8 gap-y-5 sm:grid-cols-2 lg:grid-cols-3">
            {watching.slice(0, 6).map((show) => {
              const ep = nextEpisode(library, show.id);
              const done = resumeFraction(show, ep);
              return (
                <Link key={show.id} href={`/watch/${show.id}/${ep}`} className="flex items-center gap-4 rounded-2xl p-2 hover:bg-wash">
                  <span className="h-24 w-[68px] shrink-0 overflow-hidden rounded-xl bg-wash">
                    {show.cover && <img src={show.cover} alt="" className="h-full w-full object-cover" />}
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="line-clamp-2 text-[17px] leading-snug font-bold">{show.title}</span>
                    <span className="mt-1 block text-[15px] text-soft">Episode {ep}</span>
                    {done > 0 && (
                      <span className="mt-2.5 block h-1.5 overflow-hidden rounded-full bg-line">
                        <span className="block h-full rounded-full bg-disc" style={{ width: `${done * 100}%` }} />
                      </span>
                    )}
                  </span>
                </Link>
              );
            })}
          </div>
        </section>
      )}

      {!failed && (
        <section className="wrap mt-20">
          <h2 className="mb-6 text-[32px]">Trending now</h2>
          <div className="posters">
            {trending.length ? trending.slice(0, 12).map((m) => <MediaPoster key={m.id} media={m} />) : <PosterGhosts count={12} />}
          </div>
        </section>
      )}

      {popular.length > 0 && (
        <section className="wrap mt-20">
          <div className="mb-4 flex items-baseline justify-between gap-6">
            <h2 className="text-[32px]">Popular in {season.label.toLowerCase()}</h2>
            <Link href={`/search?season=${season.season}&year=${season.year}`} className="shrink-0 text-[17px] underline underline-offset-4">
              See all
            </Link>
          </div>
          <div className="shelf">
            {popular.map((m) => <MediaPoster key={m.id} media={m} />)}
          </div>
        </section>
      )}
    </div>
  );
}

function Television({ shows, failed, onRetry }: { shows: Media[]; failed: boolean; onRetry: () => void }) {
  const [channel, setChannel] = useState(0);
  const { library, toggleWatchLater, setDub } = useLibrary();
  const show = shows[channel];
  const turn = (by: number) => setChannel((c) => (c + by + shows.length) % shows.length);

  const ep = show ? nextEpisode(library, show.id) : 1;
  const saved = show ? library.watchLater.includes(show.id) : false;
  const score = show ? scoreOf(show) : "";

  return (
    <section className="wrap" aria-label="Trending shows, by channel">
      <Antennas />
      <div className="cabinet grid gap-4 lg:h-[clamp(410px,36vw,500px)] lg:grid-cols-[minmax(0,1fr)_148px]">
        <div className="glass aspect-[16/10] sm:aspect-[2.3/1] lg:aspect-auto">
          {show ? (
            <Link href={`/show/${show.id}`} aria-label={titleOf(show.title)} className="block h-full">
              <img src={show.bannerImage} alt="" className="h-full w-full object-cover" />
              <span key={show.id} className="snow snow-out" />
            </Link>
          ) : (
            <>
              <div className="snow" />
              {failed && (
                <div className="absolute inset-0 grid place-content-center justify-items-center gap-5 bg-(--set)/85 p-6 text-center">
                  <p className="text-xl font-bold">No signal. The trending list didn&rsquo;t load.</p>
                  <button onClick={onRetry} className="btn !bg-(--on-set) !text-(--set)">Try again</button>
                </div>
              )}
            </>
          )}
        </div>

        <div className="flex items-start justify-around gap-6 py-2 lg:flex-col lg:items-center lg:justify-start lg:py-4">
          <div className="grid justify-items-center gap-2">
            <button
              onClick={() => turn(1)}
              disabled={!show}
              aria-label="Next channel"
              className="knob"
              style={{ "--turn": `${channel * (360 / CHANNELS)}deg` } as React.CSSProperties}
            />
            <div className="flex items-center gap-1 text-[14px]">
              <button onClick={() => turn(-1)} disabled={!show} aria-label="Previous channel" className="grid h-8 w-8 place-items-center rounded-full text-lg hover:bg-wash">‹</button>
              <span className="min-w-20 text-center font-bold" aria-live="polite">Channel {channel + 1}</span>
              <button onClick={() => turn(1)} disabled={!show} aria-label="Next channel" className="grid h-8 w-8 place-items-center rounded-full text-lg hover:bg-wash">›</button>
            </div>
          </div>
          <DubKnob dub={library.settings.dub} onChange={setDub} />
          <div className="grille hidden min-h-8 w-24 flex-1 lg:block" aria-hidden />
        </div>
      </div>
      <div className="mx-auto flex w-[82%] justify-between" aria-hidden>
        <span className="h-3 w-16 rounded-b-xl border-2 border-t-0 border-ink" />
        <span className="h-3 w-16 rounded-b-xl border-2 border-t-0 border-ink" />
      </div>

      <div className="mt-8 grid min-h-[168px] items-start gap-x-12 gap-y-6 lg:grid-cols-[minmax(0,1fr)_auto]">
        {show ? (
          <>
            <div>
              <h1 className="line-clamp-2 pb-1 text-[clamp(34px,4.4vw,56px)] leading-[1.08]">{titleOf(show.title)}</h1>
              <p className="mt-3 line-clamp-2 max-w-[68ch] text-[17px] leading-relaxed text-soft">{synopsisOf(show)}</p>
            </div>
            <div className="grid gap-4 lg:justify-items-end lg:pt-2">
              <div className="flex flex-wrap gap-3">
                <Link href={`/watch/${show.id}/${ep}`} className="btn">Play episode {ep}</Link>
                <button onClick={() => toggleWatchLater(infoOf(show))} aria-pressed={saved} className="btn btn-line">
                  {saved ? "In my list" : "Add to my list"}
                </button>
              </div>
              <p className="flex gap-5 text-[16px] text-soft">
                <span>{episodesOf(show)}</span>
                {score && <span aria-label={`Rated ${score} out of 10`}>★ {score}</span>}
              </p>
            </div>
          </>
        ) : (
          !failed && (
            <div aria-hidden>
              <div className="h-12 w-72 rounded-full bg-wash" />
              <div className="mt-5 h-5 w-full max-w-xl rounded-full bg-wash" />
            </div>
          )
        )}
      </div>
    </section>
  );
}
