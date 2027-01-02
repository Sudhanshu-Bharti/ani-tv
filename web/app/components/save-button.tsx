"use client";

import type { Media } from "../lib/types";
import { infoOf, smaller } from "../lib/media";
import { stamp, toss } from "../lib/motion";
import { useLibrary } from "../lib/use-library";
import { Icon } from "./typicon";

/** Puts a show in My list, or takes it out. `small`: on phones only its icon shows. */
export function SaveButton({ media, small }: { media: Media; small?: boolean }) {
  const { library, toggleWatchLater } = useLibrary();
  const saved = library.watchLater.includes(media.id);
  const info = infoOf(media);
  return (
    <button
      onClick={(e) => {
        toggleWatchLater(info);
        stamp(e.currentTarget.firstElementChild);
        if (!saved) toss(smaller(info.cover, "medium"), e.currentTarget);
      }}
      aria-pressed={saved}
      className={`btn btn-line ${small ? "max-sm:w-[60px] max-sm:!flex-none max-sm:px-0" : ""}`}
    >
      <Icon name={saved ? "tick" : "plus"} className={`h-6 w-6 ${small ? "sm:-ml-1" : "-ml-1"}`} />
      <span className={small ? "max-sm:sr-only" : ""}>{saved ? "In my list" : "Add to my list"}</span>
    </button>
  );
}
