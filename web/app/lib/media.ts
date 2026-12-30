import type { Media, ShowInfo } from "./types";

export async function getJSON<T>(url: string): Promise<T> {
  const r = await fetch(url);
  if (!r.ok) throw new Error(`${r.status}`);
  return r.json();
}

export const titleOf = (t: Media["title"]) => t.english || t.romaji;

export const synopsisOf = (m: Media) => {
  const doc = new DOMParser().parseFromString((m.description || "").replace(/<br\s*\/?>/gi, " "), "text/html");
  return (doc.body.textContent || "").replace(/\(Source:[^)]*\)/i, "").replace(/\s+/g, " ").trim();
};

export const scoreOf = (m: Media) => (m.averageScore ? (m.averageScore / 10).toFixed(1) : "");

export const episodesOf = (m: Media) => {
  if (m.status === "NOT_YET_RELEASED") return "Not out yet";
  if (m.nextAiringEpisode) {
    const out = m.nextAiringEpisode.episode - 1;
    return m.episodes ? `${out} of ${m.episodes} out` : `${out} episodes so far`;
  }
  if (m.episodes) return m.episodes === 1 ? "1 episode" : `${m.episodes} episodes`;
  return "";
};

export const infoOf = (m: Media): ShowInfo => ({
  id: m.id,
  title: titleOf(m.title),
  total: m.episodes || 0,
  cover: m.coverImage.extraLarge || m.coverImage.large,
  color: m.coverImage.color || "",
});
