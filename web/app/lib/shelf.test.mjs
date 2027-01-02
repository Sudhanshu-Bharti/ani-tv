import assert from "node:assert";
import { STEP, halfWidth, offset, pose, spineTitle, stand } from "./shelf.ts";

assert.equal(offset(1, 0, 40), 1);
assert.equal(offset(39, 0, 40), -1);
assert.equal(offset(0, -3, 40), 3);
assert.equal(offset(5, 85, 40), 0);

assert.equal(pose(0).open, 1);
assert.ok(Math.abs(pose(0).x) < 1e-9);
assert.equal(pose(1).open, 0);
assert.equal(pose(-2.5).open, 0);
for (let r = -4; r < 4; r += 0.01) {
  const a = pose(r), b = pose(r + 1), soon = pose(r + 0.01);
  assert.ok(b.x - halfWidth(b.open) - a.x - halfWidth(a.open) > 0.029, `tapes cut into each other at ${r}`);
  assert.ok(soon.x > a.x && soon.x - a.x < 0.02, `a tape jumps or backs up at ${r}`);
}
assert.ok(Math.abs(pose(3).x - pose(2).x - STEP) < 1e-9);

assert.equal(spineTitle("Frieren: Beyond Journey’s End"), "Frieren");
assert.equal(spineTitle("86: Eighty-Six"), "86: Eighty-Six");

assert.match(stand(0).transform, /^translate3d\(calc\(var\(--H\) \* -?0\.0000\).*rotateY\(-90\.000deg\)$/, "the open tape faces you");
assert.match(stand(4).transform, /rotateY\(-?0\.000deg\)$/);
assert.equal(stand(4)["--spine-shade"], "0.000");
