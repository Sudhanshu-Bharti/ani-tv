import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { ifUp, showBy } from "../../lib/ask-anilist";
import { blurb, coverOf, titleOf } from "../../lib/media";
import { Show } from "./show";

type Props = { params: Promise<{ id: string }> };

export const revalidate = 86400;
// None known ahead, but this makes Vercel keep each page after its first visit instead of building it every time.
export const generateStaticParams = () => [];

// The tab's title is in <Show>, like every page's.
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;
  const media = await ifUp(showBy(id));
  if (!media) return {};
  const url = `/show/${id}`;
  const title = titleOf(media.title);
  const description = blurb(media.description);
  const images = media.isAdult ? [] : [coverOf(media)];
  return {
    description,
    alternates: { canonical: url },
    robots: media.isAdult ? { index: false } : undefined,
    openGraph: { siteName: "ani-tv", type: "website", url, title, description, images },
    twitter: { card: "summary", title, description, images },
  };
}

export default async function ShowPage({ params }: Props) {
  const { id } = await params;
  const media = await ifUp(showBy(id));
  if (media === null) notFound();
  return <Show id={Number(id)} found={media} />;
}
