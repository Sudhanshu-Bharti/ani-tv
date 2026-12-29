"use client";

import { useState } from "react";
import Link from "next/link";
import { useLibrary } from "../lib/use-library";

type Tab = "watching" | "watchLater" | "completed" | "history";

export default function ListPage() {
  const [tab, setTab] = useState<Tab>("watching");
  const { library, continueWatching, nextEp } = useLibrary();

  const tabs: { key: Tab; label: string }[] = [
    { key: "watching", label: "Watching" },
    { key: "watchLater", label: "Watch Later" },
    { key: "completed", label: "Completed" },
    { key: "history", label: "History" },
  ];

  const watching = continueWatching();
  const watchLater = library.watchLater
    .map((id) => library.shows[id])
    .filter(Boolean);
  const completed = library.completed
    .map((id) => library.shows[id])
    .filter(Boolean);

  function timeAgo(ts: number): string {
    const diff = Date.now() - ts;
    const mins = Math.floor(diff / 60_000);
    if (mins < 60) return `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}h ago`;
    const days = Math.floor(hrs / 24);
    return `${days}d ago`;
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-white">My List</h1>

      <div className="flex gap-1 bg-white/5 rounded-lg p-1">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={`flex-1 text-sm py-2 rounded-md transition-colors ${
              tab === t.key
                ? "bg-purple-600 text-white"
                : "text-gray-400 hover:text-white"
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === "watching" && (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
          {watching.map((show) => (
            <Link
              key={show.id}
              href={`/watch/${show.id}/${nextEp(show.id)}`}
              className="group block overflow-hidden rounded-lg bg-white/5 hover:bg-white/10 transition-colors"
            >
              <div className="aspect-[2/3] relative">
                {show.cover ? (
                  <img src={show.cover} alt={show.title} className="w-full h-full object-cover" loading="lazy" />
                ) : (
                  <div className="w-full h-full" style={{ background: show.color || "#1a1a2e" }} />
                )}
                <div className="absolute bottom-0 left-0 right-0 p-2 bg-gradient-to-t from-black/80 to-transparent">
                  <p className="text-xs text-white font-medium truncate">{show.title}</p>
                  <p className="text-[10px] text-gray-400">
                    ep {show.lastEp}{show.total > 0 ? `/${show.total}` : ""}
                  </p>
                  {show.resumeDur > 0 && (
                    <div className="mt-1 h-0.5 rounded-full bg-white/20">
                      <div
                        className="h-full rounded-full bg-purple-500"
                        style={{ width: `${Math.min(100, (show.resumeAt / show.resumeDur) * 100)}%` }}
                      />
                    </div>
                  )}
                </div>
              </div>
            </Link>
          ))}
          {watching.length === 0 && (
            <p className="col-span-full text-gray-500 text-center py-16">
              Nothing here yet. Start watching something!
            </p>
          )}
        </div>
      )}

      {tab === "watchLater" && (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
          {watchLater.map((show) => (
            <Link
              key={show.id}
              href={`/show/${show.id}`}
              className="group block overflow-hidden rounded-lg bg-white/5 hover:bg-white/10 transition-colors"
            >
              <div className="aspect-[2/3] relative">
                {show.cover ? (
                  <img src={show.cover} alt={show.title} className="w-full h-full object-cover" loading="lazy" />
                ) : (
                  <div className="w-full h-full" style={{ background: show.color || "#1a1a2e" }} />
                )}
                <div className="absolute bottom-0 left-0 right-0 p-2 bg-gradient-to-t from-black/80 to-transparent">
                  <p className="text-xs text-white font-medium truncate">{show.title}</p>
                </div>
              </div>
            </Link>
          ))}
          {watchLater.length === 0 && (
            <p className="col-span-full text-gray-500 text-center py-16">
              Add shows to your watch list from their details page.
            </p>
          )}
        </div>
      )}

      {tab === "completed" && (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
          {completed.map((show) => (
            <Link
              key={show.id}
              href={`/show/${show.id}`}
              className="group block overflow-hidden rounded-lg bg-white/5 hover:bg-white/10 transition-colors"
            >
              <div className="aspect-[2/3] relative">
                {show.cover ? (
                  <img src={show.cover} alt={show.title} className="w-full h-full object-cover" loading="lazy" />
                ) : (
                  <div className="w-full h-full" style={{ background: show.color || "#1a1a2e" }} />
                )}
                <div className="absolute bottom-0 left-0 right-0 p-2 bg-gradient-to-t from-black/80 to-transparent">
                  <p className="text-xs text-white font-medium truncate">{show.title}</p>
                  <span className="text-[10px] text-green-400">✓ Complete</span>
                </div>
              </div>
            </Link>
          ))}
          {completed.length === 0 && (
            <p className="col-span-full text-gray-500 text-center py-16">
              No completed shows yet.
            </p>
          )}
        </div>
      )}

      {tab === "history" && (
        <div className="space-y-1">
          {library.history.slice(0, 50).map((entry, i) => (
            <Link
              key={`${entry.showId}-${entry.ep}-${i}`}
              href={`/watch/${entry.showId}/${entry.ep}`}
              className="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-white/5 transition-colors"
            >
              <span className="text-sm text-gray-200 flex-1 truncate">{entry.title}</span>
              <span className="text-xs text-gray-500">ep {entry.ep}</span>
              <span className="text-xs text-gray-600">{timeAgo(entry.at)}</span>
            </Link>
          ))}
          {library.history.length === 0 && (
            <p className="text-gray-500 text-center py-16">
              No watch history yet.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
