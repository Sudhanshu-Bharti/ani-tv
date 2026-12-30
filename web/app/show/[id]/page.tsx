"use client";

import { useCallback, useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import type { Media, ScraperEpisode } from "../../lib/types";
import { episodesOf, getJSON, infoOf, scoreOf, synopsisOf, titleOf } from "../../lib/media";
import { nextEpisode, useLibrary } from "../../lib/use-library";
import { Episodes } from "../../components/episodes";

const STATUS: Record<string, string> = {
  RELEASING: "Airing",
  FINISHED: "Finished",
  HIATUS: "On hiatus",
  CANCELLED: "Cancelled",
};

export default function ShowPage() {
  const id = Number(useParams().id);
  const [media, setMedia] = useState<Media | null>(null);
  const [scraped, setScraped] = useState<ScraperEpisode[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const { library, toggleWatchLater, setDub } = useLibrary();

  const load = useCallback(() => {
    setFailed(false);
    getJSON<Media>(`/api/show/${id}`)
      .then((m) => {
        setMedia(m);
        return getJSON<ScraperEpisode[]>(`/api/episodes?q=${encodeURIComponent(m.title.romaji || m.title.english)}&id=${id}`)
          .catch(() => [])
          .then((eps) => setScraped(eps || []));
      })
      .catch(() => setFailed(true));
  }, [id]);
  useEffect(load, [load]);

  if (failed) {
    return (
      <div className="wrap py-24">
        <h1 className="text-[40px]">This show didn&rsquo;t load</h1>
        <p className="mt-3 text-[18px]">Check your connection and try again.</p>
        <button onClick={load} className="btn mt-8">Try again</button>
      </div>
    );
  }
  if (!media) {
    return (
      <div className="wrap" aria-hidden>
        <div className="aspect-[4.75/1] min-h-40 w-full rounded-[28px] bg-wash" />
        <div className="mt-10 h-14 w-80 max-w-full rounded-full bg-wash" />
      </div>
    );
  }

  const title = titleOf(media.title);
  const ep = nextEpisode(library, id);
  const saved = library.watchLater.includes(id);
  const started = !!library.shows[id]?.lastEp || !!library.shows[id]?.resumeEp;
  const { dub } = library.settings;
  const synopsis = synopsisOf(media);
  const score = scoreOf(media);
  const season = media.season && media.seasonYear ? `${media.season[0]}${media.season.slice(1).toLowerCase()} ${media.seasonYear}` : "";
  const related = (media.relations?.edges || []).filter(
    (e) => e.node.type === "ANIME" && (e.relationType === "PREQUEL" || e.relationType === "SEQUEL"),
  );

  return (
    <div className="pb-24">
      <div className="wrap">
        {media.bannerImage && (
          <img src={media.bannerImage} alt="" className="aspect-[4.75/1] min-h-40 w-full rounded-[28px] bg-wash object-cover" />
        )}
        <div className={`grid gap-x-12 gap-y-8 md:grid-cols-[240px_minmax(0,1fr)] lg:grid-cols-[280px_minmax(0,1fr)] ${media.bannerImage ? "" : "pt-6"}`}>
          <img
            src={media.coverImage.extraLarge || media.coverImage.large}
            alt=""
            className={`relative ml-5 aspect-[5/7] w-36 bg-wash object-cover rounded-[20px] border-[6px] border-sky md:ml-6 md:w-[calc(100%-24px)] ${media.bannerImage ? "-mt-24 md:-mt-28" : ""}`}
          />
          <div className="md:pt-10">
            <h1 className="text-[clamp(36px,5vw,64px)] leading-[1.06]">{title}</h1>
            {media.title.romaji && media.title.romaji.toLowerCase() !== title.toLowerCase() && (
              <p className="mt-2 text-[18px] text-soft">{media.title.romaji}</p>
            )}
            <dl className="mt-5 flex flex-wrap gap-x-7 gap-y-2 text-[17px]">
              {score && (
                <div className="flex gap-1.5">
                  <dt className="sr-only">Rating</dt>
                  <dd className="font-bold">★ {score}</dd>
                </div>
              )}
              <dt className="sr-only">Status</dt>
              {STATUS[media.status] && <dd>{STATUS[media.status]}</dd>}
              <dt className="sr-only">Episodes</dt>
              <dd>{episodesOf(media)}</dd>
              <dt className="sr-only">Season</dt>
              {season && <dd>{season}</dd>}
            </dl>

            <div className="mt-8 flex flex-wrap items-center gap-3">
              {media.status !== "NOT_YET_RELEASED" && (
                <Link href={`/watch/${id}/${ep}`} className="btn">{started ? "Continue" : "Play"} episode {ep}</Link>
              )}
              <button onClick={() => toggleWatchLater(infoOf(media))} aria-pressed={saved} className="btn btn-line">
                {saved ? "In my list" : "Add to my list"}
              </button>
              <div className="flex gap-1 rounded-full bg-wash p-1.5" role="group" aria-label="Audio">
                <button className="chip !bg-transparent aria-pressed:!bg-ink" aria-pressed={!dub} onClick={() => setDub(false)}>Sub</button>
                <button className="chip !bg-transparent aria-pressed:!bg-ink" aria-pressed={dub} onClick={() => setDub(true)}>Dub</button>
              </div>
            </div>

            {synopsis && (
              <div className="mt-8 max-w-[68ch] text-[17px] leading-relaxed">
                <p className={expanded ? "" : "line-clamp-4"}>{synopsis}</p>
                {synopsis.length > 300 && (
                  <button onClick={() => setExpanded(!expanded)} className="mt-2 font-bold underline underline-offset-4">
                    {expanded ? "Show less" : "Read more"}
                  </button>
                )}
              </div>
            )}

            <div className="mt-7 flex flex-wrap gap-2">
              {media.genres?.map((g) => (
                <Link key={g} href={`/search?genre=${encodeURIComponent(g)}`} className="chip">{g}</Link>
              ))}
            </div>

            {related.length > 0 && (
              <ul className="mt-7 grid gap-1 text-[17px]">
                {related.map((e) => (
                  <li key={e.node.id}>
                    {e.relationType === "PREQUEL" ? "Comes after" : "Followed by"}{" "}
                    <Link href={`/show/${e.node.id}`} className="font-bold underline underline-offset-4">{titleOf(e.node.title)}</Link>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      </div>

      <section className="wrap mt-20">
        <h2 className="mb-6 text-[32px]">Episodes</h2>
        <Episodes key={id} media={media} scraped={scraped} />
      </section>
    </div>
  );
}
