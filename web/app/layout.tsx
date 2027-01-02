import type { Metadata, Viewport } from "next";
import { Dela_Gothic_One, Zen_Kaku_Gothic_New } from "next/font/google";
import { Analytics } from "@vercel/analytics/next";
import "./globals.css";
import { Sync } from "./components/anilist";
import { Nav } from "./components/nav";
import { lightsOn } from "./lib/lights";
import { SITE } from "./lib/site";

// preload is off so the Japanese slices ship too; the browser fetches only the ones a title needs.
// With it on, Next takes all 119 slices of the second weight for Latin and fetches every one up front.
const dela = Dela_Gothic_One({ weight: "400", preload: false, variable: "--font-dela" });
const zen = Zen_Kaku_Gothic_New({ weight: ["500", "700"], preload: false, variable: "--font-zen" });

const description = "Watch anime in your browser. No account, no ads, no bedtime.";

export const metadata: Metadata = {
  metadataBase: new URL(SITE),
  appleWebApp: { capable: true, title: "ani-tv" },
  description,
  openGraph: { siteName: "ani-tv", type: "website", title: "ani-tv", description, images: ["/icon-512.png"] },
  twitter: { card: "summary" },
};

// The page reaches the edges of phones with a notch; the gutters and the menu keep clear of it.
export const viewport: Viewport = { viewportFit: "cover", themeColor: "#6fd3fa" };

const setLights = `var d=document.documentElement,p=location.pathname;d.dataset.lights=(${lightsOn.toString()})()?"on":"off";d.toggleAttribute("data-cinema",p.startsWith("/watch/")||p.startsWith("/hanime/watch/"));d.toggleAttribute("data-filtered",p==="/search"&&!!location.search)`;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${dela.variable} ${zen.variable}`} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: setLights }} />
      </head>
      <body className="antialiased">
        <Nav />
        <Sync />
        <main className="grow">{children}</main>
        {/* <footer className="wrap mt-24 flex flex-wrap justify-between gap-x-12 gap-y-3 border-t-2 border-line py-8 text-[15px] text-soft">
          <p className="max-w-[62ch]">
            ani-tv hosts no video. Show details and covers come from <a href="https://anilist.co" className="py-3 underline underline-offset-4">AniList</a> and belong to their owners.
          </p>
          <p>
            Light switch and pen marks by <a href="https://opensourceui.in" className="py-3 underline underline-offset-4">OpenSourceUI</a>
          </p>
        </footer> */}
        {process.env.VERCEL && <Analytics />}
      </body>
    </html>
  );
}
