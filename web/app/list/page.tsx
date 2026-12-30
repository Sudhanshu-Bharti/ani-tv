"use client";

import { useState } from "react";
import Link from "next/link";
import type { LibraryShow } from "../lib/types";
import { nextEpisode, resumeFraction, useLibrary } from "../lib/use-library";
import { Poster } from "../components/poster";
import { Antennas } from "../components/tv";

type Tab = "watching" | "later" | "finished" | "history";

const EMPTY: Record<Tab, string> = {
  watching: "Start an episode and it waits for you here.",
  later: "Add a show to your list and it shows up here.",
  finished: "Watch every episode of a show and it lands here.",
  history: "Episodes you finish are kept here.",
};

export default function ListPage() {
  const [tab, setTab] = useState<Tab>("watching");
  const { library, ready, watching } = useLibrary();
  const pick = (ids: number[]) => ids.map((id) => library.shows[id]).filter(Boolean);
  const later = pick(library.watchLater);
  const finished = pick(library.completed);
  const history = library.history.slice(0, 100);

  const tabs: { key: Tab; label: string; count: number }[] = [
    { key: "watching", label: "Watching", count: watching.length },
    { key: "later", label: "Saved", count: later.length },
    { key: "finished", label: "Finished", count: finished.length },
    { key: "history", label: "History", count: library.history.length },
  ];
  const shows: LibraryShow[] = tab === "watching" ? watching : tab === "later" ? later : finished;
  const empty = tab === "history" ? !history.length : !shows.length;

  return (
    <div className="wrap pt-6 pb-24">
      <h1 className="text-[clamp(40px,5vw,64px)] leading-tight">My list</h1>
      <div className="mt-6 mb-10 flex flex-wrap gap-2" role="group" aria-label="Show">
        {tabs.map((t) => (
          <button key={t.key} className="chip gap-2" aria-pressed={tab === t.key} onClick={() => setTab(t.key)}>
            {t.label}
            {t.count > 0 && <span className="tabular-nums">{t.count}</span>}
          </button>
        ))}
      </div>

      {!ready ? null : empty ? (
        <div className="mx-auto max-w-xl py-6 text-center">
          <Antennas />
          <div className="cabinet">
            <div className="glass grid aspect-video place-content-center justify-items-center gap-6 p-6">
              <p className="max-w-[26ch] text-[20px] font-bold text-balance">{EMPTY[tab]}</p>
              <Link href="/search" className="btn !bg-(--on-set) !text-(--set)">Browse anime</Link>
            </div>
          </div>
        </div>
      ) : tab === "history" ? (
        <ul className="max-w-3xl">
          {history.map((h, i) => (
            <li key={`${h.at}-${i}`}>
              <Link href={`/watch/${h.showId}/${h.ep}`} className="-mx-4 flex items-center gap-4 rounded-2xl px-4 py-2.5 hover:bg-wash">
                <span className="h-14 w-10 shrink-0 overflow-hidden rounded-lg bg-wash">
                  {library.shows[h.showId]?.cover && <img src={library.shows[h.showId].cover} alt="" loading="lazy" className="h-full w-full object-cover" />}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[17px] font-bold">{h.title}</span>
                  <span className="text-[15px] text-soft">Episode {h.ep}</span>
                </span>
                <time dateTime={new Date(h.at).toISOString()} className="shrink-0 text-[15px] text-soft">
                  {new Date(h.at).toLocaleDateString(undefined, { day: "numeric", month: "short" })}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      ) : (
        <div className="posters">
          {shows.map((s) => {
            const ep = nextEpisode(library, s.id);
            const done = resumeFraction(s, ep);
            return (
              <Poster
                key={s.id}
                href={tab === "watching" ? `/watch/${s.id}/${ep}` : `/show/${s.id}`}
                title={s.title}
                cover={s.cover}
                color={s.color}
              >
                {tab === "watching" && <p className="mt-1 text-[14px] text-soft">Episode {ep}{s.total ? ` of ${s.total}` : ""}</p>}
                {tab === "watching" && done > 0 && (
                  <span className="mt-2 block h-1.5 overflow-hidden rounded-full bg-line">
                    <span className="block h-full rounded-full bg-disc" style={{ width: `${done * 100}%` }} />
                  </span>
                )}
              </Poster>
            );
          })}
        </div>
      )}
    </div>
  );
}
