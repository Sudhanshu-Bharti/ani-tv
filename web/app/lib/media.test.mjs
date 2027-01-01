import assert from "node:assert";
import { lastOut, untilAir } from "./media.ts";

const now = Date.now() / 1000;
const airing = (at) => ({ status: "RELEASING", nextAiringEpisode: { episode: 6, airingAt: at } });
assert.equal(lastOut(airing(now + 3600)), 5);
assert.equal(lastOut(airing(now - 3600)), 6, "an episode that aired since the list was fetched is out");
assert.equal(lastOut({ status: "FINISHED", nextAiringEpisode: null }), Infinity);
assert.equal(lastOut({ status: "NOT_YET_RELEASED", nextAiringEpisode: null }), 0);

const at = Date.UTC(2027, 0, 1);
const until = (hours) => untilAir(at / 1000 + hours * 3600, at);
const say = (n, unit) => new Intl.RelativeTimeFormat(undefined).format(n, unit);
assert.equal(until(0.5), say(30, "minute"));
assert.equal(until(5), say(5, "hour"));
assert.equal(until(72), say(3, "day"));
assert.equal(until(-1), say(1, "minute"), "never counts backwards");
