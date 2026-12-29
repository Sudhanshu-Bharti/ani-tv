import "./globals.css";
import { Nav } from "./components/nav";

export const metadata = {
  title: "ani-tv",
  description: "Stream anime from the terminal — now on the web",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body className="bg-[#0f0d15] text-gray-100 antialiased">
        <Nav />
        <main className="max-w-7xl mx-auto px-4 py-6">{children}</main>
      </body>
    </html>
  );
}
