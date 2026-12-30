"use client";

import { useState, useEffect, useCallback, useMemo } from "react";
import type { Library, LibraryShow, ShowInfo } from "./types";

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
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...empty(), ...JSON.parse(raw) } : empty();
  } catch {
    return empty();
  }
}

function update(change: (lib: Library) => void) {
  const lib = read();
  change(lib);
  try {
    localStorage.setItem(KEY, JSON.stringify(lib));
  } catch {
    return; // storage full or blocked: playback must keep going
  }
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

function touch(lib: Library, info: ShowInfo): LibraryShow {
  const show = {
    watched: [], lastEp: 0, dub: lib.settings.dub, resumeEp: 0, resumeAt: 0, resumeDur: 0,
    ...(lib.shows[info.id] as LibraryShow | undefined),
    ...info,
    updatedAt: Date.now(),
  };
  lib.shows[info.id] = show;
  return show;
}

export function nextEpisode(lib: Library, id: number): number {
  const show = lib.shows[id];
  if (!show || lib.completed.includes(id)) return 1;
  if (show.resumeEp && !show.watched.includes(show.resumeEp)) return show.resumeEp;
  const next = show.lastEp + 1;
  return show.total ? Math.min(next, show.total) : next;
}

export function resumeFraction(show: LibraryShow | undefined, ep: number): number {
  if (!show || show.resumeEp !== ep || !show.resumeDur) return 0;
  return Math.min(1, show.resumeAt / show.resumeDur);
}

export function useLibrary() {
  const [library, setLibrary] = useState<Library>(empty);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setLibrary(read());
    setReady(true);
    const handler = (e: StorageEvent) => {
      if (e.key === KEY || e.key === null) setLibrary(read());
    };
    window.addEventListener("storage", handler);
    return () => window.removeEventListener("storage", handler);
  }, []);

  const markWatched = useCallback((info: ShowInfo, ep: number) => {
    update((lib) => {
      const show = touch(lib, info);
      if (!show.watched.includes(ep)) show.watched.push(ep);
      show.lastEp = Math.max(show.lastEp, ep);
      lib.history.unshift({ showId: info.id, title: info.title, ep, at: Date.now() });
      lib.history.length = Math.min(lib.history.length, MAX_HISTORY);
      if (info.total > 0 && show.watched.length >= info.total && !lib.completed.includes(info.id)) {
        lib.completed.push(info.id);
      }
    });
  }, []);

  const savePosition = useCallback((info: ShowInfo, ep: number, pos: number, dur: number) => {
    update((lib) => {
      Object.assign(touch(lib, info), { resumeEp: ep, resumeAt: pos, resumeDur: dur });
    });
  }, []);

  const toggleWatchLater = useCallback((info: ShowInfo) => {
    update((lib) => {
      const idx = lib.watchLater.indexOf(info.id);
      if (idx >= 0) {
        lib.watchLater.splice(idx, 1);
      } else {
        lib.watchLater.push(info.id);
        touch(lib, info);
      }
    });
  }, []);

  const setDub = useCallback((dub: boolean) => {
    update((lib) => {
      lib.settings.dub = dub;
    });
  }, []);

  const watching = useMemo(
    () =>
      Object.values(library.shows)
        .filter((s) => !library.completed.includes(s.id) && (s.lastEp > 0 || s.resumeEp > 0))
        .sort((a, b) => b.updatedAt - a.updatedAt),
    [library],
  );

  return { library, ready, watching, markWatched, savePosition, toggleWatchLater, setDub };
}
