import type { Media } from "../lib/types";
import { coverOf, episodesOf, similarTo, titleOf } from "../lib/media";
import { Poster } from "./poster";

export function MoreLikeThis({ media }: { media: Media }) {
  const shows = similarTo(media).slice(0, 6);
  if (!shows.length) return null;

  return (
    <section className="wrap mt-24 max-sm:mt-12">
      <h2 className="mb-8 max-sm:mb-4">More like this</h2>
      <div className="posters rail">
        {shows.map((m) => (
          <Poster key={m.id} id={m.id} title={titleOf(m.title)} cover={coverOf(m)} color={m.coverImage.color}>
            <p className="mt-1 truncate text-[15px] text-soft">{m.format === "MOVIE" && m.status !== "NOT_YET_RELEASED" ? "Movie" : episodesOf(m)}</p>
          </Poster>
        ))}
      </div>
    </section>
  );
}
