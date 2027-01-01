import assert from "node:assert";
import { weekOf } from "./schedule.ts";

const now = new Date(2027, 0, 1, 15);
const at = (d, h, episode = 1, id = 1) => ({ episode, airingAt: new Date(2027, 0, d, h).getTime() / 1000, media: { id } });
const week = weekOf([at(0, 23), at(1, 0), at(1, 23), at(2, 0), at(7, 23), at(8, 0)], now);
assert.deepEqual(week.map((d) => d.slots.length), [2, 1, 0, 0, 0, 0, 1], "midnight starts a day; yesterday and next week stay out");

const [today] = weekOf([at(1, 9, 2), at(1, 9, 1), at(1, 9, 3), at(1, 9, 5, 2)], now);
assert.deepEqual(today.slots.map((s) => [s.media.id, s.episode, s.through]), [[1, 1, 3], [2, 5, 5]], "episodes out at once share a line");
