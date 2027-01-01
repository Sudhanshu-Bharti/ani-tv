import { useSyncExternalStore } from "react";

const KEY = "ani-tv-adult";
/** "yes": said they're 18 or older. "hidden": wants no sign of the section. "ask": neither yet. */
export type Adult = "ask" | "yes" | "hidden";

let kept: string | null = null; // stands in when storage is blocked

function read(): Adult {
  let saved = kept;
  try {
    saved = localStorage.getItem(KEY);
  } catch {}
  return saved === "yes" || saved === "hidden" ? saved : "ask";
}

const subscribe = (changed: () => void) => {
  window.addEventListener("storage", changed);
  return () => window.removeEventListener("storage", changed);
};

export function setAdult(to: Adult) {
  kept = to;
  try {
    localStorage.setItem(KEY, to);
  } catch {}
  window.dispatchEvent(new StorageEvent("storage", { key: KEY }));
}

/** Undefined until the browser has looked. */
export const useAdult = () => useSyncExternalStore<Adult | undefined>(subscribe, read, () => undefined);
