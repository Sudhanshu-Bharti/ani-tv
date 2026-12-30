"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { skyAt, type Sky } from "../lib/sky";

const LINKS = [
  { href: "/", label: "Home" },
  { href: "/search", label: "Browse" },
  { href: "/list", label: "My list" },
];

export function Nav() {
  const path = usePathname();
  const watching = path.startsWith("/watch/");
  const [clock, setClock] = useState<Sky>("day");
  const [picked, setPicked] = useState<Sky | null>(null);
  const sky = picked ?? clock;
  const night = sky === "late" || sky === "deep";

  useEffect(() => {
    const tick = () => setClock(skyAt(new Date().getHours()));
    tick();
    const timer = setInterval(tick, 60_000);
    return () => clearInterval(timer);
  }, []);

  useEffect(() => {
    document.documentElement.dataset.sky = watching ? "deep" : (picked ?? skyAt(new Date().getHours()));
  }, [watching, picked, clock]);

  return (
    <header className="wrap flex h-20 items-center gap-6 sm:gap-8">
      <Link href="/" className="mr-auto flex items-center gap-2.5 text-[22px] font-bold tracking-tight">
        <svg viewBox="0 0 32 32" className="h-8 w-8" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" aria-hidden>
          <path d="M10 3l6 7 6-7" />
          <rect x="3" y="10.5" width="26" height="18" rx="6" />
        </svg>
        ani-tv
      </Link>
      <nav className="flex items-center gap-5 text-[17px] sm:gap-8">
        {LINKS.map((l) => (
          <Link
            key={l.href}
            href={l.href}
            aria-current={path === l.href ? "page" : undefined}
            className={`py-2 decoration-2 underline-offset-[6px] hover:underline aria-[current=page]:font-bold aria-[current=page]:underline ${l.href === "/" ? "max-sm:hidden" : ""}`}
          >
            {l.label}
          </Link>
        ))}
      </nav>
      {!watching && (
        <button
          onClick={() => setPicked(night ? "day" : "deep")}
          aria-label={night ? "Switch to day" : "Switch to night"}
          title={night ? "Switch to day" : "Switch to night"}
          className="grid h-11 w-11 place-items-center rounded-full hover:bg-wash"
        >
          <span className="h-7 w-7 rounded-full bg-disc" />
        </button>
      )}
    </header>
  );
}
