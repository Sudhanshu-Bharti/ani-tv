"use client";

import { ViewTransition, useLayoutEffect, useState, type ReactNode } from "react";
import { usePathname } from "next/navigation";
import { wayTo } from "../lib/trail";

const SLIDE = 450; // ms, as in globals.css
const isPhone = () => matchMedia("(width < 640px)").matches;

let timer = 0;
function settle() {
  clearTimeout(timer);
  delete document.documentElement.dataset.way;
  document.documentElement.style.viewTransitionName = "";
}
function settleIn(ms: number) {
  clearTimeout(timer);
  timer = window.setTimeout(settle, ms);
}

let arrived = () => {};
let sliding = false;
/** The bar calls this once a new page is on screen. */
export const arrive = () => arrived();

/** Back through the browser's history, where React moves nothing. Only for our own button: a swipe back has its own movement. */
export function slideBack(steps: number) {
  const go = () => history.go(-steps);
  if (!isPhone() || !document.startViewTransition) return go();
  if (sliding) return; // a second tap mustn't go back twice
  sliding = true;
  settle();
  document.documentElement.dataset.way = "back";
  const slide = document.startViewTransition(() => {
    go();
    return new Promise<void>((resolve) => {
      arrived = resolve;
      setTimeout(resolve, 600); // the screen stands still meanwhile, so don't wait for a slow page
    });
  });
  slide.ready.catch(() => {}); // another one took over, or the tab is hidden: the page is there all the same
  slide.finished.finally(() => {
    sliding = false;
    settle();
  });
}

/** On phones the whole screen slides over when you go into a show or the player, and back off when you leave. Used by the templates, which start afresh on every page. */
export default function Slide({ children }: { children: ReactNode }) {
  const path = usePathname();
  const [way] = useState(() => {
    const way = wayTo(path);
    return way && isPhone() ? way : "";
  });

  useLayoutEffect(() => {
    if (!way) return;
    settle();
    document.documentElement.dataset.way = way;
    document.documentElement.style.viewTransitionName = "root"; // or React leaves the screen still when only the page has changed
    settleIn(5000); // in case the slide never starts
  }, [way]);

  if (!way) return children;
  return (
    <ViewTransition enter="page" default="none" onEnter={() => settleIn(SLIDE + 200)}>
      <div className="page">{children}</div>
    </ViewTransition>
  );
}
