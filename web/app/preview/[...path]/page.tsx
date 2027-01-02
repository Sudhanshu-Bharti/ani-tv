// What chat apps and social sites get for a show or episode link: next.config.ts sends them here.
// The real pages don't carry this, because every link on screen loads its page ahead, and each would ask AniList.
import { cache } from "react";
import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { blurb, titleOf } from "../../lib/media";
import type { Media } from "../../lib/types";

type Props = { params: Promise<{ path: string[] }> };

export const revalidate = 86400;
export const generateStaticParams = () => [];

// A failure throws, so the app shows a bare link and asks again later, instead of a wrong preview being kept for a day.
const load = cache(async (id: string) => {
  const r = await fetch("https://graphql.anilist.co", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({
      query: "query($id:Int){Media(id:$id,type:ANIME){title{english romaji} description isAdult coverImage{extraLarge large}}}",
      variables: { id: Number(id) },
    }),
  });
  if (r.status === 404) notFound();
  if (!r.ok) throw new Error(`AniList answered ${r.status}`);
  return (await r.json()).data.Media as Pick<Media, "title" | "description" | "coverImage"> & { isAdult: boolean };
});

async function read({ params }: Props) {
  const { path } = await params;
  const [id, ep] = path;
  if (path.length > 2 || !path.every((n) => /^\d{1,9}$/.test(n))) notFound();
  const media = await load(id);
  return {
    url: ep ? `/watch/${id}/${ep}` : `/show/${id}`,
    title: ep ? `${titleOf(media.title)}, episode ${ep}` : titleOf(media.title),
    description: blurb(media.description),
    images: media.isAdult ? [] : [media.coverImage.extraLarge || media.coverImage.large],
  };
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { url, title, description, images } = await read(props);
  return {
    title: `${title} | ani-tv`,
    description,
    alternates: { canonical: url },
    openGraph: { siteName: "ani-tv", type: "website", url, title, description, images },
    twitter: { card: "summary", title, description, images },
  };
}

export default async function Preview(props: Props) {
  const { title, description } = await read(props);
  return (
    <div className="wrap py-24">
      <h1>{title}</h1>
      <p className="mt-3">{description}</p>
    </div>
  );
}
