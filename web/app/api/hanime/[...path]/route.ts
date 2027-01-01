import { NextRequest, NextResponse } from "next/server";
import { allowed, matches, rowsOf, sibling, type Row, type Title } from "../../../lib/hanime";

const CATALOG_TTL = 3600_000;
const STREAM_TTL = 600_000;
const CATALOG_URL = "https://guest.freeanimehentai.net/api/v11/search_hvs";
const WORKER_URL = "https://hanime-signer.shubham01legend.workers.dev";

const cache = new Map<string, { data: any; ts: number }>();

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

async function getStreamUrl(slug: string, fresh: boolean): Promise<string | null> {
  const cached = readCache(`stream_${slug}`);
  if (!fresh && cached?._ts && Date.now() - cached._ts < STREAM_TTL) return cached.url;

  const url = await extractStreamUrl(slug);
  if (url) writeCache(`stream_${slug}`, { url, _ts: Date.now() });
  return url;
}

function readCache(key: string): any {
  const entry = cache.get(key);
  return entry?.data ?? null;
}
function writeCache(key: string, data: any) {
  cache.set(key, { data, ts: Date.now() });
}

export async function GET(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  const { path } = await params;
  const full = path.join("/");
  try {
    if (full === "catalog") return await catalog();
    if (full === "search") return await search(req);
    if (full.startsWith("video/")) return await video(full.slice(6));
    if (full.startsWith("stream/")) return await stream(full.slice(7), req.nextUrl.searchParams.has("fresh"));
    if (full.startsWith("hls/")) return hlsProxy(full.slice(4));
    if (full.startsWith("cdn/")) return cdnProxy(full.slice(4));
    return NextResponse.json({ error: "unknown route" }, { status: 404 });
  } catch (e: any) {
    return NextResponse.json({ error: e.message }, { status: 502 });
  }
}

async function fetchViaWorker(url: string): Promise<Response> {
  return fetch(`${WORKER_URL}/proxy/cdn/${encodeURIComponent(url)}`);
}

interface Shop {
  titles: Map<string, Title>;
  rows: Row[];
  _ts: number;
}
let opening: Promise<Shop> | null = null;

async function openShop(): Promise<Shop> {
  const [list, home] = await Promise.all([fetchViaWorker(CATALOG_URL), fetchViaWorker("https://hanime.tv")]);
  if (!list.ok || !home.ok) throw new Error(`catalog ${list.status}, homepage ${home.status}`);
  const all: Title[] = (await list.json()).data;
  const titles = new Map(all.filter(allowed).map((t) => [t.slug, t]));
  const rows = rowsOf(await home.text(), titles);
  if (!rows.length) throw new Error("no sections found on the homepage");
  return { titles, rows, _ts: Date.now() };
}

/** Every request goes through here, so a title the filter drops can't be listed or played. */
async function shop(): Promise<Shop> {
  const cached: Shop | null = readCache("shop");
  if (cached && Date.now() - cached._ts < CATALOG_TTL) return cached;
  opening ??= openShop().finally(() => (opening = null));
  try {
    const fresh = await opening;
    writeCache("shop", fresh);
    return fresh;
  } catch (e) {
    if (cached) return cached;
    throw e;
  }
}

const card = ({ slug, name, cover_url }: Title) => ({ slug, name, cover_url });

async function catalog() {
  const { rows } = await shop();
  return NextResponse.json(rows.map((r) => ({ title: r.title, items: r.items.map(card) })));
}

async function search(req: NextRequest) {
  const q = (req.nextUrl.searchParams.get("q") ?? "").trim();
  const { rows } = await shop();
  const shown = [...new Map(rows.flatMap((r) => r.items).map((t) => [t.slug, t])).values()];
  return NextResponse.json(shown.filter((t) => matches(t, q)).map(card));
}

async function video(slug: string) {
  const { titles } = await shop();
  const t = titles.get(slug);
  if (!t) return NextResponse.json({ error: "not found" }, { status: 404 });
  const next = sibling(slug, 1, titles), previous = sibling(slug, -1, titles);
  return NextResponse.json({ ...card(t), tags: t.tags, next: next && card(next), previous: previous && card(previous) });
}

async function stream(slug: string, fresh: boolean) {
  if (!(await shop()).titles.has(slug)) return NextResponse.json({ error: "not found" }, { status: 404 });
  const hlsPath = await getStreamUrl(slug, fresh);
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
