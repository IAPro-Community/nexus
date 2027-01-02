import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JOURNEYS, shardOf } from './e2e-journeys.mjs';
import { fixtureShell } from './e2e-platform.mjs';

const folder = path.dirname(fileURLToPath(import.meta.url));

test('every journey in the list has its script', () => {
  for (const name of JOURNEYS) {
    assert.ok(existsSync(path.join(folder, `e2e-${name}.mjs`)), name);
  }
});

test('the parts together run each journey once', () => {
  const both = [...shardOf(JOURNEYS, '1/2'), ...shardOf(JOURNEYS, '2/2')];
  assert.deepEqual(both.sort(), [...JOURNEYS].sort());
  assert.throws(() => shardOf(JOURNEYS, '3/2'));
});

test('a fixture keeps the shell a script chose and replaces the person own', () => {
  assert.equal(fixtureShell('/tmp/agent-shell', '/usr/bin/zsh'), '/tmp/agent-shell');
  assert.equal(fixtureShell('/usr/bin/zsh', '/usr/bin/zsh'), '/bin/bash');
  assert.equal(fixtureShell(undefined, '/usr/bin/zsh'), '/bin/bash');
});
