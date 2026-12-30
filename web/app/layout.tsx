import type { Metadata } from "next";
import { Zen_Maru_Gothic } from "next/font/google";
import "./globals.css";
import { Nav } from "./components/nav";
import { skyAt } from "./lib/sky";

const zen = Zen_Maru_Gothic({ weight: ["500", "700"], subsets: ["latin"], variable: "--font-zen" });

export const metadata: Metadata = {
  title: "ani-tv",
  description: "Watch anime in your browser. No account, no ads, no bedtime.",
};

const setSky = `document.documentElement.dataset.sky=location.pathname.startsWith("/watch/")?"deep":(${skyAt.toString()})(new Date().getHours())`;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={zen.variable} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: setSky }} />
      </head>
      <body className="antialiased">
        <Nav />
        <main>{children}</main>
      </body>
    </html>
  );
}
