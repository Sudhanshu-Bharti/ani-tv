// What chat apps and social sites get for an episode link: next.config.ts sends them here.
// The real page doesn't carry this, because every episode on screen loads its page ahead, and each would ask AniList.
import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { showBy } from "../../../lib/ask-anilist";
import { blurb, coverOf, titleOf } from "../../../lib/media";

type Props = { params: Promise<{ id: string; ep: string }> };

export const revalidate = 86400;
export const generateStaticParams = () => [];

// A failure throws, so the app shows a bare link and asks again later, instead of a wrong preview being kept for a day.
async function read({ params }: Props) {
  const { id, ep } = await params;
  const media = /^\d{1,9}$/.test(ep) ? await showBy(id) : null;
  if (!media) notFound();
  return {
    url: `/watch/${id}/${ep}`,
    title: `${titleOf(media.title)}, episode ${ep}`,
    description: blurb(media.description),
    images: media.isAdult ? [] : [coverOf(media)],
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
