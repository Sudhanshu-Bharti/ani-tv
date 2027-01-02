import { Fragment, type CSSProperties } from "react";
import type { Media } from "../lib/types";
import { coverOf, episodesOf, smaller, titleOf } from "../lib/media";
import { ShowLink } from "./show-link";
import { Icon } from "./typicon";

/** The seasons either side of this one, in the order to watch them. */
export function WatchOrder({ media }: { media: Media }) {
  const of = (relation: string) =>
    (media.relations?.edges || [])
      .filter((e) => e.node.type === "ANIME" && e.relationType === relation)
      .map((e) => e.node)
      .sort((a, b) => (a.seasonYear || Infinity) - (b.seasonYear || Infinity) || 0);
  const before = of("PREQUEL"), after = of("SEQUEL");
  if (!before.length && !after.length) return null;

  return (
    <section className="mt-12">
      <h2 className="!text-[28px]">Watch order</h2>
      <ol className="order mt-5">
        {[...before, media, ...after].map((m, i) => {
          const here = m.id === media.id;
          const length = "format" in m && m.format === "MOVIE" && m.status !== "NOT_YET_RELEASED" ? "Movie" : episodesOf(m);
          const body = (
            <>
              <span className="case" style={{ "--tape": m.coverImage.color || undefined } as CSSProperties}>
                <span className="case-box"><img src={smaller(coverOf(m), "medium")} alt="" loading="lazy" /></span>
              </span>
              <span className="min-w-0">
                <span className="line-clamp-3 text-[16px] leading-snug font-bold group-hover:underline group-hover:decoration-2 group-hover:underline-offset-4">{titleOf(m.title)}</span>
                <span className="mt-1 block text-[15px] text-soft">{here ? "You’re here" : [length, m.seasonYear || ""].filter(Boolean).join(", ")}</span>
              </span>
            </>
          );
          return (
            <Fragment key={m.id}>
              {i > 0 && <li aria-hidden className="order-next"><Icon name="right" /></li>}
              <li className="order-show" aria-current={here || undefined}>
                {here ? <div>{body}</div> : <ShowLink id={m.id} className="group">{body}</ShowLink>}
              </li>
            </Fragment>
          );
        })}
      </ol>
    </section>
  );
}
