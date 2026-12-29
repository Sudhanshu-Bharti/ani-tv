"use client";

import { useSyncExternalStore, useCallback } from "react";
import type { Library, LibraryShow } from "./types";

const KEY = "ani-tv-library";
const MAX_HISTORY = 500;

function empty(): Library {
  return {
    shows: {},
    watchLater: [],
    completed: [],
    history: [],
    settings: { dub: false, quality: "best" },
  };
}

function read(): Library {
  if (typeof window === "undefined") return empty();
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...empty(), ...JSON.parse(raw) } : empty();
  } catch {
    return empty();
  }
}

function write(lib: Library) {
  localStorage.setItem(KEY, JSON.stringify(lib));
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

let cache: Library | null = null;

function subscribe(cb: () => void) {
  const handler = (e: StorageEvent) => {
    if (e.key === KEY || e.key === null) {
      cache = null;
      cb();
    }
  };
  window.addEventListener("storage", handler);
  return () => window.removeEventListener("storage", handler);
}

function getSnapshot(): Library {
  if (!cache) cache = read();
  return cache;
}

function getServerSnapshot(): Library {
  return empty();
}

export function useLibrary() {
  const library = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);

  const markWatched = useCallback(
    (id: number, title: string, total: number, ep: number) => {
      const lib = read();
      const show: LibraryShow = lib.shows[id] || {
        id, title, total, watched: [], lastEp: 0, updatedAt: 0,
        dub: lib.settings.dub, cover: "", color: "", resumeEp: 0, resumeAt: 0, resumeDur: 0,
      };
      if (!show.watched.includes(ep)) show.watched.push(ep);
      show.lastEp = Math.max(show.lastEp, ep);
      show.updatedAt = Date.now();
      show.title = title;
      show.total = total;
      lib.shows[id] = show;

      lib.history.unshift({ showId: id, title, ep, at: Date.now() });
      if (lib.history.length > MAX_HISTORY) lib.history.length = MAX_HISTORY;

      if (total > 0 && show.watched.length >= total && !lib.completed.includes(id)) {
        lib.completed.push(id);
      }

      cache = null;
      write(lib);
    },
    [],
  );

  const savePosition = useCallback(
    (id: number, title: string, total: number, ep: number, pos: number, dur: number) => {
      const lib = read();
      const show: LibraryShow = lib.shows[id] || {
        id, title, total, watched: [], lastEp: 0, updatedAt: 0,
        dub: lib.settings.dub, cover: "", color: "", resumeEp: 0, resumeAt: 0, resumeDur: 0,
      };
      show.resumeEp = ep;
      show.resumeAt = pos;
      show.resumeDur = dur;
      show.updatedAt = Date.now();
      show.title = title;
      show.total = total;
      lib.shows[id] = show;
      cache = null;
      write(lib);
    },
    [],
  );

  const toggleWatchLater = useCallback(
    (id: number, title: string, cover: string, color: string) => {
      const lib = read();
      const idx = lib.watchLater.indexOf(id);
      if (idx >= 0) {
        lib.watchLater.splice(idx, 1);
      } else {
        lib.watchLater.push(id);
        if (!lib.shows[id]) {
          lib.shows[id] = {
            id, title, total: 0, watched: [], lastEp: 0,
            updatedAt: Date.now(), dub: lib.settings.dub,
            cover, color, resumeEp: 0, resumeAt: 0, resumeDur: 0,
          };
        }
      }
      cache = null;
      write(lib);
    },
    [],
  );

  const continueWatching = useCallback((): LibraryShow[] => {
    return Object.values(library.shows)
      .filter((s) => !library.completed.includes(s.id) && s.lastEp > 0)
      .sort((a, b) => b.updatedAt - a.updatedAt);
  }, [library]);

  const nextEp = useCallback(
    (id: number): number => {
      const show = library.shows[id];
      if (!show) return 1;
      return show.lastEp + 1;
    },
    [library],
  );

  const isInWatchLater = useCallback(
    (id: number): boolean => library.watchLater.includes(id),
    [library],
  );

  return { library, markWatched, savePosition, toggleWatchLater, continueWatching, nextEp, isInWatchLater };
}
