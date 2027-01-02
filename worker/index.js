// Carries the video for ani-tv.site, which Vercel's free plan has no room for.
// Deploy: npx wrangler deploy. Needs the STREAM_KEY secret, the same one the site has.

const AGENT = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36";
const CORS = { "Access-Control-Allow-Origin": "*" };
const say = (status, text) => new Response(text, { status, headers: CORS });
const bytes = (b64) => Uint8Array.from(atob(b64.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));

/** Opens a link sealed by grant.seal in web/golib/scraper/proxy.go. Anything else throws. */
async function open(token, secret) {
  const sealed = bytes(token);
  const key = await crypto.subtle.importKey("raw", bytes(secret), "AES-GCM", false, ["decrypt"]);
  const plain = await crypto.subtle.decrypt({ name: "AES-GCM", iv: sealed.slice(0, 12) }, key, sealed.slice(12));
  const grant = JSON.parse(new TextDecoder().decode(plain));
  if (Date.now() / 1000 >= grant.e) throw new Error("expired");
  return grant;
}

/** Passes on the part of a whole file that the browser asks for, as it arrives: a file is too big to hold here. */
async function sendFile(url, headers, range) {
  const slow = new AbortController();
  const timer = setTimeout(() => slow.abort(new DOMException("video server took too long", "TimeoutError")), 10_000);
  const r = await fetch(url, { headers: range ? { ...headers, Range: range } : headers, signal: slow.signal }).finally(() => clearTimeout(timer));
  if (r.status !== 200 && r.status !== 206) return say(502, `video server: HTTP ${r.status}`);
  const out = new Headers({ ...CORS, "Content-Type": "video/mp4" });
  for (const name of ["Accept-Ranges", "Content-Length", "Content-Range"]) if (r.headers.has(name)) out.set(name, r.headers.get(name));
  return new Response(r.body, { status: r.status, headers: out });
}

export default {
  async fetch(request, env) {
    if (request.method !== "GET") return say(405, "GET only");
    let grant;
    try {
      grant = await open(new URL(request.url).pathname.slice(1), env.STREAM_KEY);
    } catch {
      return say(410, "stream expired");
    }
    const headers = { "User-Agent": AGENT };
    if (grant.r) headers.Referer = grant.r;
    if (grant.o) headers.Origin = grant.o;
    try {
      if (grant.f) return await sendFile(grant.u, headers, request.headers.get("Range"));
      const r = await fetch(grant.u, { headers, signal: AbortSignal.timeout(10_000) });
      if (!r.ok) return say(502, `video server: HTTP ${r.status}`);
      // Read whole, not passed through: only then can a server that is too slow still be answered with 504.
      return new Response(await r.arrayBuffer(), { headers: { ...CORS, "Content-Type": "application/octet-stream" } });
    } catch (e) {
      return say(e.name === "TimeoutError" ? 504 : 502, e.message);
    }
  },
};
