"use client";

import Link from "next/link";
import type { Media } from "../lib/types";
import { airDate, askFor, lastOut } from "../lib/media";
import { findEarly } from "../lib/streams";
import { nextEpisode, useLibrary } from "../lib/use-library";
import { PenCircle } from "./opensourceui/pen-circle";
import { Icon } from "./typicon";

/** Plays the episode you're up to, or says when it airs if you've seen everything that's out. */
export function PlayButton({ media }: { media: Media }) {
  const { library, ready } = useLibrary();
  const show = library.shows[media.id];
  const ep = nextEpisode(library, media.id);

  // Until the browser takes over, nobody knows which episode you're up to.
  if (!ready) return <span aria-hidden className="btn invisible">Play episode 1</span>;
  if (ep > lastOut(media)) {
    const airing = media.nextAiringEpisode;
    return (
      <p className="flex min-h-[52px] items-center pr-3 text-[17px] font-bold">
        {airing ? <span>Episode {airing.episode} airs <span className="ml-1.5 inline-block py-2"><PenCircle>{airDate(airing.airingAt)}</PenCircle></span></span> : <span className="ml-1.5 inline-block py-2"><PenCircle>Not out yet</PenCircle></span>}
      </p>
    );
  }
  const reach = () => findEarly({ show: askFor(media), ep, ...library.settings });
  return (
    <Link href={`/watch/${media.id}/${ep}`} onPointerEnter={reach} onFocus={reach} className="btn">
      <Icon name="play" className="-ml-2 h-7 w-7" />
      {library.completed.includes(media.id) ? "Watch again" : `${show?.lastEp || show?.resumeEp ? "Continue" : "Play"} episode ${ep}`}
    </Link>
  );
}
