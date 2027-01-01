"use client";

import Link from "next/link";
import { TabTitle } from "./components/tab-title";
import { useRoom } from "./lib/use-room";

export default function NotFound() {
  useRoom();
  return (
    <div className="wrap py-24">
      <TabTitle name="Not found" />
      <h1 className="max-w-[14ch] text-[clamp(40px,6vw,88px)]">This tape isn&rsquo;t on the shelf</h1>
      <p className="mt-5 text-[19px]">The link may be old or mistyped. Try finding it by title.</p>
      <div className="mt-8 flex flex-wrap gap-3">
        <Link href="/search" className="btn">Search by title</Link>
        <Link href="/" className="btn btn-line">Back to the shelf</Link>
      </div>
    </div>
  );
}
