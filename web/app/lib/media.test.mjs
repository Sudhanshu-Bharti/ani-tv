import assert from "node:assert";
import { blurb, lastOut, similarTo, smaller, synopsisOf, untilAir } from "./media.ts";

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

const pick = (id, rating = 1, more = {}) => ({ rating, mediaRecommendation: { id, type: "ANIME", isAdult: false, ...more } });
const nodes = [pick(1), pick(2, 0), pick(3, 5, { isAdult: true }), pick(4, 5, { type: "MANGA" }), pick(5), { rating: 9, mediaRecommendation: null }];
assert.deepEqual(similarTo({ relations: { edges: [{ node: { id: 5 } }] }, recommendations: { nodes } }).map((m) => m.id), [1]);
assert.deepEqual(similarTo({ relations: { edges: null }, recommendations: { nodes: null } }), [], "a show that came from a list");

assert.equal(blurb("Tom &amp; Jerry&#039;s <i>big</i><br><br>day.\n(Source: Crunchyroll)"), "Tom & Jerry's big day.");
assert.equal(blurb("one two three", 9), "one two…", "cut between words");
assert.equal(blurb(null), "");
assert.equal(synopsisOf({ description: "He&rsquo;s back&mdash;5 < 6 &#9733; <b>bold</b> &unknown;" }), "He’s back—5 < 6 ★ bold &unknown;");

const cover = (size) => `https://s4.anilist.co/file/anilistcdn/media/anime/cover/${size}/bx21.jpg`;
assert.equal(smaller(cover("large"), "medium"), cover("medium"));
assert.equal(smaller(cover("medium"), "small"), cover("small"), "a few shows have no large cover");
assert.equal(smaller("https://else.where/a.jpg", "small"), "https://else.where/a.jpg");
