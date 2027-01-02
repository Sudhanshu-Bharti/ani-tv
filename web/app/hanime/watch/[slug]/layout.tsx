import type { ReactNode } from "react";

// None known ahead, but this makes Vercel keep each page after its first visit instead of building it every time.
export const generateStaticParams = () => [];

export default function Layout({ children }: { children: ReactNode }) {
  return children;
}
