import assert from "node:assert/strict";
import { tapAfter } from "./taps.ts";

const run = (...taps) => taps.reduce((last, [time, x]) => tapAfter(last, time, x), null);

assert.equal(run([0, 0.1]).seconds, 0); // one tap is for the controls
assert.deepEqual(run([0, 0.1], [200, 0.2]), { time: 200, side: -1, seconds: 10 });
assert.equal(run([0, 0.9], [200, 0.9], [400, 0.9]).seconds, 20); // and every quick one after
assert.equal(run([0, 0.9], [500, 0.9]).seconds, 0); // too slow
assert.equal(run([0, 0.1], [200, 0.9]).seconds, 0); // other side
assert.equal(run([0, 0.5], [200, 0.5]).seconds, 0); // the middle only plays and pauses
