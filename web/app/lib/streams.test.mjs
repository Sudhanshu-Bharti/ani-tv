import assert from "node:assert";
import { askFor } from "./media.ts";
import { findEarly, findStream } from "./streams.ts";

const asked = [];
let ok = true;
globalThis.fetch = async (url) => {
  asked.push(url);
  return { ok, status: 502, json: async () => ({ url: `${asked.length}` }) };
};

const show = askFor({ id: 7, title: { romaji: "Sousou no Frieren", english: "Frieren & co" } });
assert.equal(show, "q=Sousou+no+Frieren&q=Frieren+%26+co&id=7");
assert.equal(askFor({ id: 7, title: { romaji: "Bleach", english: "Bleach" } }), "q=Bleach&id=7", "one name is asked for once");
assert.equal(askFor({ id: 7, title: { romaji: "Bleach", english: null } }), "q=Bleach&id=7");

const wanted = { show, ep: 2, dub: false, quality: "auto" };
findEarly(wanted);
findEarly(wanted);
assert.equal(asked.length, 1, "reaching twice asks once");
assert.equal((await findStream(wanted)).url, "1", "playing takes what was found early");
await findStream(wanted, ["a.top"]);
assert.match(asked[1], /&failed=a\.top$/, "a retry asks again");
await findStream({ ...wanted, dub: true });
assert.equal(asked.length, 3);

ok = false;
findEarly(wanted);
await new Promise((r) => setTimeout(r));
ok = true;
await findStream(wanted);
assert.equal(asked.length, 5, "a failed early look isn't handed out");
