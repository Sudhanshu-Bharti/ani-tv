import assert from "node:assert";
import { ahead, merge, newEpisodes, tick } from "./library.ts";

const lib = () => ({ shows: {}, watchLater: [], completed: [], history: [], settings: { dub: false, quality: "best", autoplay: true } });
const info = (id, total = 12) => ({ id, title: `Show ${id}`, total, cover: "", color: "" });
const entry = (id, status, progress, updatedAt, total) => ({ status, progress, updatedAt, info: info(id, total) });

// Ticking by hand
let l = lib();
tick(l, info(1, 3), [1, 2, 3], true);
assert.deepEqual([l.shows[1].lastEp, l.completed, l.history], [3, [1], []]);
tick(l, info(1, 3), [3], false);
assert.deepEqual([l.shows[1].lastEp, l.shows[1].watched, l.completed], [2, [1, 2], []], "unticking reopens a finished show");

// AniList coming in
l = lib();
merge(l, [entry(1, "CURRENT", 5, 100), entry(2, "PLANNING", 0, 100), entry(3, "COMPLETED", 12, 100), entry(4, "DROPPED", 2, 100)], 0);
assert.deepEqual([l.shows[1].watched, l.watchLater, l.completed, l.shows[4]], [[1, 2, 3, 4, 5], [2], [3], undefined]);
assert.equal(l.shows[1].updatedAt, 100_000, "importing a show doesn't count as watching it now");
l.watchLater = [];
merge(l, [entry(2, "PLANNING", 0, 100)], 100);
assert.deepEqual(l.watchLater, [], "a show taken off the list here stays off until AniList changes");
tick(l, info(1), [6, 7], true);
merge(l, [entry(1, "CURRENT", 6, 200)], 100);
assert.equal(l.shows[1].lastEp, 7, "never backwards");

// Going out
assert.deepEqual(ahead(l, [entry(1, "CURRENT", 6, 200), entry(2, "PLANNING", 0, 100), entry(3, "COMPLETED", 12, 100)]), [{ id: 1, progress: 7, status: "CURRENT" }]);
assert.deepEqual(ahead(l, [entry(1, "CURRENT", 7, 200), entry(3, "COMPLETED", 12, 100)]), [], "nothing to say when they agree");
tick(l, info(1), [8, 9, 10, 11, 12], true);
assert.equal(ahead(l, [entry(1, "REPEATING", 7, 200), entry(3, "COMPLETED", 12, 100)])[0].status, "COMPLETED");
l.shows[1].updatedAt = 1000;
assert.deepEqual(ahead(l, [entry(1, "DROPPED", 2, 200), entry(3, "COMPLETED", 12, 100)]), [], "a show dropped since stays dropped");

// New episodes
l = lib();
const at = (id, lastEp, updatedAt) => (l.shows[id] = { ...info(id, 0), watched: [], lastEp, updatedAt, resumeEp: 0 });
at(1, 4, 1000); at(2, 5, 1000); at(3, 7, 9e9); at(4, 0, 1000); at(5, 4, 1000).hidden = true;
const air = (mediaId, episode, airingAt) => ({ mediaId, episode, airingAt });
const found = newEpisodes(l, [air(1, 5, 50), air(1, 6, 60), air(2, 1181, 90), air(3, 8, 50), air(4, 1, 70), air(4, 7, 70), air(5, 5, 50)]);
assert.deepEqual(found.map((n) => [n.show.id, n.latest]), [[4, 7], [1, 6]], "behind by hundreds, already started, and removed shows stay out");
