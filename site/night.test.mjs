import assert from 'node:assert';
import { LAST, clock, moment } from './src/night.js';

assert.equal(clock(0), '9:00 pm');
assert.equal(clock(8), '12:12 am');
assert.equal(clock(LAST), '5:24 am');
for (let ep = 0; ep <= LAST; ep++) assert.ok(moment(ep).line, `episode ${ep} has no line`);
