import type { Media, Related, ShowInfo } from "./types";

export async function getJSON<T>(url: string): Promise<T> {
  const r = await fetch(url);
  if (!r.ok) throw new Error(`${r.status}`);
  const data = await r.json();
  fetched.set(url, data);
  return data;
}

// Answers this tab already has. Pages draw these at once, so Back returns to a page of the same
// height and the browser can put you where you were; they still ask again for fresh ones.
const fetched = new Map<string, unknown>();
export const peek = <T>(url: string) => (fetched.get(url) as T | undefined) ?? null;

// Shows this tab has already loaded, so a show's page can open with its cover in place.
const seen = new Map<number, Media>();
export const remember = (media: Media[]) => media.forEach((m) => seen.set(m.id, m));
export const recall = (id: number) => seen.get(id) ?? null;

export const coverOf = (m: Pick<Media, "coverImage">) => m.coverImage.extraLarge || m.coverImage.large;

/** AniList's own smaller copies of a cover: medium is 230 pixels wide, small 100. The full one can be 700 KB. */
export const smaller = (cover: string, size: "medium" | "small") => cover.replace(/\/cover\/(large|medium)\//, `/cover/${size}/`);

export const titleOf = (t: Media["title"]) => t.english || t.romaji;

const ENTITIES: Record<string, string> = {
  amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: " ", mdash: "—", ndash: "–", hellip: "…", lsquo: "‘", rsquo: "’", ldquo: "“", rdquo: "”",
};

/** AniList's HTML as plain text. The server has no DOMParser, and both must come to the same text. */
const plain = (html: string | null) =>
  (html || "")
    .replace(/<br\s*\/?>/gi, " ")
    .replace(/<\/?[a-z][^>]*>/gi, "")
    .replace(/&#(\d{1,6});/g, (_, code) => String.fromCodePoint(Number(code)))
    .replace(/&([a-z]+);/gi, (all, name) => ENTITIES[name.toLowerCase()] ?? all)
    .replace(/\(Source:[^)]*\)/i, "")
    .replace(/\s+/g, " ")
    .trim();

export const synopsisOf = (m: Media) => plain(m.description);

/** The start of a synopsis, for search results and link previews. */
export const blurb = (html: string | null, most = 200) => {
  const text = plain(html);
  return text.length > most ? `${text.slice(0, most).replace(/\s+\S*$/, "")}…` : text;
};

export const scoreOf = (m: Media) => (m.averageScore ? (m.averageScore / 10).toFixed(1) : "");

export const episodesOf = (m: Pick<Media, "status" | "episodes" | "nextAiringEpisode">) => {
  if (m.status === "NOT_YET_RELEASED") return "Not out yet";
  if (m.nextAiringEpisode) {
    const out = m.nextAiringEpisode.episode - 1;
    return m.episodes ? `${out} of ${m.episodes} out` : `${out} episodes so far`;
  }
  if (m.episodes) return m.episodes === 1 ? "1 episode" : `${m.episodes} episodes`;
  return "";
};

/** The newest episode anyone can watch; Infinity when the whole show is out. */
export const lastOut = (m: Pick<Media, "status" | "nextAiringEpisode">) => {
  const next = m.nextAiringEpisode;
  if (!next) return m.status === "NOT_YET_RELEASED" ? 0 : Infinity;
  return next.airingAt * 1000 <= Date.now() ? next.episode : next.episode - 1;
};

export const airDate = (seconds: number) =>
  new Date(seconds * 1000).toLocaleString(undefined, { weekday: "short", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });

/** How long until it airs: "in 3 days", "in 5 hours". */
export const untilAir = (seconds: number, now = Date.now()) => {
  const minutes = Math.max(1, Math.round((seconds * 1000 - now) / 60_000));
  const [n, unit] = minutes < 60 ? [minutes, "minute"] as const : minutes < 1440 ? [Math.round(minutes / 60), "hour"] as const : [Math.round(minutes / 1440), "day"] as const;
  return new Intl.RelativeTimeFormat(undefined).format(n, unit);
};

/** What AniList's users suggest after this show, best first. Seasons of it are in the watch order already. */
export const similarTo = (m: Pick<Media, "relations" | "recommendations">): Related[] => {
  const own = new Set(m.relations?.edges?.map((e) => e.node.id));
  return (m.recommendations?.nodes ?? []).flatMap(({ rating, mediaRecommendation: r }) => (r && rating > 0 && r.type === "ANIME" && !r.isAdult && !own.has(r.id) ? [r] : []));
};

/** How the video site is asked for a show: by every name it may go under, likeliest first. */
export const askFor = (m: Pick<Media, "id" | "title">) =>
  `${new URLSearchParams([...[...new Set([m.title.romaji, m.title.english])].filter(Boolean).map((t) => ["q", t]), ["id", `${m.id}`]])}`;

export const episodesURL = (m: Media) => `/api/episodes?${askFor(m)}`;

export const infoOf = (m: Media): ShowInfo => ({
  id: m.id,
  title: titleOf(m.title),
  total: m.episodes || 0,
  cover: coverOf(m),
  color: m.coverImage.color || "",
});
