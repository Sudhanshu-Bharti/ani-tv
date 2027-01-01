"use client";

import { useEffect } from "react";

/** Paints the whole shop in a show's own cover colour, or back to the house colour. */
export function useRoom(color?: string) {
  useEffect(() => {
    const root = document.documentElement.style;
    if (color) root.setProperty("--show", color);
    else root.removeProperty("--show");
  }, [color]);
}
