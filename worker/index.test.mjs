import assert from "node:assert/strict";
import worker from "./index.js";

const raw = crypto.getRandomValues(new Uint8Array(32));
const env = { STREAM_KEY: Buffer.from(raw).toString("base64") };
async function seal(grant) {
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const key = await crypto.subtle.importKey("raw", raw, "AES-GCM", false, ["encrypt"]);
  const sealed = await crypto.subtle.encrypt({ name: "AES-GCM", iv }, key, new TextEncoder().encode(JSON.stringify(grant)));
  return Buffer.concat([iv, Buffer.from(sealed)]).toString("base64url");
}
const get = (token) => worker.fetch(new Request(`https://w.dev/${token}`), env);
const later = Date.now() / 1000 + 60;
const good = await seal({ u: "https://cdn.top/1.ts", r: "https://p.top/", o: "https://p.top", e: later });

let asked;
globalThis.fetch = async (url, init) => ((asked = { url, ...init.headers }), new Response("video"));
let r = await get(good);
assert.equal(await r.text(), "video");
assert.equal(r.headers.get("access-control-allow-origin"), "*");
assert.equal(asked.url, "https://cdn.top/1.ts");
assert.equal(asked.Referer, "https://p.top/");

asked = undefined;
for (const bad of ["", "x", good.slice(0, -2) + (good.endsWith("AA") ? "BB" : "AA"), await seal({ u: "https://cdn.top/1.ts", e: later - 120 })]) {
  assert.equal((await get(bad)).status, 410);
}
assert.equal(asked, undefined, "a bad link must not fetch anything");

globalThis.fetch = async () => new Response("<html>no</html>", { status: 403 });
assert.equal((await get(good)).status, 502);
globalThis.fetch = async () => { throw new DOMException("too slow", "TimeoutError"); };
assert.equal((await get(good)).status, 504);

const file = await seal({ u: "https://cdn.top/1.mp4", r: "https://p.top/", f: true, e: later });
globalThis.fetch = async (url, init) => ((asked = init.headers), new Response("456", { status: 206, headers: { "Content-Range": "bytes 4-6/10", "Content-Length": "3" } }));
r = await worker.fetch(new Request(`https://w.dev/${file}`, { headers: { Range: "bytes=4-6" } }), env);
assert.equal(asked.Range, "bytes=4-6");
assert.equal(asked.Referer, "https://p.top/");
assert.equal(r.status, 206, "without this the browser can't seek");
assert.equal(r.headers.get("content-range"), "bytes 4-6/10");
assert.equal(r.headers.get("content-type"), "video/mp4");
assert.equal(await r.text(), "456");
globalThis.fetch = async () => new Response("no", { status: 404 });
assert.equal((await worker.fetch(new Request(`https://w.dev/${file}`), env)).status, 502);
