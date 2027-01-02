"use client";

import { useSyncExternalStore } from "react";

// Chrome offers once, soon after the site opens, so the menu loads this on every page.
let offer: (Event & { prompt: () => Promise<unknown> }) | null = null;
const tell = new Set<() => void>();
const keep = (e: typeof offer) => {
  offer = e;
  tell.forEach((f) => f());
};
if (typeof window !== "undefined") {
  addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault();
    keep(e as typeof offer);
  });
  addEventListener("appinstalled", () => keep(null));
}

const subscribe = (f: () => void) => {
  tell.add(f);
  return () => void tell.delete(f);
};

function way() {
  if (matchMedia("(display-mode: standalone)").matches || (navigator as { standalone?: boolean }).standalone) return "";
  return offer ? "button" : /iPhone|iPad/.test(navigator.userAgent) ? "share" : "";
}

/** Puts ani-tv on the home screen, where it opens without the browser around it. */
export function Install({ className = "" }: { className?: string }) {
  const how = useSyncExternalStore(subscribe, way, () => "");
  if (!how) return null;
  return (
    <section className={className}>
      <p className="text-[17px]">
        {how === "button" ? "Open ani-tv full screen, like any other app." : "To open ani-tv full screen, tap Share, then Add to Home Screen."}
      </p>
      {how === "button" && (
        <button onClick={() => offer?.prompt().then(() => keep(null), () => {})} className="btn mt-4">Install ani-tv</button>
      )}
    </section>
  );
}
