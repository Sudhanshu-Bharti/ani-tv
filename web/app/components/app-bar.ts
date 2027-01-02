"use client";

import { useEffect, useLayoutEffect, useState } from "react";
import { visit } from "../lib/trail";
import { arrive } from "./slide";

const BAR = 52;
const scrolls = new Map<string, number>(); // where each page was left, for going back to its tab

/** Takes a phone's tab back to where it was left. */
let returning = "";
export const returnTo = (path: string) => (returning = path);

const isPhone = () => matchMedia("(width < 640px)").matches;

export function toTop() {
  scrollTo({ top: 0, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
}

/** Keeps the trail and the scroll of each page, and gives the page's heading once it has gone up behind the bar. */
export function useAppBar(path: string) {
  const [title, setTitle] = useState("");

  useLayoutEffect(() => {
    visit(path);
    if (returning === path) scrollTo(0, (isPhone() && scrolls.get(path)) || 0);
    returning = "";
    arrive();
    const look = () => {
      scrolls.set(path, scrollY);
      const heading = isPhone() && document.querySelector("main h1");
      setTitle(heading && heading.getBoundingClientRect().bottom < BAR ? heading.textContent! : "");
    };
    setTitle("");
    addEventListener("scroll", look, { passive: true });
    return () => removeEventListener("scroll", look);
  }, [path]);

  useEffect(() => {
    const onPop = () => visit(location.pathname, true);
    addEventListener("popstate", onPop);
    return () => removeEventListener("popstate", onPop);
  }, []);

  return title;
}

/** The phone's status bar takes the page's colour, which changes with the show and the lights. */
export function useStatusBar() {
  useEffect(() => {
    const pen = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
    const paint = () => {
      if (!pen) return;
      pen.fillStyle = getComputedStyle(document.body).backgroundColor; // oklch, which older phones don't take here
      pen.fillRect(0, 0, 1, 1);
      const [r, g, b] = pen.getImageData(0, 0, 1, 1).data;
      document.querySelector("meta[name=theme-color]")?.setAttribute("content", `rgb(${r} ${g} ${b})`);
    };
    let timer = 0;
    const soon = () => {
      paint();
      clearTimeout(timer);
      timer = window.setTimeout(paint, 850); // once --show has finished changing
    };
    soon();
    const watch = new MutationObserver(soon);
    watch.observe(document.documentElement, { attributeFilter: ["style", "data-lights", "data-cinema"] });
    return () => {
      watch.disconnect();
      clearTimeout(timer);
    };
  }, []);
}
