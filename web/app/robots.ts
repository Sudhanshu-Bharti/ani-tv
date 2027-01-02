import type { MetadataRoute } from "next";
import { SITE } from "./lib/site";

// The rest of /api stays open: search engines need it to draw the pages.
export default function robots(): MetadataRoute.Robots {
  return { rules: { userAgent: "*", disallow: ["/hanime", "/api/hanime", "/api/proxy"] }, sitemap: `${SITE}/sitemap.xml` };
}
