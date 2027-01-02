"use client";

import { useEffect } from "react";

const FADE = 800; // ms, as in globals.css
let fading = 0;

/** Paints the whole shop in a show's own cover colour, or back to the house colour. `wait`, in ms, lets a movement finish first: new colours restyle every element. */
export function useRoom(color?: string, wait = 0) {
  useEffect(() => {
    const root = document.documentElement;
    const paint = () => {
      if (root.style.getPropertyValue("--show") === (color ?? "")) return;
      root.dataset.tint = "";
      clearTimeout(fading);
      fading = window.setTimeout(() => delete root.dataset.tint, FADE + 50);
      if (color) root.style.setProperty("--show", color);
      else root.style.removeProperty("--show");
    };
    if (!wait) return paint();
    const timer = setTimeout(paint, wait);
    return () => clearTimeout(timer);
  }, [color, wait]);
}
