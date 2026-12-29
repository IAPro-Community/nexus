import assert from 'node:assert/strict';
import test from 'node:test';
import { apiKind, idleGroup, requiredSoakSeconds, wakeSchedule } from './nex-soak-combined.mjs';

test('the eight-hour runner crosses each hour with one wake and reserves room for reconnection', () => {
  const hour = 3600000;
  const due = wakeSchedule(8 * hour);
  assert.equal(due.length, 8);
  for (const [i, at] of due.entries()) {
    assert.equal(Math.floor(at / hour), i);
    assert.equal((i + 1) * hour - at, 30000);
  }
  assert.deepEqual(wakeSchedule(25000), [10000]);
  assert.deepEqual(wakeSchedule(10000), [5000]);
});

test('combined runs require at least eight hours and honor a 72-hour requested duration', () => {
  assert.equal(requiredSoakSeconds(25), 28800);
  assert.equal(requiredSoakSeconds(28800), 28800);
  assert.equal(requiredSoakSeconds(259200), 259200);
  for (const seconds of [0, 9, 259201, 1.5, Number.NaN])
    assert.throws(() => requiredSoakSeconds(seconds), RangeError);
});

test('only presence POSTs are permitted while domain mutations are intercepted', () => {
  for (const method of ['GET', 'HEAD', 'OPTIONS'])
    assert.equal(apiKind(method, '/api/v1/hud'), 'apiReads');
  assert.equal(apiKind('POST', '/api/v1/nex/hub-status'), 'hubStatusPosts');
  for (const endpoint of [
    'assistant',
    'actions/propose',
    'actions/confirm',
    'memories',
    'hub-status/extra',
  ]) {
    for (const method of ['PUT', 'POST', 'PATCH', 'DELETE'])
      assert.equal(apiKind(method, '/api/v1/nex/' + endpoint), 'domainWrites');
  }
  assert.equal(apiKind('DELETE', '/api/v1/nex/hub-status'), 'domainWrites');
});

test('Linux idle CPU uses clock ticks per second with one logical core as denominator', () => {
  const before = { members: 'group', ticks: 100 };
  const after = { members: 'group', ticks: 350, pssKiB: 2310 };
  assert.deepEqual(idleGroup(before, after, 2000, 100), { oneCorePercent: 125, pssKiB: 2310 });
  assert.deepEqual(idleGroup(before, after, 2000, 250), { oneCorePercent: 50, pssKiB: 2310 });
  for (const mutation of [{ members: 'restarted' }, { ticks: 99 }, { pssKiB: NaN }])
    assert.equal(idleGroup(before, { ...after, ...mutation }, 2000, 100), null);
  assert.equal(idleGroup(before, null, 2000, 100), null);
  assert.equal(idleGroup(before, after, 2000, 0), null);
  assert.equal(idleGroup(before, after, 0, 100), null);
});
