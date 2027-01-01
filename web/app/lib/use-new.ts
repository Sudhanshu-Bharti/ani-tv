import { useEffect, useMemo, useState } from "react";
import { airedLately } from "./anilist";
import { newEpisodes, type Aired } from "./library";
import { useLibrary } from "./use-library";

const FRESH = 15 * 60_000;
let last = { key: "", at: 0, aired: Promise.resolve([] as Aired[]) }; // shared: the menu and the pages ask the same thing

export function useNewEpisodes() {
  const { library } = useLibrary();
  const [aired, setAired] = useState<Aired[]>([]);
  const key = Object.values(library.shows)
    .filter((s) => !s.hidden && !library.completed.includes(s.id))
    .map((s) => s.id)
    .sort((a, b) => a - b)
    .join();

  useEffect(() => {
    if (!key) return;
    let stale = false;
    const look = () => {
      if (document.hidden) return;
      if (last.key !== key || Date.now() - last.at > FRESH) last = { key, at: Date.now(), aired: airedLately(key.split(",").map(Number)) };
      const asked = last;
      asked.aired.then((a) => !stale && setAired(a)).catch(() => (asked.at = 0)); // ask again next time
    };
    look();
    document.addEventListener("visibilitychange", look);
    return () => {
      stale = true;
      document.removeEventListener("visibilitychange", look);
    };
  }, [key]);

  return useMemo(() => newEpisodes(library, aired), [library, aired]);
}
