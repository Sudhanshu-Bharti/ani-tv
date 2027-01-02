"use client";

import { useState } from "react";
import Link from "next/link";
import { Tabs } from "radix-ui";
import type { LibraryShow } from "../lib/types";
import { setAdult, useAdult } from "../lib/adult";
import { smaller } from "../lib/media";
import { useLibrary } from "../lib/use-library";
import { useRoom } from "../lib/use-room";
import { TabTitle } from "../components/tab-title";
import { Cassette } from "../components/cassette";
import { Poster } from "../components/poster";
import { AniListLink } from "../components/anilist";
import { Install } from "../components/install";
import { NewEpisodes } from "../components/new-episodes";

let lastTab = "watching"; // coming back from a show finds its tab still open

export default function ListPage() {
  const [tab, setTab] = useState(lastTab);
  const [moved, setMoved] = useState(false);
  const { library, ready, watching } = useLibrary();
  const adult = useAdult();
  useRoom();
  const pick = (ids: number[]) => ids.map((id) => library.shows[id]).filter(Boolean);
  const history = library.history.slice(0, 100);

  const tabs = [
    {
      key: "watching", label: "Watching", count: watching.length, empty: "Start an episode and it waits for you here.",
      body: <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">{watching.map((s) => <Cassette key={s.id} show={s} library={library} />)}</div>,
    },
    { key: "later", label: "Saved", count: pick(library.watchLater).length, empty: "Add a show to your list and it shows up here.", body: <Boxes shows={pick(library.watchLater)} /> },
    { key: "finished", label: "Finished", count: pick(library.completed).length, empty: "Watch every episode of a show and it lands here.", body: <Boxes shows={pick(library.completed)} /> },
    {
      key: "history", label: "History", count: library.history.length, empty: "Episodes you finish are kept here.",
      body: (
        <ul className="max-w-4xl divide-y-2 divide-line border-y-2 border-line">
          {history.map((h, i) => (
            <li key={`${h.at}-${i}`}>
              <Link href={`/watch/${h.showId}/${h.ep}`} className="flex items-center gap-4 py-3 hover:bg-wash">
                {library.shows[h.showId]?.cover ? (
                  <img src={smaller(library.shows[h.showId].cover, "medium")} alt="" loading="lazy" className="h-16 w-[46px] shrink-0 rounded-[2px] object-cover" />
                ) : (
                  <span className="h-16 w-[46px] shrink-0 rounded-[2px] bg-wash" />
                )}
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[18px] font-bold">{h.title}</span>
                  <span className="text-[16px] text-soft">Episode {h.ep}</span>
                </span>
                <time dateTime={new Date(h.at).toISOString()} className="shrink-0 text-[16px] text-soft">
                  {new Date(h.at).toLocaleDateString(undefined, { day: "numeric", month: "short" })}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      ),
    },
  ];

  return (
    <div className="wrap flex flex-col pt-6 max-sm:pt-0">
      <TabTitle name="My list" />
      <h1 className="max-sm:sr-only text-[clamp(48px,9vw,132px)]">My list</h1>
      <div className="mt-6 max-sm:order-1 max-sm:mt-12">{ready && <AniListLink />}</div>
      <NewEpisodes className="mt-12 max-sm:mt-3" />
      <Tabs.Root value={tab} onValueChange={(t) => {
        scrollTo(0, 0);
        setTab((lastTab = t));
        setMoved(true);
      }}>
        <Tabs.List aria-label="My list" className="strip mt-10 mb-12 flex flex-wrap gap-1.5 sm:gap-2">
          {tabs.map((t) => (
            <Tabs.Trigger key={t.key} value={t.key} className="tag gap-2 max-sm:px-2.5">
              {t.label}
              {t.count > 0 && <span className="font-medium tabular-nums max-sm:sr-only">{t.count}</span>}
            </Tabs.Trigger>
          ))}
        </Tabs.List>
        {ready && tabs.map((t) => (
          <Tabs.Content key={t.key} value={t.key} className={`rounded-[3px] ${moved ? "arrive" : ""}`}>
            {t.count ? t.body : (
              <div className="py-6">
                <p className="max-w-[22ch] text-[clamp(22px,2.6vw,34px)] leading-snug font-bold text-balance">{t.empty}</p>
                <Link href="/" className="btn mt-8">Back to the shelf</Link>
              </div>
            )}
          </Tabs.Content>
        ))}
      </Tabs.Root>
      <Install className="order-1 mt-12" />
      {adult && (
        <button onClick={() => setAdult(adult === "hidden" ? "ask" : "hidden")} aria-pressed={adult !== "hidden"} className="tag order-1 mt-20 gap-2.5 self-start max-sm:mt-10">
          18+ section <span className="font-medium">{adult === "hidden" ? "hidden" : "shown"}</span>
        </button>
      )}
    </div>
  );
}

function Boxes({ shows }: { shows: LibraryShow[] }) {
  return (
    <div className="posters">
      {shows.map((s) => <Poster key={s.id} id={s.id} title={s.title} cover={s.cover} color={s.color} />)}
    </div>
  );
}
