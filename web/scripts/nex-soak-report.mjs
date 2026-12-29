#!/usr/bin/env node
// node web/scripts/nex-soak-report.mjs /path/to/hud.log
// Exit 0 for a completed 8h soak, 2 for partial coverage, 1 for invalid evidence.
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const requiredMs = 8 * 60 * 60 * 1000;
// The runner samples every minute plus a UI cycle. Allow one extra minute
// for contention, including for the first cycle. The final delay may be shorter.
const gapLimitMs = 120_000;

function distribution(values) {
  if (!values.length) return null;
  const sorted = [...values].sort((a, b) => a - b);
  return {
    first: values[0],
    last: values.at(-1),
    min: sorted[0],
    p95: sorted[Math.ceil(values.length * 0.95) - 1],
    max: sorted.at(-1),
  };
}

function validSample(row) {
  if (
    typeof row?.utc !== 'string' ||
    !Number.isFinite(Date.parse(row.utc)) ||
    new Date(row.utc).toISOString() !== row.utc
  )
    return false;
  const positive = [row.cycle, row.elapsedMs, row.Nodes, row.JSHeapUsedSize];
  return (
    positive.every((value) => Number.isSafeInteger(value) && value > 0) &&
    Number.isSafeInteger(row.paintMs) &&
    row.paintMs >= 0 &&
    Number.isFinite(row.TaskDuration) &&
    row.TaskDuration >= 0
  );
}

// TaskDuration is a cumulative CDP counter in seconds. The first reading also
// includes page startup. Use deltas and weight by elapsed time, not sample count.
function taskOccupancy(rows) {
  if (rows.length < 2) return null;
  const first = rows[0];
  const last = rows.at(-1);
  const seconds = last.TaskDuration - first.TaskDuration;
  const observedMs = last.elapsedMs - first.elapsedMs;
  return {
    observedMs,
    seconds: Number(seconds.toFixed(6)),
    occupiedPercent: Number(((seconds * 100_000) / observedMs).toFixed(3)),
  };
}

export function summarizeNexSoak(log) {
  const rows = [];
  const issues = [];
  let footer = null;
  let maxGapMs = 0;
  let maxWallGapMs = 0;
  const lines = log.split(/\r?\n/);
  for (const [index, line] of lines.entries()) {
    if (!line.trim()) continue;
    if (footer) {
      issues.push('Unexpected data after the completion marker');
      break;
    }
    const match = /^PASS (\d+) seconds (\d+) cycles$/.exec(line);
    if (match) {
      footer = { seconds: Number(match[1]), cycles: Number(match[2]) };
      continue;
    }
    let row;
    try {
      row = JSON.parse(line);
    } catch {
      // A read-only snapshot of a running log can end midway through a write.
      if (index === lines.length - 1 && (line.startsWith('{') || line.startsWith('PASS '))) break;
    }
    if (!validSample(row)) {
      issues.push('Invalid sample at line ' + (index + 1));
      break;
    }
    const previous = rows.at(-1);
    const gap = row.elapsedMs - (previous?.elapsedMs ?? 0);
    const wallGap = previous ? Date.parse(row.utc) - Date.parse(previous.utc) : gap;
    maxGapMs = Math.max(maxGapMs, gap);
    maxWallGapMs = Math.max(maxWallGapMs, wallGap);
    if (row.cycle !== rows.length + 1) {
      issues.push('Missing or repeated cycle at line ' + (index + 1));
      break;
    }
    if (
      gap <= 0 ||
      wallGap <= 0 ||
      gap > gapLimitMs ||
      wallGap > gapLimitMs ||
      row.paintMs > gap + 1 ||
      row.TaskDuration < (previous?.TaskDuration ?? 0)
    ) {
      issues.push('Invalid timing or counter at cycle ' + row.cycle);
      break;
    }
    rows.push(row);
  }
  const elapsedMs = rows.at(-1)?.elapsedMs ?? 0;
  // Compare clocks over the whole run too. Small drifts in each consecutive
  // pair could otherwise conceal an hour of missing wall-clock evidence.
  const clockDriftMs = rows.length
    ? Date.parse(rows.at(-1).utc) - Date.parse(rows[0].utc) - (elapsedMs - rows[0].elapsedMs)
    : null;
  if (clockDriftMs !== null && Math.abs(clockDriftMs) > gapLimitMs) {
    issues.push('Wall clock and elapsed time diverged');
  }
  if (footer) {
    if (!rows.length || footer.cycles !== rows.length) issues.push('Final cycle count mismatch');
    if (
      footer.seconds < 10 ||
      footer.seconds > 86_400 ||
      elapsedMs < footer.seconds * 1000 ||
      (rows.at(-2)?.elapsedMs ?? 0) >= footer.seconds * 1000
    ) {
      issues.push('Final duration mismatch');
    }
  }
  const complete =
    footer !== null && footer.seconds * 1000 >= requiredMs && elapsedMs >= requiredMs;
  return {
    status: issues.length ? 'FAIL' : complete ? 'PASS' : 'PARTIAL',
    issues,
    requiredMs,
    elapsedMs,
    cycles: rows.length,
    footer,
    firstSampleUtc: rows[0]?.utc ?? null,
    lastSampleUtc: rows.at(-1)?.utc ?? null,
    gapLimitMs,
    maxGapMs,
    maxWallGapMs,
    clockDriftMs,
    paintMs: distribution(rows.map((row) => row.paintMs)),
    heapBytes: distribution(rows.map((row) => row.JSHeapUsedSize)),
    nodes: distribution(rows.map((row) => row.Nodes)),
    taskDuration: taskOccupancy(rows),
  };
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  try {
    if (process.argv.length !== 3) throw new Error('Expected a single HUD soak log path');
    const report = summarizeNexSoak(readFileSync(process.argv[2], 'utf8'));
    console.log(JSON.stringify(report, null, 2));
    process.exitCode = { PASS: 0, PARTIAL: 2, FAIL: 1 }[report.status];
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
