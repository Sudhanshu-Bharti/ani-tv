"use client";

import { useEffect, useState, type MouseEvent } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAdult } from "../lib/adult";
import { lightsOn } from "../lib/lights";
import { spread } from "../lib/motion";
import { leave, parentOf, stepsBack } from "../lib/trail";
import { useNewEpisodes } from "../lib/use-new";
import { returnTo, toTop, useAppBar, useStatusBar } from "./app-bar";
import "./install";
import { slideBack } from "./slide";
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

// Phones name the screen in the bar. Browse has its search field there instead.
const TITLES: Record<string, string> = { "/schedule": "This week", "/list": "My list" };
const FINDERS = ["/search", "/hanime/browse"];

let lastTab = ""; // stays lit while you're in a show you opened from it

export function Nav() {
  const router = useRouter();
  const path = usePathname();
  const cinema = path.startsWith("/watch/") || path.startsWith("/hanime/watch/");
  const isHanime = path.startsWith("/hanime");
  const adult = useAdult();
  const fresh = useNewEpisodes().length;
  const [lights, setLights] = useState(true);
  const LINKS = isHanime ? HANIME_LINKS : ANIME_LINKS;
  const title = useAppBar(path);
  useStatusBar();
  const isTab = LINKS.some((l) => l.href === path);
  const isHome = path === LINKS[0].href;
  const lit = isTab ? path : lastTab;
  const kind = isTab ? (FINDERS.includes(path) ? "bar-finder" : "") : cinema ? "bar-cinema" : "";

  useEffect(() => {
    if (isTab) lastTab = path;
  }, [isTab, path]);

  const goBack = () => {
    const steps = stepsBack();
    if (steps) return slideBack(steps);
    leave();
    router.push(parentOf(path));
  };
  const openTab = (e: MouseEvent, href: string) => {
    if (e.ctrlKey || e.metaKey || e.shiftKey) return;
    if (href === path) {
      e.preventDefault();
      toTop();
    } else returnTo(href);
  };

  useEffect(() => setLights(lightsOn()), []);
  useEffect(() => {
    document.documentElement.toggleAttribute("data-cinema", cinema);
  }, [cinema]);

  const flip = (on: boolean) => {
    setLights(on);
    spread(document.querySelector(".bar [role=switch]"), () => {
      document.documentElement.dataset.lights = on ? "on" : "off";
    });
    try {
      localStorage.setItem("ani-tv-lights", on ? "on" : "off");
    } catch {} // storage blocked: it lasts until the page reloads
  };

  return (
    <header className={`bar wrap flex shrink-0 items-center gap-5 sm:h-[72px] lg:gap-9 sideways:h-14 ${kind} ${cinema ? "sideways:hidden" : ""}`}>
      {!isTab && (
        <button onClick={goBack} aria-label="Back" className="bar-back sm:hidden">
          <Icon name="left" />
        </button>
      )}
      {!isHome && <p aria-hidden className={`bar-title sm:hidden ${isTab || title ? "" : "bar-title-off"}`}>{TITLES[path] ?? title}</p>}
      <div className={`mr-auto flex items-center gap-3 ${isHome ? "" : "max-sm:hidden"}`}>
        <Link href={isHanime ? "/hanime" : "/"} className="py-2 font-title text-[24px] tracking-[-0.04em] whitespace-nowrap sm:text-[28px]">ani-tv</Link>
        {(isHanime || (adult && adult !== "hidden")) && (
          <Link
            href={isHanime ? "/" : "/hanime"}
            className="rounded-full bg-ink/10 px-3 py-1 text-[13px] font-bold tracking-wide uppercase transition-colors hover:bg-ink/20"
          >
            {isHanime ? "Anime" : "18+"}
          </Link>
        )}
      </div>
      <nav className="menu text-[17px] font-bold whitespace-nowrap sm:flex sm:items-center sm:gap-5 lg:gap-9" aria-label="Main">
        {LINKS.map((l) => (
          <Link
            key={l.href}
            href={l.href}
            scroll={false} // useAppBar does it
            onClick={(e) => openTab(e, l.href)}
            aria-current={path === l.href ? "page" : undefined}
            data-lit={lit === l.href || undefined}
            className="decoration-[3px] underline-offset-[7px] sm:py-2.5 sm:hover:underline sm:aria-[current=page]:underline"
          >
            <Icon name={l.icon} className={`h-[22px] w-[22px] sm:-mt-1 sm:mr-1 ${l.icon === "zoom" ? "sm:hidden lg:inline" : "sm:hidden"}`} />
            {l.label}
            {l.href === "/list" && fresh > 0 && (
              <span className="badge"><span className="sr-only">, </span>{fresh}<span className="sr-only"> new</span></span>
            )}
          </Link>
        ))}
      </nav>
      {!cinema && (
        <div className={`flex ${isTab && !kind ? "" : "max-sm:hidden"}`}>
          <DimpleSwitch checked={lights} onCheckedChange={flip} label="Shop lights" />
        </div>
      )}
    </header>
  );
}
