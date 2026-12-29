import "./globals.css";
import { Nav } from "./components/nav";

export const metadata = {
  title: "ani-tv",
  description: "Stream anime from the terminal — now on the web",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body className="antialiased">
        <Nav />
        <main>{children}</main>
      </body>
    </html>
  );
}
