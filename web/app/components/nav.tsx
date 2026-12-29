"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

export function Nav() {
  const path = usePathname();
  const isHome = path === "/";

  const links = [
    { href: "/", label: "Home" },
    { href: "/search", label: "Browse" },
    { href: "/list", label: "My List" },
  ];

  return (
    <nav
      className={`fixed top-0 left-0 right-0 z-50 transition-colors duration-300 ${
        isHome ? "bg-transparent" : "bg-[#06050a]/80 backdrop-blur-xl border-b border-white/[0.04]"
      }`}
    >
      <div className="max-w-[1400px] mx-auto px-6 h-16 flex items-center justify-between">
        <Link href="/" className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-purple-500 to-violet-600 flex items-center justify-center shadow-lg shadow-purple-500/20">
            <span className="text-white text-xs font-black">AT</span>
          </div>
          <span className="text-lg font-bold tracking-tight text-white">
            ani-tv
          </span>
        </Link>
        <div className="flex items-center gap-1">
          {links.map((l) => (
            <Link
              key={l.href}
              href={l.href}
              className={`px-4 py-2 rounded-lg text-sm transition-all duration-200 ${
                path === l.href
                  ? "text-white font-semibold"
                  : "text-white/50 hover:text-white/80"
              }`}
            >
              {l.label}
              {path === l.href && (
                <span className="block h-0.5 mt-0.5 rounded-full bg-purple-500" />
              )}
            </Link>
          ))}
          <Link
            href="/search"
            className="ml-2 p-2 rounded-lg text-white/40 hover:text-white/70 hover:bg-white/5 transition-all"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </Link>
        </div>
      </div>
    </nav>
  );
}
