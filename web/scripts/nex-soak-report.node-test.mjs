import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { summarizeNexSoak } from './nex-soak-report.mjs';

function sample(cycle, overrides = {}) {
  const elapsedMs = 1000 + (cycle - 1) * 60_000;
  return JSON.stringify({
    utc: new Date(elapsedMs).toISOString(),
    cycle,
    elapsedMs,
    paintMs: cycle,
    Nodes: cycle + 1,
    JSHeapUsedSize: cycle * 1024,
    TaskDuration: 10 + (cycle - 1) * 3,
    ...overrides,
  });
}

const samples = Array.from({ length: 481 }, (_, i) => sample(i + 1));
const full = samples.join('\n');
const footer = 'PASS 28800 seconds 481 cycles';

test('requires a matching footer after eight hours and uses nearest-rank p95', () => {
  const report = summarizeNexSoak(full + '\n' + footer + '\n');
  assert.equal(report.status, 'PASS');
  assert.equal(report.elapsedMs, 28_801_000);
  assert.equal(report.paintMs.p95, 457);
  assert.equal(report.heapBytes.p95, 457 * 1024);
  assert.equal(report.nodes.p95, 458);
  assert.deepEqual(report.taskDuration, {
    observedMs: 28_800_000,
    seconds: 1440,
    occupiedPercent: 5,
  });
});

test('requires explicit 72-hour coverage for the NEX promotion soak', () => {
  const eightHourReport = summarizeNexSoak(full + '\n' + footer + '\n', {
    requiredSeconds: 72 * 60 * 60,
  });
  assert.equal(eightHourReport.status, 'PARTIAL');
  assert.equal(eightHourReport.requiredMs, 72 * 60 * 60 * 1000);

  const durationSeconds = 72 * 60 * 60;
  const cycles = durationSeconds / 60 + 1;
  const durationSamples = Array.from({ length: cycles }, (_, index) => {
    const cycle = index + 1;
    const elapsedMs = 1000 + index * 60_000;
    return sample(cycle, { elapsedMs, utc: new Date(elapsedMs).toISOString() });
  });
  const report = summarizeNexSoak(
    durationSamples.join('\n') + `\nPASS ${durationSeconds} seconds ${cycles} cycles\n`,
    { requiredSeconds: durationSeconds },
  );
  assert.equal(report.status, 'PASS');
  assert.equal(report.requiredMs, durationSeconds * 1000);
});

test('live and short completed runs stay partial, even if they observed eight hours', () => {
  for (const log of [
    '',
    sample(1),
    full,
    full + '\n{"utc":',
    full + '\nPASS 28800 sec',
    full + '\nPASS 28799 seconds 481 cycles',
    [sample(1), sample(2), 'PASS 60 seconds 2 cycles'].join('\r\n'),
  ]) {
    assert.equal(summarizeNexSoak(log).status, 'PARTIAL');
  }
  assert.equal(summarizeNexSoak(sample(1)).taskDuration, null);
});

test('handles a short final interval and excludes browser startup from occupancy', () => {
  const log = [
    sample(1),
    sample(2),
    sample(3, { elapsedMs: 63000, utc: new Date(63000).toISOString(), TaskDuration: 13.1 }),
    'PASS 62 seconds 3 cycles',
  ].join('\n');
  const report = summarizeNexSoak(log);
  assert.equal(report.status, 'PARTIAL');
  assert.deepEqual(report.taskDuration, { observedMs: 62000, seconds: 3.1, occupiedPercent: 5 });
});

test('rejects gaps, clock reversals, missing metrics, malformed lines and counter resets', () => {
  for (const next of [
    sample(1),
    sample(3),
    sample(2, { TaskDuration: 9 }),
    sample(2, { Nodes: null }),
    sample(2, { JSHeapUsedSize: undefined }),
    sample(2, { paintMs: -1 }),
    sample(2, { utc: 'yesterday' }),
    sample(2, { utc: new Date(100).toISOString() }),
    sample(2, { elapsedMs: 100 }),
    sample(2, { utc: new Date(130000).toISOString() }),
    sample(2, { elapsedMs: 130000 }),
    'bad JSON',
    '{"cycle":\n',
    'Error: Browser console errors',
  ]) {
    const report = summarizeNexSoak(sample(1) + '\n' + next);
    assert.equal(report.status, 'FAIL', next);
    assert.ok(report.issues.length);
  }
  assert.equal(
    summarizeNexSoak(sample(1, { elapsedMs: 28_800_000 }) + '\nPASS 28800 seconds 1 cycles').status,
    'FAIL',
  );
});

test('rejects forged or duplicated completion markers and post-run errors', () => {
  for (const marker of [
    'PASS 28800 seconds 480 cycles',
    'PASS 28805 seconds 481 cycles',
    'PASS 20000 seconds 481 cycles',
    footer + '\n' + footer,
    footer + '\nError: server stopped',
  ]) {
    assert.equal(summarizeNexSoak(full + '\n' + marker).status, 'FAIL');
  }
  assert.equal(summarizeNexSoak(footer).status, 'FAIL');
});

test('compares wall and monotonic duration across all complete samples', () => {
  const compressed = samples.map((_, i) =>
    sample(i + 1, { utc: new Date(1000 + i * 30_000).toISOString() }),
  );
  const report = summarizeNexSoak([...compressed, footer].join('\n'));
  assert.equal(report.clockDriftMs, -14_400_000);
  assert.equal(report.status, 'FAIL');
});

test('CLI returns distinct machine-readable exit codes and preserves the input', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'nex-soak-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const file = join(dir, 'hud.log');
  const cli = fileURLToPath(new URL('./nex-soak-report.mjs', import.meta.url));
  for (const [log, status, code] of [
    [sample(1), 'PARTIAL', 2],
    ['Server exited', 'FAIL', 1],
    [full + '\n' + footer, 'PASS', 0],
  ]) {
    writeFileSync(file, log);
    const result = spawnSync(process.execPath, [cli, file], { encoding: 'utf8' });
    assert.equal(result.status, code, result.stderr);
    assert.equal(JSON.parse(result.stdout).status, status);
    assert.equal(readFileSync(file, 'utf8'), log);
  }

  writeFileSync(file, full + '\n' + footer);
  const eightHourOnly = spawnSync(process.execPath, [cli, file, '--required-seconds', '259200'], {
    encoding: 'utf8',
  });
  assert.equal(eightHourOnly.status, 2);
  assert.equal(JSON.parse(eightHourOnly.stdout).requiredMs, 259_200_000);
});
