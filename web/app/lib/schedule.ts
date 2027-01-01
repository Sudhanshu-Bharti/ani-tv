import type { Related } from "./types";

export interface Scheduled {
  episode: number;
  airingAt: number;
  media: Related;
}

export interface Slot extends Scheduled {
  /** The last episode, when several come out at once; otherwise the same as `episode`. */
  through: number;
}

/** Today and the six days after it, by this device's clock. */
export function weekOf(all: Scheduled[], now = new Date()) {
  return Array.from({ length: 7 }, (_, i) => {
    const day = new Date(now.getFullYear(), now.getMonth(), now.getDate() + i);
    const end = new Date(now.getFullYear(), now.getMonth(), now.getDate() + i + 1);
    const slots = new Map<string, Slot>();
    for (const s of all) {
      if (s.airingAt * 1000 < +day || s.airingAt * 1000 >= +end) continue;
      const key = `${s.media.id} ${s.airingAt}`;
      const same = slots.get(key);
      slots.set(key, { ...s, episode: Math.min(s.episode, same?.episode ?? Infinity), through: Math.max(s.episode, same?.through ?? 0) });
    }
    return { day, slots: [...slots.values()] };
  });
}
