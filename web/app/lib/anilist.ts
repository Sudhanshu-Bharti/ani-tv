import { useSyncExternalStore } from "react";
import type { Media } from "./types";
import { ahead, merge, type Aired, type Entry } from "./library";
import { infoOf } from "./media";
import { current, update } from "./use-library";

// The browser talks to AniList itself, so the sign-in code never reaches the server this site runs on.
// The client is the terminal app's: its redirect is AniList's own page, which shows the code to copy.
export const SIGN_IN = "https://anilist.co/api/v2/oauth/authorize?client_id=59507&response_type=token";

export class SignedOut extends Error {}

export async function ask<T>(query: string, variables: object, token?: string): Promise<T> {
  const r = await fetch("https://graphql.anilist.co", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", ...(token && { Authorization: `Bearer ${token}` }) },
    body: JSON.stringify({ query, variables }),
  });
  const body = await r.json().catch(() => null);
  const problem = body?.errors?.[0]?.message;
  if (r.status === 401 || problem === "Invalid token") throw new SignedOut();
  if (!r.ok || problem) throw new Error(problem || `AniList answered ${r.status}`);
  return body.data;
}

interface Account {
  token: string;
  name: string;
  /** The newest change on AniList already brought in. */
  since: number;
}

const KEY = "ani-tv-anilist";
let shown = { raw: null as string | null, account: null as Account | null };

function account() {
  try {
    const raw = localStorage.getItem(KEY);
    if (raw !== shown.raw) shown = { raw, account: raw ? JSON.parse(raw) : null };
  } catch {
    return null; // storage blocked or unreadable
  }
  return shown.account;
}

function setAccount(a: Account | null) {
  if (a) localStorage.setItem(KEY, JSON.stringify(a));
  else localStorage.removeItem(KEY);
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

const subscribe = (changed: () => void) => {
  window.addEventListener("storage", changed);
  return () => window.removeEventListener("storage", changed);
};

/** The linked account. An empty token means AniList signed it out. */
export const useAccount = () => useSyncExternalStore(subscribe, account, () => null);

/** Takes what AniList's page shows, or that page's whole address. */
export async function link(pasted: string) {
  const token = pasted.match(/access_token=([^&\s]+)/)?.[1] ?? pasted.trim();
  const { Viewer } = await ask<{ Viewer: { name: string } }>("{Viewer{name}}", {}, token);
  setAccount({ token, name: Viewer.name, since: 0 });
}

export const unlink = () => setAccount(null);

async function listOf({ token, name }: Account) {
  const all: Entry[] = [];
  for (let chunk = 1; ; chunk++) {
    const { MediaListCollection: col } = await ask<{
      MediaListCollection: { hasNextChunk: boolean; lists: { isCustomList: boolean; entries: (Omit<Entry, "info"> & { media: Media })[] }[] };
    }>(
      `query($n:String,$c:Int){MediaListCollection(userName:$n,type:ANIME,chunk:$c,perChunk:500){hasNextChunk lists{isCustomList entries{status progress updatedAt media{id title{romaji english} episodes coverImage{large extraLarge color}}}}}}`,
      { n: name, c: chunk },
      token,
    );
    // Custom lists repeat shows that are already in a status list.
    for (const l of col.lists) if (!l.isCustomList) all.push(...l.entries.map(({ media, ...e }) => ({ ...e, info: infoOf(media) })));
    if (!col.hasNextChunk) return all;
  }
}

let running: Promise<void> | null = null;

/** Brings the list and AniList level with each other. Safe to run at any time, as often as you like. */
export function sync(): Promise<void> {
  return (running ??= run().finally(() => (running = null)));
}

async function run() {
  const a = account();
  if (!a?.token) return;
  try {
    const entries = await listOf(a);
    if (account()?.token !== a.token) return; // unlinked while asking
    update((lib) => merge(lib, entries, a.since));
    let since = Math.max(a.since, ...entries.map((e) => e.updatedAt));
    setAccount({ ...a, since });
    // One at a time: AniList allows 30 requests a minute, and whatever doesn't fit goes with the next sync.
    for (const show of ahead(current(), entries)) {
      if (account()?.token !== a.token) return;
      const { SaveMediaListEntry: saved } = await ask<{ SaveMediaListEntry: { updatedAt: number } }>(
        "mutation($id:Int,$progress:Int,$status:MediaListStatus){SaveMediaListEntry(mediaId:$id,progress:$progress,status:$status){updatedAt}}",
        show,
        a.token,
      );
      since = Math.max(since, saved.updatedAt);
      if (account()?.token === a.token) setAccount({ ...a, since }); // our own change isn't news next time
    }
  } catch (e) {
    if (e instanceof SignedOut && account()?.token === a.token) setAccount({ ...a, token: "" });
    throw e;
  }
}

const DAY = 86_400;

export const airedLately = (ids: number[]) => {
  const now = Math.floor(Date.now() / 1000);
  return ask<{ Page: { airingSchedules: Aired[] } }>(
    "query($ids:[Int],$from:Int,$to:Int){Page(perPage:50){airingSchedules(mediaId_in:$ids,airingAt_greater:$from,airingAt_lesser:$to,sort:TIME_DESC){mediaId episode airingAt}}}",
    { ids, from: now - 14 * DAY, to: now },
  ).then((d) => d.Page.airingSchedules);
};
