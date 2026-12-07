import assert from 'node:assert';
import { EPISODE, LAST, NIGHT, clock, episode, moment } from './src/night.js';

assert.equal(clock(0), '9:00 pm');
assert.equal(clock(8 * EPISODE), '12:12 am');
assert.equal(clock(NIGHT), '5:24 am');
assert.equal(episode(NIGHT), LAST);
for (let ep = 0; ep <= LAST; ep++) assert.ok(moment(ep).line, `episode ${ep} has no line`);
