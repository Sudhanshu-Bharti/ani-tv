"use client";

import { useState } from "react";
import Link from "next/link";
import { useLibrary } from "../lib/use-library";

type Tab = "watching" | "watchLater" | "completed" | "history";

export default function ListPage() {
  const [tab, setTab] = useState<Tab>("watching");
  const { library, continueWatching, nextEp } = useLibrary();

  const tabs: { key: Tab; label: string; count: number }[] = [
    { key: "watching", label: "Watching", count: continueWatching().length },
    { key: "watchLater", label: "Watch Later", count: library.watchLater.length },
    { key: "completed", label: "Completed", count: library.completed.length },
    { key: "history", label: "History", count: Math.min(library.history.length, 50) },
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

  const emptyMsg: Record<Tab, string> = {
    watching: "Nothing here yet — start watching something",
    watchLater: "Add shows from their details page",
    completed: "No completed shows yet",
    history: "No watch history yet",
  };

  const showGrid = (items: { id: number; title: string; cover: string; color: string; lastEp?: number; total?: number; resumeAt?: number; resumeDur?: number }[], showProgress = false) => (
    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4 animate-in">
      {items.map((show) => (
        <Link
          key={show.id}
          href={showProgress ? `/watch/${show.id}/${nextEp(show.id)}` : `/show/${show.id}`}
          className="group block overflow-hidden rounded-xl bg-[#12101a] hover:translate-y-[-3px] transition-all duration-300 hover:shadow-lg hover:shadow-purple-500/5"
        >
          <div className="aspect-[3/4] relative overflow-hidden">
            {show.cover ? (
              <img src={show.cover} alt={show.title} className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105" loading="lazy" />
            ) : (
              <div className="w-full h-full" style={{ background: show.color || "#1a1a2e" }} />
            )}
            <div className="absolute inset-0 bg-gradient-to-t from-black via-black/30 to-transparent opacity-80" />
            <div className="absolute bottom-0 left-0 right-0 p-3 space-y-1.5">
              <p className="text-[13px] font-semibold text-white/90 line-clamp-2">{show.title}</p>
              {showProgress && show.lastEp && (
                <p className="text-[10px] text-white/30 font-medium">
                  ep {show.lastEp}{show.total && show.total > 0 ? ` / ${show.total}` : ""}
                </p>
              )}
              {showProgress && show.resumeDur && show.resumeDur > 0 && (
                <div className="h-0.5 rounded-full bg-white/[0.06] overflow-hidden">
                  <div
                    className="h-full rounded-full bg-purple-500/70"
                    style={{ width: `${Math.min(100, ((show.resumeAt || 0) / show.resumeDur) * 100)}%` }}
                  />
                </div>
              )}
              {!showProgress && tab === "completed" && (
                <span className="text-[10px] text-emerald-400/50 font-medium">Completed</span>
              )}
            </div>
          </div>
        </Link>
      ))}
    </div>
  );

  return (
    <div className="max-w-[1400px] mx-auto px-6 pt-24 pb-12 space-y-8">
      <h1 className="text-3xl font-bold text-white tracking-tight">My List</h1>

      <div className="flex gap-1 p-1 bg-white/[0.03] rounded-xl border border-white/[0.04]">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={`flex-1 text-xs py-2.5 rounded-lg transition-all font-semibold tracking-wide ${
              tab === t.key
                ? "bg-white/[0.08] text-white shadow-sm"
                : "text-white/30 hover:text-white/50"
            }`}
          >
            {t.label}
            {t.count > 0 && (
              <span className={`ml-1.5 text-[10px] ${tab === t.key ? "text-white/40" : "text-white/15"}`}>
                {t.count}
              </span>
            )}
          </button>
        ))}
      </div>

      {tab === "watching" && watching.length > 0 && showGrid(watching, true)}
      {tab === "watchLater" && watchLater.length > 0 && showGrid(watchLater)}
      {tab === "completed" && completed.length > 0 && showGrid(completed)}

      {tab === "history" && library.history.length > 0 && (
        <div className="space-y-0.5 rounded-xl overflow-hidden animate-in">
          {library.history.slice(0, 50).map((entry, i) => (
            <Link
              key={`${entry.showId}-${entry.ep}-${i}`}
              href={`/watch/${entry.showId}/${entry.ep}`}
              className="flex items-center gap-4 px-4 py-3 hover:bg-white/[0.03] transition-colors rounded-lg"
            >
              <span className="text-sm text-white/60 flex-1 truncate font-medium">{entry.title}</span>
              <span className="text-[10px] text-white/20 bg-white/[0.04] px-2 py-0.5 rounded font-mono">ep {entry.ep}</span>
              <span className="text-[10px] text-white/15 w-16 text-right font-mono">{timeAgo(entry.at)}</span>
            </Link>
          ))}
        </div>
      )}

      {((tab === "watching" && watching.length === 0) ||
        (tab === "watchLater" && watchLater.length === 0) ||
        (tab === "completed" && completed.length === 0) ||
        (tab === "history" && library.history.length === 0)) && (
        <div className="text-center py-24">
          <p className="text-white/15 text-sm">{emptyMsg[tab]}</p>
        </div>
      )}
    </div>
  );
}
