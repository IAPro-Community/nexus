import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { requiredSoakSeconds, wakeSchedule } from './nex-soak-combined.mjs';
import { summarizeNexSoak } from './nex-soak-report.mjs';

function stats(values) {
  if (!values.length) return null;
  assert.ok(
    values.every((v) => Number.isFinite(v) && v >= 0),
    'Invalid measurement',
  );
  const ordered = [...values].sort((a, b) => a - b);
  return {
    first: values[0],
    last: values.at(-1),
    p95: ordered[Math.ceil(values.length * 0.95) - 1],
    max: ordered.at(-1),
  };
}

export function analyzeCombined(report, records, log) {
  assert.ok(
    Number.isSafeInteger(report.seconds) &&
      report.seconds > 0 &&
      report.seconds <= Number.MAX_SAFE_INTEGER / 1000,
  );
  const requiredSeconds = requiredSoakSeconds(report.seconds);
  if (report.requiredSeconds !== undefined)
    assert.equal(report.requiredSeconds, requiredSeconds, 'Required soak duration mismatch');
  const timing = summarizeNexSoak(log, { requiredSeconds });
  assert.notEqual(timing.status, 'FAIL', timing.issues.join(', '));
  assert.ok(['PARTIAL', 'SMOKE', 'PASS'].includes(report.status));
  assert.match(report.revision, /^[a-f0-9]{40}$/);
  const idle = [],
    wakes = [];
  let last = -1;
  for (const row of records) {
    assert.ok(Boolean(row.idle) !== Boolean(row.wake));
    const sample = row.idle ?? row.wake;
    assert.ok(Number.isSafeInteger(sample.elapsedMs) && sample.elapsedMs > last, 'Sample order');
    last = sample.elapsedMs;
    if (row.idle) {
      assert.ok(Number.isSafeInteger(sample.durationMs) && sample.durationMs > 0);
      assert.ok(
        sample.polls.length === 3 && sample.polls.every((n) => Number.isSafeInteger(n) && n >= 0),
      );
      idle.push(sample);
    } else {
      assert.equal(sample.polls, 6);
      assert.ok(sample.frozenMs > 0 && sample.elapsedMs >= report.scheduledMs[wakes.length]);
      wakes.push(sample);
    }
  }
  const complete = idle.filter((s) => s.core && s.chromium);
  const duration = idle.reduce((sum, s) => sum + s.durationMs, 0);
  assert.equal(report.idleMs, duration);
  assert.equal(report.idleSamples, idle.length);
  assert.equal(report.linuxSamples, complete.length);
  assert.deepEqual(report.wakes, wakes);
  assert.equal(report.wakeReceiptsUnchanged, wakes.length);
  assert.equal(report.failedOfflinePolls, wakes.length);
  for (const field of ['domainWrites', 'unexpectedFailures', 'repeatedNotifications'])
    assert.equal(report[field], 0, field);
  if (report.status !== 'PARTIAL') {
    assert.deepEqual(report.integrity, timing);
    assert.equal(report.seconds, timing.footer?.seconds);
    assert.ok(last <= timing.elapsedMs && duration <= timing.elapsedMs + idle.length);
    assert.equal(report.status, report.seconds >= 28800 ? 'PASS' : 'SMOKE');
    assert.equal(timing.status, report.status === 'PASS' ? 'PASS' : 'PARTIAL');
    assert.equal(report.scheduledMs.length, Math.max(1, Math.floor(report.seconds / 3600)));
    assert.deepEqual(report.scheduledMs, wakeSchedule(report.seconds * 1000));
    assert.equal(wakes.length, report.scheduledMs.length);
    assert.equal(report.finalReceiptsUnchanged, true);
    assert.ok(complete.length > 0, 'Missing Linux measurements');
  }
  const group = (name) => ({
    cpuPercentOfOneCore: stats(complete.map((s) => s[name].oneCorePercent)),
    pssKiB: stats(complete.map((s) => s[name].pssKiB)),
  });
  return {
    status: report.status,
    revision: report.revision,
    requiredSeconds,
    elapsedMs: timing.elapsedMs,
    idleMs: duration,
    windows: idle.length,
    pairedLinuxWindows: complete.length,
    core: group('core'),
    chromium: group('chromium'),
    idlePollsPerHour: duration
      ? report.pollPaths.map((path, i) => ({
          path,
          rate: Math.round((idle.reduce((sum, s) => sum + s.polls[i], 0) * 3600000) / duration),
        }))
      : null,
    interruptions: wakes.length,
    offlineMs: stats(wakes.map((w) => w.offlineMs)),
    reconnectMs: stats(wakes.map((w) => w.reconnectMs)),
  };
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  const read = (name) => readFileSync(join(process.argv[2], name), 'utf8');
  const rows = read('combined.jsonl')
    .trim()
    .split('\n')
    .filter(Boolean)
    .map((line) => JSON.parse(line));
  const result = analyzeCombined(JSON.parse(read('combined-summary.json')), rows, read('hud.log'));
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = { PASS: 0, PARTIAL: 2, SMOKE: 2 }[result.status];
}
