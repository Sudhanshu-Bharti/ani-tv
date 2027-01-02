"use client";

import { ViewTransition, useCallback, useEffect, useState, type CSSProperties } from "react";
import { notFound } from "next/navigation";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../../lib/types";
import { coverOf, episodesOf, episodesURL, getJSON, infoOf, peek, recall, remember, scoreOf, smaller, synopsisOf, titleOf } from "../../lib/media";
import { useLibrary } from "../../lib/use-library";
import { useRoom } from "../../lib/use-room";
import { Episodes } from "../../components/episodes";
import { TabTitle } from "../../components/tab-title";
import { MoreLikeThis } from "../../components/more-like-this";
import { PlayButton } from "../../components/play-button";
import { Icon } from "../../components/typicon";
import { WatchOrder } from "../../components/watch-order";
import { AudioChoice } from "../../components/ui";

const STATUS: Record<string, string> = {
  RELEASING: "Airing",
  FINISHED: "Finished",
  HIATUS: "On hiatus",
  CANCELLED: "Cancelled",
};

/** `found` is what the server knew when it made the page, up to a day ago. */
export function Show({ id, found }: { id: number; found?: Media }) {
  const [media, setMedia] = useState(() => peek<Media>(`/api/show/${id}`) ?? found ?? recall(id));
  const [scraped, setScraped] = useState(() => media && peek<ScraperEpisode[]>(episodesURL(media)));
  const [failed, setFailed] = useState(false);
  const [missing, setMissing] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const { library, ready, toggleWatchLater } = useLibrary();
  useRoom(media?.coverImage.color);

  const load = useCallback(() => {
    setFailed(false);
    getJSON<Media>(`/api/show/${id}`)
      .then((m) => {
        remember([m]);
        setMedia(m);
        return getJSON<ScraperEpisode[]>(episodesURL(m))
          .catch(() => [])
          .then((eps) => setScraped(eps || []));
      })
      .catch((e: Error) => {
        if (/^40[04]$/.test(e.message)) return setMissing(true);
        setFailed(true);
        setScraped((eps) => eps ?? []);
      });
  }, [id]);
  useEffect(load, [load]);

  if (missing) notFound();
  if (failed && !media) {
    return (
      <div className="wrap py-24">
        <TabTitle />
        <h1 className="text-[clamp(40px,6vw,88px)]">This show didn&rsquo;t load</h1>
        <p className="mt-3 text-[18px]">Check your connection and try again.</p>
        <button onClick={load} className="btn mt-8">Try again</button>
      </div>
    );
  }
  if (!media) {
    return (
      <div className="wrap grid gap-x-16 gap-y-10 pt-8 md:grid-cols-[minmax(0,5fr)_minmax(0,8fr)]" aria-hidden>
        <TabTitle />
        <div className="aspect-[5/7] w-52 rounded-[3px] bg-wash md:w-full" />
        <div className="h-24 max-w-xl bg-wash" />
      </div>
    );
  }

  const title = titleOf(media.title);
  const saved = library.watchLater.includes(id);
  const synopsis = synopsisOf(media);
  const season = media.season && media.seasonYear ? `${media.season[0]}${media.season.slice(1).toLowerCase()} ${media.seasonYear}` : "";
  const facts = [
    ["Rating", scoreOf(media) && `${scoreOf(media)} of 10`],
    ["Length", episodesOf(media)],
    ["Status", STATUS[media.status]],
    ["Season", season],
  ].filter(([, value]) => value);
  const names = [media.title.native, media.title.romaji].filter((t) => t && t.toLowerCase() !== title.toLowerCase());

  return (
    <>
      <TabTitle name={title} />
      <div className="wrap grid gap-x-[clamp(32px,6vw,96px)] gap-y-10 pt-8 max-md:gap-y-7 max-md:pt-6 max-sm:pt-2 md:grid-cols-[minmax(0,5fr)_minmax(0,8fr)] sideways:pt-4">
        <div className="group px-3 max-md:w-[clamp(140px,27svh,240px)] md:max-w-[440px]">
          <div className="case md:sticky md:top-8" style={{ "--tape": media.coverImage.color || undefined } as CSSProperties}>
            <div className="case-box -rotate-3">
              <ViewTransition name={`cover-${id}`} share="tape-out" default="none">
                {/* The copy the last page had shows until the full one is here. onLoad is there so that React doesn't hold the slide for it. */}
                <img src={coverOf(media)} alt="" onLoad={() => {}} style={{ backgroundImage: `url("${smaller(coverOf(media), "medium")}")`, backgroundSize: "cover" }} />
              </ViewTransition>
            </div>
          </div>
        </div>

        <div className="min-w-0">
          <h1 className={`break-words ${title.length > 34 ? "text-[clamp(32px,4vw,60px)]" : "text-[clamp(40px,6vw,92px)]"}`}>{title}</h1>
          {names.length > 0 && <p className="mt-4 text-[19px] font-bold">{names.join(" / ")}</p>}

          <div className="actions actions-stacked mt-8 flex flex-wrap items-center gap-3 max-sm:mt-6">
            <PlayButton media={media} />
            <button onClick={() => toggleWatchLater(infoOf(media))} aria-pressed={saved} className="btn btn-line">
              <Icon name={saved ? "tick" : "plus"} className="-ml-1 h-6 w-6" />
              {saved ? "In my list" : "Add to my list"}
            </button>
            <AudioChoice />
          </div>

          {synopsis && (
            <div className="mt-9 max-w-[64ch] text-[18px] leading-relaxed">
              <p className={expanded ? "" : "line-clamp-5"}>{synopsis}</p>
              {synopsis.length > 340 && (
                <button onClick={() => setExpanded(!expanded)} aria-expanded={expanded} className="more">
                  {expanded ? "Show less" : "Read more"}
                </button>
              )}
            </div>
          )}

          <dl className="mt-10 grid grid-cols-2 border-t-[3px] border-ink sm:flex sm:justify-between sm:gap-8">
            {facts.map(([name, value]) => (
              <div key={name} className="py-4 pr-4">
                <dt className="text-[15px] text-soft">{name}</dt>
                <dd className="mt-0.5 text-[18px] font-bold">{value}</dd>
              </div>
            ))}
          </dl>

          <div className="mt-4 flex flex-wrap gap-2">
            {media.genres?.map((g) => (
              <Link key={g} href={`/search?genre=${encodeURIComponent(g)}`} className="tag">{g}</Link>
            ))}
          </div>

          <WatchOrder media={media} />
        </div>
      </div>

      <section className="wrap mt-24 max-sm:mt-12">
        <h2 className="mb-8 max-sm:mb-4">Episodes</h2>
        {/* What's out, and when the next one airs, depend on the visitor's clock. */}
        {ready ? <Episodes key={id} media={media} scraped={scraped} /> : <p className="text-[17px] text-soft">Loading episodes</p>}
      </section>
      <MoreLikeThis media={media} />
    </>
  );
}
