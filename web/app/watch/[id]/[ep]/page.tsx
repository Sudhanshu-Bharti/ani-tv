// None known ahead, but this makes Vercel keep each page after its first visit instead of building it every time.
export const generateStaticParams = () => [];

// The watch page is ../layout.tsx, so the player (and fullscreen) survives a change of episode.
// Next scrolls to this element on that change.
export default function EpisodePage() {
  return <div />;
}
