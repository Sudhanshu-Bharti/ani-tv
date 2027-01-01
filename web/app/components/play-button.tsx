"use client";

import Link from "next/link";
import type { Media } from "../lib/types";
import { airDate, lastOut } from "../lib/media";
import { nextEpisode, useLibrary } from "../lib/use-library";
import { PenCircle } from "./opensourceui/pen-circle";
import { Icon } from "./typicon";

/** Plays the episode you're up to, or says when it airs if you've seen everything that's out. */
export function PlayButton({ media }: { media: Media }) {
  const { library } = useLibrary();
  const show = library.shows[media.id];
  const ep = nextEpisode(library, media.id);

  if (ep > lastOut(media)) {
    const airing = media.nextAiringEpisode;
    return (
      <p className="flex min-h-[52px] items-center pr-3 text-[17px] font-bold">
        {airing ? <span>Episode {airing.episode} airs <span className="ml-1.5 inline-block py-2"><PenCircle>{airDate(airing.airingAt)}</PenCircle></span></span> : <span className="inline-flex items-center gap-2"><span className="inline-block h-2 w-2 rounded-full bg-accent/60" />Not out yet</span>}
      </p>
    );
  }
  return (
    <Link href={`/watch/${media.id}/${ep}`} className="btn">
      <Icon name="play" className="-ml-2 h-7 w-7" />
      {library.completed.includes(media.id) ? "Watch again" : `${show?.lastEp || show?.resumeEp ? "Continue" : "Play"} episode ${ep}`}
    </Link>
  );
}
