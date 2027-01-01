// What happens to the saved list, kept apart from React and storage so it can be tested.
import type { Library, LibraryShow, ShowInfo } from "./types";

const upTo = (n: number) => Array.from({ length: n }, (_, i) => i + 1);

export function touch(lib: Library, info: ShowInfo): LibraryShow {
  const show = {
    watched: [], lastEp: 0, dub: lib.settings.dub, resumeEp: 0, resumeAt: 0, resumeDur: 0,
    ...(lib.shows[info.id] as LibraryShow | undefined),
    ...info,
    updatedAt: Date.now(),
  };
  lib.shows[info.id] = show;
  return show;
}

/** Ticks episodes on or off by hand. They don't go in the history: they weren't watched here. */
export function tick(lib: Library, info: ShowInfo, eps: number[], on: boolean) {
  const show = touch(lib, info);
  const rest = show.watched.filter((n) => !eps.includes(n));
  show.watched = on ? [...rest, ...eps] : rest;
  show.lastEp = Math.max(0, ...show.watched);
  if (on) show.hidden = false;
  else if (eps.includes(show.resumeEp)) Object.assign(show, { resumeEp: 0, resumeAt: 0, resumeDur: 0 });
  lib.completed = lib.completed.filter((id) => id !== info.id);
  if (info.total > 0 && show.watched.length >= info.total) lib.completed.push(info.id);
}

export interface Entry {
  status: string; // CURRENT, PLANNING, COMPLETED, DROPPED, PAUSED, REPEATING
  progress: number;
  updatedAt: number;
  info: ShowInfo;
}

/** Brings in what changed on AniList after `since`. Like the terminal app, it never moves progress backwards. */
export function merge(lib: Library, entries: Entry[], since: number) {
  for (const e of entries) {
    if (e.updatedAt <= since) continue;
    const { id } = e.info;
    const before = lib.shows[id]?.updatedAt ?? 0;
    if (e.status === "DROPPED") {
      if (lib.shows[id] && e.updatedAt * 1000 > before) lib.shows[id].hidden = true;
      continue;
    }
    const show = touch(lib, e.info);
    show.updatedAt = Math.max(before, e.updatedAt * 1000);
    if (e.progress > show.lastEp) {
      show.watched = [...new Set([...show.watched, ...upTo(e.progress)])];
      show.lastEp = e.progress;
      show.hidden = false;
      lib.watchLater = lib.watchLater.filter((x) => x !== id);
    } else if (!e.progress && !show.lastEp && !show.resumeEp && e.status !== "COMPLETED" && !lib.watchLater.includes(id)) {
      lib.watchLater.push(id);
    }
    if (e.status === "COMPLETED" && !lib.completed.includes(id)) lib.completed.push(id);
  }
}

/** What AniList is missing. */
export function ahead(lib: Library, entries: Entry[]) {
  const theirs = new Map(entries.map((e) => [e.info.id, e]));
  const out: { id: number; progress: number; status: string }[] = [];
  for (const show of Object.values(lib.shows)) {
    const e = theirs.get(show.id);
    if (show.lastEp > (e?.progress ?? 0)) {
      if (e?.status === "COMPLETED") continue;
      if ((e?.status === "DROPPED" || e?.status === "PAUSED") && show.updatedAt <= e.updatedAt * 1000) continue;
      const done = show.total > 0 && show.lastEp >= show.total;
      out.push({ id: show.id, progress: show.lastEp, status: done ? "COMPLETED" : e?.status === "REPEATING" ? "REPEATING" : "CURRENT" });
    } else if (!e && lib.watchLater.includes(show.id)) {
      out.push({ id: show.id, progress: 0, status: "PLANNING" });
    }
  }
  return out;
}

export interface Aired {
  mediaId: number;
  episode: number;
  airingAt: number;
}

/** Shows with an episode that came out after you last touched them, newest first. */
export function newEpisodes(lib: Library, aired: Aired[]) {
  return Object.values(lib.shows)
    .filter((s) => !s.hidden && !lib.completed.includes(s.id))
    .flatMap((show) => {
      const fresh = aired.filter((a) => a.mediaId === show.id && a.episode > show.lastEp && a.airingAt * 1000 > show.updatedAt);
      // A thousand episodes behind, this week's isn't news.
      if (!fresh.length || Math.min(...fresh.map((a) => a.episode)) > show.lastEp + 3) return [];
      const latest = fresh.reduce((a, b) => (b.episode > a.episode ? b : a));
      return [{ show, latest: latest.episode, airedAt: latest.airingAt }];
    })
    .sort((a, b) => b.airedAt - a.airedAt);
}
