"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { setAdult, useAdult } from "../lib/adult";
import { TabTitle } from "../components/tab-title";

/** Nothing in the section is drawn or asked for until the visitor says they're old enough. */
export default function AdultGate({ children }: { children: ReactNode }) {
  const adult = useAdult();
  const router = useRouter();
  if (!adult) return null;
  if (adult === "yes") return children;

  return (
    <div className="wrap py-16 sm:py-24">
      <TabTitle name="18+" />
      <h1 className="text-[clamp(40px,6vw,88px)]">Adults only</h1>
      <p className="mt-5 max-w-[46ch] text-[19px] leading-relaxed">This section has explicit adult anime. You need to be 18 or older to go in.</p>
      <div className="mt-9 flex flex-wrap gap-3">
        <button onClick={() => setAdult("yes")} className="btn">I&rsquo;m 18 or older</button>
        <Link href="/" className="btn btn-line">Back to anime</Link>
      </div>
      {adult === "ask" && (
        <p className="mt-10 text-[17px] text-soft">
          Don&rsquo;t want to see this?{" "}
          <button
            onClick={() => {
              setAdult("hidden");
              router.push("/");
            }}
            className="more text-ink"
          >
            Hide the 18+ section
          </button>
          <span className="block">You can bring it back from My list.</span>
        </p>
      )}
    </div>
  );
}
