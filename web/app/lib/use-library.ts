"use client";

import { useCallback, useMemo, useSyncExternalStore } from "react";
import type { Library, LibraryShow, ShowInfo } from "./types";
import { tick, touch } from "./library";

const KEY = "ani-tv-library";
const MAX_HISTORY = 500;

function empty(): Library {
  return {
    shows: {},
    watchLater: [],
    completed: [],
    history: [],
    settings: { dub: false, quality: "auto", autoplay: true },
  };
}

function read(raw = localStorage.getItem(KEY)): Library {
  const lib = empty();
  if (!raw) return lib;
  const saved = JSON.parse(raw);
  const settings = { ...lib.settings, ...saved.settings };
  if (settings.quality === "best") settings.quality = "auto"; // the old default, which nobody could pick
  return { ...lib, ...saved, settings };
}

const EMPTY = empty();
let shown = { raw: null as string | null, lib: EMPTY };

// React needs the same object back until the stored text changes.
function snapshot(): Library {
  try {
    const raw = localStorage.getItem(KEY);
    if (raw !== shown.raw) shown = { raw, lib: read(raw) };
  } catch {
    return EMPTY; // storage blocked or unreadable
  }
  return shown.lib;
}

function subscribe(changed: () => void) {
  const handler = (e: StorageEvent) => {
    if (e.key === KEY || e.key === null) changed();
  };
  window.addEventListener("storage", handler);
  return () => window.removeEventListener("storage", handler);
}

const never = () => () => {};

/** The list as it is saved right now. */
export const current = snapshot;

export function update(change: (lib: Library) => void) {
  let lib: Library;
  try {
    lib = read();
  } catch {
    lib = empty();
  }
  change(lib);
  try {
    localStorage.setItem(KEY, JSON.stringify(lib));
  } catch {
    return; // storage full or blocked: playback must keep going
  }
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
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
  const library = useSyncExternalStore(subscribe, snapshot, () => EMPTY);
  const ready = useSyncExternalStore(never, () => true, () => false);

  const markWatched = useCallback((info: ShowInfo, ep: number) => {
    update((lib) => {
      const show = touch(lib, info);
      show.hidden = false;
      if (!show.watched.includes(ep)) show.watched.push(ep);
      show.lastEp = Math.max(show.lastEp, ep);
      lib.history.unshift({ showId: info.id, title: info.title, ep, at: Date.now() });
      lib.history.length = Math.min(lib.history.length, MAX_HISTORY);
      if (info.total > 0 && show.watched.length >= info.total && !lib.completed.includes(info.id)) {
        lib.completed.push(info.id);
      }
    });
  }, []);

  const setWatched = useCallback((info: ShowInfo, eps: number[], on: boolean) => update((lib) => tick(lib, info, eps, on)), []);

  const savePosition = useCallback((info: ShowInfo, ep: number, pos: number, dur: number) => {
    update((lib) => {
      Object.assign(touch(lib, info), { resumeEp: ep, resumeAt: pos, resumeDur: dur, hidden: false });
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

  const setQuality = useCallback((quality: string) => {
    update((lib) => {
      lib.settings.quality = quality;
    });
  }, []);

  const setAutoplay = useCallback((autoplay: boolean) => {
    update((lib) => {
      lib.settings.autoplay = autoplay;
    });
  }, []);

  const stopWatching = useCallback((id: number) => {
    update((lib) => {
      if (lib.shows[id]) lib.shows[id].hidden = true;
    });
  }, []);

  const watching = useMemo(
    () =>
      Object.values(library.shows)
        .filter((s) => !s.hidden && !library.completed.includes(s.id) && (s.lastEp > 0 || s.resumeEp > 0))
        .sort((a, b) => b.updatedAt - a.updatedAt),
    [library],
  );

  return { library, ready, watching, markWatched, setWatched, savePosition, toggleWatchLater, setDub, setQuality, setAutoplay, stopWatching };
}
