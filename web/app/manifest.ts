import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    id: "/",
    name: "ani-tv",
    short_name: "ani-tv",
    description: "Watch anime in your browser.",
    start_url: "/",
    display: "standalone",
    background_color: "#6fd3fa",
    theme_color: "#6fd3fa",
    icons: [
      { src: "/icon-512.png", sizes: "512x512", type: "image/png", purpose: "any" },
      { src: "/icon-512.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
  };
}
