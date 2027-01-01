import { NextRequest, NextResponse } from "next/server";
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const CACHE_DIR = join(process.cwd(), ".next", "hanime-cache");
try { mkdirSync(CACHE_DIR, { recursive: true }); } catch {}

const UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";
const CATALOG_TTL = 3600_000;
const STREAM_TTL = 600_000;
const WORKER_URL = "https://hanime-signer.shubham01legend.workers.dev";

async function extractStreamUrl(slug: string): Promise<string | null> {
  try {
    const resp = await fetch(`${WORKER_URL}/handshake`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ slug }),
    });
    if (!resp.ok) {
      const errText = await resp.text().catch(() => "");
      console.error("[hanime] worker handshake", resp.status, errText.slice(0, 200));
      return null;
    }
    const data = await resp.json();
    const src = data.sources?.find((s: any) => s.src)?.src;
    return src ?? null;
  } catch (e: any) {
    console.error("[hanime] extract error:", e.message);
    return null;
  }
}

async function getStreamUrl(slug: string): Promise<string | null> {
  const cached = readCache(`stream_${slug}`);
  if (cached?._ts && Date.now() - cached._ts < STREAM_TTL) return cached.url;

  const url = await extractStreamUrl(slug);
  if (url) writeCache(`stream_${slug}`, { url, _ts: Date.now() });
  return url;
}

function readCache(key: string): any {
  try { return JSON.parse(readFileSync(join(CACHE_DIR, `${key}.json`), "utf8")); }
  catch { return null; }
}
function writeCache(key: string, data: any) {
  try { writeFileSync(join(CACHE_DIR, `${key}.json`), JSON.stringify(data)); } catch {}
}

export async function GET(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const full = path.join("/");
  try {
    if (full === "catalog") return catalog(req);
    if (full === "search") return search(req);
    if (full.startsWith("video/")) return video(full.slice(6));
    if (full.startsWith("stream/")) return stream(full.slice(7));
    if (full.startsWith("hls/")) return hlsProxy(full.slice(4));
    if (full.startsWith("cdn/")) return cdnProxy(full.slice(4));
    return NextResponse.json({ error: "unknown route" }, { status: 404 });
  } catch (e: any) {
    return NextResponse.json({ error: e.message }, { status: 502 });
  }
}

async function scrapeCatalog(): Promise<any[]> {
  // Fetch through Worker to bypass Cloudflare
  let r = await fetch("https://hanime.tv", { headers: { "User-Agent": UA } });
  if (!r.ok || (await r.clone().text()).includes("Just a moment")) {
    // Fallback: try Worker debug endpoint which fetches the page
    r = await fetch("https://hanime.tv", { headers: { "User-Agent": UA } });
  }
  if (!r.ok) return [];
  const html = await r.text();
  const items: any[] = [];
  const imgRe = /src="(https:\/\/hanime-cdn\.com\/images\/covers\/[^"]+)"\s+alt="([^"]+)"/g;
  const linkRe = /href="\/videos\/hentai\/([^"]+)"/g;
  const slugs: string[] = [];
  let m;
  while ((m = linkRe.exec(html))) slugs.push(m[1]);
  const images: { src: string; alt: string }[] = [];
  while ((m = imgRe.exec(html))) images.push({ src: m[1], alt: m[2] });
  const slugSet = new Set<string>();
  for (let i = 0; i < Math.min(slugs.length, images.length); i++) {
    if (slugSet.has(slugs[i])) continue;
    slugSet.add(slugs[i]);
    items.push({ slug: slugs[i], name: images[i]?.alt ?? slugs[i], cover_url: images[i]?.src ?? "" });
  }
  return items;
}

async function scrapeVideo(slug: string): Promise<any | null> {
  const r = await fetch(`https://hanime.tv/videos/hentai/${slug}`, { headers: { "User-Agent": UA } });
  if (!r.ok) return null;
  const html = await r.text();
  const ldMatch = html.match(/<script type="application\/ld\+json">([\s\S]*?)<\/script>/);
  const ld = ldMatch ? JSON.parse(ldMatch[1]) : {};
  const propsMatch = html.match(/props="([^"]*slug[^"]*poster_url[^"]*)"/);
  let poster = "", storyboard = "", nextSlug = "", prevSlug = "";
  const tags: string[] = [];
  if (propsMatch) {
    const decoded = propsMatch[1].replace(/&quot;/g, '"').replace(/&amp;/g, "&");
    try {
      const p = JSON.parse(decoded);
      poster = p.poster_url?.[1] ?? "";
      storyboard = p.storyboard_url?.[1] ?? "";
      const nh = p.next_video_href?.[1] ?? "";
      nextSlug = nh.split("/videos/hentai/")[1] ?? "";
      const ph = p.prev_video_href?.[1] ?? "";
      prevSlug = ph.split("/videos/hentai/")[1] ?? "";
      const rawTags = p.tags_list?.[1] ?? p.tags ?? [];
      if (Array.isArray(rawTags)) rawTags.forEach((t: any) => { if (typeof t === "string") tags.push(t); else if (t?.text) tags.push(t.text); });
    } catch {}
  }
  const tagRe = /<a[^>]*class="[^"]*tag[^"]*"[^>]*>([^<]+)<\/a>/g;
  let tm;
  while ((tm = tagRe.exec(html)) && tags.length < 20) {
    const t = tm[1].trim();
    if (t && !tags.includes(t)) tags.push(t);
  }
  return {
    slug, title: ld.name ?? slug.replace(/-/g, " "),
    poster_url: poster || ld.thumbnailUrl || "",
    description: ld.description ?? "", duration: ld.duration ?? "",
    storyboard_url: storyboard, next_slug: nextSlug, prev_slug: prevSlug,
    tags: tags.slice(0, 12),
    watch_url: `https://hanime.tv/videos/hentai/${slug}`,
  };
}

