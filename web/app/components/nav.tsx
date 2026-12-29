"use client";

import Link from "next/link";

export function Nav() {
  return (
    <nav className="sticky top-0 z-50 bg-[#0f0d15]/80 backdrop-blur-lg border-b border-white/5">
      <div className="max-w-7xl mx-auto px-4 h-14 flex items-center justify-between">
        <Link href="/" className="text-xl font-bold tracking-tight text-white">
          ani-tv
        </Link>
        <div className="flex items-center gap-6">
          <Link href="/search" className="text-sm text-gray-400 hover:text-white transition-colors">
            Search
          </Link>
          <Link href="/list" className="text-sm text-gray-400 hover:text-white transition-colors">
            My List
          </Link>
        </div>
      </div>
    </nav>
  );
}
