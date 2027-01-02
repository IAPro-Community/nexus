import assert from 'node:assert/strict';
import { test } from 'node:test';
import { analyzeCombined } from './nex-soak-analysis.mjs';
import { summarizeNexSoak } from './nex-soak-report.mjs';
import { wakeSchedule } from './nex-soak-combined.mjs';

function fixture(seconds = 28800) {
  const cycles = seconds / 60 + 1;
  const log =
    Array.from({ length: cycles }, (_, i) => {
      const elapsedMs = 1000 + i * 60000;
      return JSON.stringify({
        utc: new Date(elapsedMs).toISOString(),
        cycle: i + 1,
        elapsedMs,
        paintMs: 23,
        Nodes: 23,
        JSHeapUsedSize: 500,
        TaskDuration: i + 1,
      });
    }).join('\n') + `\nPASS ${seconds} seconds ${cycles} cycles`;
  const scheduledMs = wakeSchedule(seconds * 1000);
  const wakes = scheduledMs.map((elapsedMs) => ({
    elapsedMs,
    polls: 6,
    frozenMs: 8000,
    offlineMs: 84,
    reconnectMs: 100,
  }));
  const records = wakes.flatMap((wake) => [
    {
      idle: {
        elapsedMs: wake.elapsedMs - 61000,
        durationMs: 60000,
        core: { oneCorePercent: 0.2, pssKiB: 52000 },
        chromium: { oneCorePercent: 11, pssKiB: 200000 },
        polls: [7, 7, 7],
      },
    },
    { wake },
  ]);
  const report = {
    revision: 'a'.repeat(40),
    status: 'PASS',
    seconds,
    requiredSeconds: Math.max(28800, seconds),
    scheduledMs,
    wakes,
    idleSamples: scheduledMs.length,
    linuxSamples: scheduledMs.length,
    idleMs: scheduledMs.length * 60000,
    domainWrites: 0,
    repeatedNotifications: 0,
    unexpectedFailures: 0,
    wakeReceiptsUnchanged: scheduledMs.length,
    failedOfflinePolls: scheduledMs.length,
    finalReceiptsUnchanged: true,
    integrity: summarizeNexSoak(log, { requiredSeconds: Math.max(28800, seconds) }),
    pollPaths: ['hud', 'events', 'watch'],
  };
  return { report, records, log };
}
test('paired Linux measurements and hourly rates use measured idle time', () => {
  const { report, records, log } = fixture();
  const result = analyzeCombined(report, records, log);
  assert.equal(result.status, 'PASS');
  assert.equal(result.idlePollsPerHour[0].rate, 420);
  assert.equal(result.chromium.pssKiB.p95, 200000);
  assert.equal(analyzeCombined({ ...report, status: 'PARTIAL' }, records, log).status, 'PARTIAL');
});

test('combined analysis preserves 8h and enforces a requested 72h gate', () => {
  const eightHour = fixture();
  assert.equal(analyzeCombined(eightHour.report, eightHour.records, eightHour.log).status, 'PASS');

  const falsePass = {
    ...eightHour.report,
    seconds: 259200,
    requiredSeconds: 259200,
    scheduledMs: wakeSchedule(259200000),
  };
  assert.throws(() => analyzeCombined(falsePass, eightHour.records, eightHour.log));

  const sevenTwoHour = fixture(259200);
  const result = analyzeCombined(sevenTwoHour.report, sevenTwoHour.records, sevenTwoHour.log);
  assert.equal(result.status, 'PASS');
  assert.equal(result.requiredSeconds, 259200);
  assert.equal(result.elapsedMs, 259201000);
  assert.equal(result.interruptions, 72);
});

test('rejects missing or duplicated rows, invalid counters and inconsistent receipts', () => {
  const { report, records, log } = fixture();
  for (const change of [
    { unexpectedFailures: 1 },
    { finalReceiptsUnchanged: false },
    { domainWrites: 1 },
    { repeatedNotifications: 1 },
    { wakeReceiptsUnchanged: 7 },
    { linuxSamples: 1 },
    { idleMs: 1 },
    { scheduledMs: [] },
    { status: 'SMOKE' },
  ]) {
    assert.throws(() => analyzeCombined({ ...report, ...change }, records, log));
  }
  assert.throws(() => analyzeCombined(report, records.slice(1), log));
  assert.throws(() => analyzeCombined(report, records.concat(records), log));
  assert.throws(() => analyzeCombined(report, records, log.split('PASS')[0]));
  records[0].idle.core.pssKiB = -1;
  assert.throws(() => analyzeCombined(report, records, log));
});