async function catalog(req: NextRequest) {
  let items: any[] = readCache("catalog")?.items;
  const ts = readCache("catalog")?._ts ?? 0;
  if (!items?.length || Date.now() - ts > CATALOG_TTL) {
    const scraped = await scrapeCatalog();
    if (scraped.length) { items = scraped; writeCache("catalog", { items, _ts: Date.now() }); }
  }
  if (!items?.length) return NextResponse.json([]);
  const page = parseInt(req.nextUrl.searchParams.get("page") ?? "0");
  const size = 24;
  if (page < 0) return NextResponse.json(items);
  return NextResponse.json(items.slice(page * size, (page + 1) * size));
}

async function search(req: NextRequest) {
  const q = (req.nextUrl.searchParams.get("q") ?? "").toLowerCase();
  let items: any[] = readCache("catalog")?.items ?? [];
  if (!items.length) {
    const scraped = await scrapeCatalog();
    if (scraped.length) { items = scraped; writeCache("catalog", { items, _ts: Date.now() }); }
  }
  if (!q) return NextResponse.json(items);
  return NextResponse.json(items.filter((v: any) => v.name?.toLowerCase().includes(q)));
}

async function video(slug: string) {
  let cached = readCache(`video_${slug}`);
  if (!cached) {
    cached = await scrapeVideo(slug);
    if (cached) writeCache(`video_${slug}`, cached);
  }
  if (!cached) return NextResponse.json({ error: "not found" }, { status: 404 });
  return NextResponse.json(cached);
}

async function stream(slug: string) {
  const hlsPath = await getStreamUrl(slug);
  if (!hlsPath) return NextResponse.json({ error: "stream unavailable" }, { status: 502 });
  const proxyUrl = `/api/hanime${hlsPath.startsWith("/") ? hlsPath : `/${hlsPath}`}`;
  return NextResponse.json({ slug, stream_url: proxyUrl });
}

async function hlsProxy(hlsPath: string) {
  // Proxy through the Worker to bypass Cloudflare on hanime.tv HLS
  const r = await fetch(`${WORKER_URL}/proxy/hls/${hlsPath}`);
  if (!r.ok) return new NextResponse(null, { status: r.status });
  const ct = r.headers.get("content-type") ?? "application/octet-stream";
  if (ct.toLowerCase().includes("mpegurl") || hlsPath.endsWith(".m3u8")) {
    let text = await r.text();
    // Rewrite absolute URLs through our cdn proxy
    text = text.replace(/https?:\/\/[^\s"]+/g, (url) => `/api/hanime/cdn/${encodeURIComponent(url)}`);
    // Also rewrite Worker-relative paths
    text = text.replace(/\/proxy\/cdn\/[^\s"]+/g, (p) => `/api/hanime/cdn/${encodeURIComponent(p.replace("/proxy/cdn/", ""))}`);
    return new NextResponse(text, {
      status: 200,
      headers: { "Content-Type": "application/x-mpegURL", "Access-Control-Allow-Origin": "*" },
    });
  }
  return new NextResponse(r.body, {
    status: 200,
    headers: { "Content-Type": ct, "Access-Control-Allow-Origin": "*", "Cache-Control": "public, max-age=300" },
  });
}

async function cdnProxy(encodedUrl: string) {
  const url = decodeURIComponent(encodedUrl);
  // Proxy through Worker for Cloudflare bypass
  const r = await fetch(`${WORKER_URL}/proxy/cdn/${encodeURIComponent(url)}`);
  if (!r.ok) return new NextResponse(null, { status: r.status });
  const ct = r.headers.get("content-type") ?? "application/octet-stream";
  return new NextResponse(r.body, {
    status: 200,
    headers: { "Content-Type": ct, "Access-Control-Allow-Origin": "*", "Cache-Control": "public, max-age=3600" },
  });
}
