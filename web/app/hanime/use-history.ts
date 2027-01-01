"use client";

import { useCallback, useSyncExternalStore } from "react";

const KEY = "hanime-history";

export interface HanimeEntry {
  slug: string;
  title: string;
  cover: string;
  position: number;
  duration: number;
  updatedAt: number;
}

export type HanimeHistory = Record<string, HanimeEntry>;

function read(): HanimeHistory {
  try {
    return JSON.parse(localStorage.getItem(KEY) || "{}");
  } catch {
    return {};
  }
}

let snap = { raw: null as string | null, obj: {} as HanimeHistory };

function snapshot(): HanimeHistory {
  try {
    const raw = localStorage.getItem(KEY);
    if (raw !== snap.raw) snap = { raw, obj: read() };
  } catch {
    return EMPTY; // storage blocked; React needs the same object each time
  }
  return snap.obj;
}

function subscribe(cb: () => void) {
  const handler = (e: StorageEvent) => {
    if (e.key === KEY || e.key === null) cb();
  };
  window.addEventListener("storage", handler);
  return () => window.removeEventListener("storage", handler);
}

function save(change: (h: HanimeHistory) => void) {
  const h = read();
  change(h);
  try {
    localStorage.setItem(KEY, JSON.stringify(h));
  } catch {
    return;
  }
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

const EMPTY: HanimeHistory = {};

export const unfinished = (e?: HanimeEntry) => !!e && e.duration > 0 && e.position / e.duration < 0.9;

export function useHanimeHistory() {
  const history = useSyncExternalStore(subscribe, snapshot, () => EMPTY);

  const saveProgress = useCallback(
    (slug: string, title: string, cover: string, pos: number, dur: number) => {
      save((h) => {
        h[slug] = { slug, title, cover, position: pos, duration: dur, updatedAt: Date.now() };
      });
    },
    [],
  );

  const forget = useCallback((slug: string) => save((h) => void delete h[slug]), []);

  const watching = Object.values(history)
    .filter(unfinished)
    .sort((a, b) => b.updatedAt - a.updatedAt)
    .slice(0, 20);

  return { history, watching, saveProgress, forget };
}
