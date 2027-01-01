import assert from "node:assert";
import { isLast, skipAt, skipsOf } from "./skips.ts";

const part = (skipType, startTime, endTime) => ({ skipType, interval: { startTime, endTime } });
const skips = skipsOf({ results: [part("op", 62.7, 152.3), part("ed", 1336, 1425), part("mixed-op", 200, 290), part("recap", 10, 12)] }, 1420);
assert.deepEqual(skips, [{ kind: "intro", from: 62.7, to: 152.3 }, { kind: "outro", from: 1336, to: 1420 }], "no mixed parts or slivers, nothing past the end");

assert.equal(skipAt(skips, 60), undefined);
assert.equal(skipAt(skips, 63)?.kind, "intro");
assert.equal(skipAt(skips, 152), undefined, "gone just before it ends, or skipping would bring it back");
assert.equal(isLast(skips[1], 1420), true);
assert.equal(isLast(skips[1], 1460), false, "a scene after the credits is still to come");
assert.equal(isLast(skips[0], 153), false);
