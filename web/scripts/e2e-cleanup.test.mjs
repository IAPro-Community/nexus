import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chmodSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { cleanupIsolatedHosts } from './e2e-cleanup.mjs';

// A stand-in for the nexus binary: it writes down what it was asked to do.
const withFakeNexus = (run) => {
  const dir = mkdtempSync(path.join(tmpdir(), 'nexus-cleanup-'));
  const log = path.join(dir, 'calls');
  const binary = path.join(dir, 'nexus');
  writeFileSync(
    binary,
    `#!/bin/sh
echo "$*" >> "${log}"
if [ "$2" = list ]; then echo '[{"runtime_id":"shell-A"},{"runtime_id":"shell-B"}]'; fi
`,
  );
  chmodSync(binary, 0o755);
  writeFileSync(log, '');
  try {
    run(binary, dir, () => readFileSync(log, 'utf8').trim().split('\n').filter(Boolean));
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
};

const skip = process.platform === 'win32';

test('stops every runtime of a throwaway data folder', { skip }, () => {
  withFakeNexus((binary, dir, calls) => {
    cleanupIsolatedHosts({ ...process.env, NEXUS_DATA_DIR: path.join(dir, 'data') }, binary);
    assert.deepEqual(calls(), [
      'control list --json',
      'control stop shell-A',
      'control stop shell-B',
      'control cleanup',
    ]);
  });
});

test("never stops anything in a person's own data folder", { skip }, () => {
  withFakeNexus((binary, _dir, calls) => {
    cleanupIsolatedHosts(
      { PATH: process.env.PATH, NEXUS_DATA_DIR: '/home/someone/.nexus' },
      binary,
    );
    cleanupIsolatedHosts({ PATH: process.env.PATH }, binary);
    assert.deepEqual(calls(), ['control cleanup', 'control cleanup']);
  });
});
