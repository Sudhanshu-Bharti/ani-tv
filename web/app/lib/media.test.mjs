import assert from "node:assert";
import { lastOut } from "./media.ts";

const now = Date.now() / 1000;
const airing = (at) => ({ status: "RELEASING", nextAiringEpisode: { episode: 6, airingAt: at } });
assert.equal(lastOut(airing(now + 3600)), 5);
assert.equal(lastOut(airing(now - 3600)), 6, "an episode that aired since the list was fetched is out");
assert.equal(lastOut({ status: "FINISHED", nextAiringEpisode: null }), Infinity);
assert.equal(lastOut({ status: "NOT_YET_RELEASED", nextAiringEpisode: null }), 0);
