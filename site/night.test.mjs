import assert from 'node:assert';
import { EPISODE, LAST, NIGHT, clock, episode, moment, screens } from './src/night.js';

assert.equal(clock(0), '9:00 pm');
assert.equal(clock(8 * EPISODE), '12:12 am');
assert.equal(clock(NIGHT), '5:24 am');
assert.equal(episode(NIGHT), LAST);
for (let ep = 0; ep <= LAST; ep++) assert.ok(moment(ep).line, `episode ${ep} has no line`);
for (let ep = 0; ep <= LAST; ep++) {
  const m = moment(ep);
  assert.ok(m.note, `episode ${ep} has no note`);
  assert.ok(screens[m.screen], `episode ${ep} shows a screen with no alt text: ${m.screen}`);
}
