import assert from "node:assert";
import { allowed, matches, rowsOf, sibling } from "./hanime.ts";

const title = (slug, more = {}) => ({ slug, name: slug, search_titles: "", description: "", cover_url: "", tags: [], ...more });

assert.equal(allowed(title("a", { tags: ["nurse"] })), true);
assert.equal(allowed(title("a", { tags: ["School Girl"] })), false);
assert.equal(allowed(title("a", { tags: ["2000-year-old dragon girl"] })), false);
assert.equal(allowed(title("a", { description: "Two high school students" })), false);
assert.equal(allowed(title("a", { search_titles: "Some Gakuen" })), false);

const titles = new Map(["x-1", "x-2", "y"].map((s) => [s, title(s)]));
const link = (s) => `<a href="/videos/hentai/${s}"></a>`;
const html = `<h2 class="a">Recent Uploads</h2>${link("y")}${link("barred")}${link("y")}<h2>Random</h2>${link("x-2")}<h2>Trending</h2>${link("x-1")}`;
assert.deepEqual(
  rowsOf(html, titles).map((r) => [r.title, r.items.map((t) => t.slug)]),
  [["Trending", ["x-1"]], ["Recently added", ["y"]]],
  "only known sections, only allowed titles, each once",
);

assert.equal(sibling("x-1", 1, titles)?.slug, "x-2");
assert.equal(sibling("x-2", 1, titles), undefined);
assert.equal(sibling("y", 1, titles), undefined);
assert.equal(matches(title("a", { tags: ["nurse"] }), "Nurse"), true);
