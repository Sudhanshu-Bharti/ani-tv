import assert from "node:assert";
import { parentOf, stepsBack, visit } from "./trail.ts";

visit("/show/1");
assert.equal(stepsBack(), 0, "a shared link has nothing behind it");
visit("/watch/1/1");
visit("/watch/1/2");
visit("/watch/1/3");
assert.equal(stepsBack(), 3, "back leaves the player, not the episode");
visit("/show/1", true);
assert.equal(stepsBack(), 0);
visit("/");
visit("/show/1");
assert.equal(stepsBack(), 1, "a link to a page already seen is a new step");
visit("/", true);
assert.equal(stepsBack(), 1);
assert.deepEqual(["/watch/21/5", "/show/21", "/hanime/watch/x"].map(parentOf), ["/show/21", "/", "/hanime"]);
