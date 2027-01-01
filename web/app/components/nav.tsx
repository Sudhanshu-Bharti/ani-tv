"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAdult } from "../lib/adult";
import { lightsOn } from "../lib/lights";
import { useNewEpisodes } from "../lib/use-new";
import { Icon } from "./typicon";
import { DimpleSwitch } from "./opensourceui/dimple-switch";

const ANIME_LINKS = [
  { href: "/", label: "Shelf", icon: "home" },
  { href: "/search", label: "Browse", icon: "zoom" },
  { href: "/schedule", label: "Schedule", icon: "calendar" },
  { href: "/list", label: "My list", icon: "list" },
] as const;

const HANIME_LINKS = [
  { href: "/hanime", label: "Home", icon: "home" },
  { href: "/hanime/browse", label: "Browse", icon: "zoom" },
] as const;

export function Nav() {
  const path = usePathname();
  const cinema = path.startsWith("/watch/") || path.startsWith("/hanime/watch/");
  const isHanime = path.startsWith("/hanime");
  const adult = useAdult();
  const fresh = useNewEpisodes().length;
  const [lights, setLights] = useState(true);
  const LINKS = isHanime ? HANIME_LINKS : ANIME_LINKS;

  useEffect(() => setLights(lightsOn()), []);
  useEffect(() => {
    document.documentElement.toggleAttribute("data-cinema", cinema);
  }, [cinema]);

  const flip = (on: boolean) => {
    setLights(on);
    document.documentElement.dataset.lights = on ? "on" : "off";
    try {
      localStorage.setItem("ani-tv-lights", on ? "on" : "off");
    } catch {} // storage blocked: it lasts until the page reloads
  };

  return (
    <header className={`wrap flex h-[60px] shrink-0 items-center gap-5 sm:h-[72px] sm:gap-9 sideways:h-14 ${cinema ? "sideways:hidden" : ""}`}>
      <div className="mr-auto flex items-center gap-3">
        <Link href={isHanime ? "/hanime" : "/"} className="py-2 font-title text-[24px] tracking-[-0.04em] sm:text-[28px]">ani-tv</Link>
        {(isHanime || (adult && adult !== "hidden")) && (
          <Link
            href={isHanime ? "/" : "/hanime"}
            className="rounded-full bg-ink/10 px-3 py-1 text-[13px] font-bold tracking-wide uppercase transition-colors hover:bg-ink/20"
          >
            {isHanime ? "Anime" : "18+"}
          </Link>
        )}
      </div>
      <nav className="menu text-[17px] font-bold sm:flex sm:items-center sm:gap-9" aria-label="Main">
        {LINKS.map((l) => (
          <Link
            key={l.href}
            href={l.href}
            aria-current={path === l.href ? "page" : undefined}
            className="decoration-[3px] underline-offset-[7px] sm:py-2.5 sm:hover:underline sm:aria-[current=page]:underline"
          >
            <Icon name={l.icon} className={`h-[22px] w-[22px] sm:-mt-1 sm:mr-1 ${l.icon === "zoom" ? "sm:inline" : "sm:hidden"}`} />
            {l.label}
            {l.href === "/list" && fresh > 0 && (
              <span className="badge"><span className="sr-only">, </span>{fresh}<span className="sr-only"> new</span></span>
            )}
          </Link>
        ))}
      </nav>
      {!cinema && <DimpleSwitch checked={lights} onCheckedChange={flip} label="Shop lights" />}
    </header>
  );
}
