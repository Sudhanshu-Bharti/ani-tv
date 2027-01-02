"use client";

import { smaller } from "../lib/media";
import { nextEpisode, useLibrary } from "../lib/use-library";
import { useNewEpisodes } from "../lib/use-new";
import { PenCircle } from "./opensourceui/pen-circle";
import { ReachLink } from "./reach-link";

export function NewEpisodes({ className = "" }: { className?: string }) {
  const { library } = useLibrary();
  const fresh = useNewEpisodes();
  if (!fresh.length) return null;

  return (
    <section className={className}>
      <h2 className="mb-6">New episodes for you</h2>
      <ul className="grid gap-x-8 sm:grid-cols-2 lg:grid-cols-3">
        {fresh.slice(0, 9).map(({ show, latest, airedAt }) => {
          const next = nextEpisode(library, show.id);
          return (
            <li key={show.id} className="border-t-2 border-line">
              <ReachLink href={`/watch/${show.id}/${next}`} className="flex h-full items-center gap-4 py-4 hover:bg-wash">
                {show.cover ? (
                  <img src={smaller(show.cover, "medium")} alt="" loading="lazy" className="h-[98px] w-[70px] shrink-0 rounded-[3px] object-cover" />
                ) : (
                  <span className="h-[98px] w-[70px] shrink-0 rounded-[3px] bg-wash" />
                )}
                <span className="min-w-0">
                  <span className="line-clamp-2 text-[18px] leading-snug font-bold">{show.title}</span>
                  <span className="mt-2.5 block text-[16px]">
                    <span className="ml-1.5 inline-block py-1 font-bold"><PenCircle>Episode {latest}</PenCircle></span>
                    <span className="ml-2.5 text-soft">{new Date(airedAt * 1000).toLocaleDateString(undefined, { weekday: "long" })}</span>
                  </span>
                  {next < latest && <span className="mt-1 block text-[15px] text-soft">You&rsquo;re on episode {next}</span>}
                </span>
              </ReachLink>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
