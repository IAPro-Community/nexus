#!/usr/bin/env node
// Runs the browser journeys that use the application the way a person does.
// The list lives here so that CI and a developer run the same ones.
// Usage: node scripts/e2e-journeys.mjs [--shard 1/2]
//
// Left out on purpose: e2e-remote-access opens a public tunnel, so it is run by
// hand; the Nex scripts belong to its own acceptance.
import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
// Screenshots of a run go here, never over the ones kept in the repository.
const artifacts = path.resolve(webDir, '..', '.tempmediaStorage', 'journeys');

export const JOURNEYS = [
  'notice-answer',
  'remote-recovery',
  'mission-attention',
  'attention-radar-focus',
  'attention-radar-process-api-focus',
  'composer-workspace',
  'smart-layouts',
  'stale-chunk-recovery',
  'workspace-auto-restore',
  'design-review',
  'browser-design-inspect',
  'maestro-review',
  'local-first',
  'extensions',
  'fsbrowse-picker',
  'resets',
  'work-journeys',
  'accessibility',
  'first-run-import',
  'onboarding-accounts',
  'agent-groups-live-session',
];

// Every theme takes over 20 minutes; these four had the findings or are the
// defaults. `node scripts/e2e-accessibility.mjs` sweeps them all.
const ENVIRONMENT = {
  accessibility: { NEXUS_A11Y_THEMES: 'nexus-dark,nexus-light,nord,solarized-light' },
};

/** Every n-th journey, so that the parts take a similar time. */
export function shardOf(journeys, shard) {
  const [part, total] = shard.split('/').map(Number);
  if (!(Number.isInteger(part) && Number.isInteger(total) && part >= 1 && part <= total)) {
    throw new Error(`--shard takes "part/total", got ${shard}`);
  }
  return journeys.filter((_, index) => index % total === part - 1);
}

function main() {
  const at = process.argv.indexOf('--shard');
  const chosen = at < 0 ? JOURNEYS : shardOf(JOURNEYS, process.argv[at + 1] ?? '');
  const failed = [];
  for (const name of chosen) {
    console.log(`\n=== ${name}`);
    const started = Date.now();
    const result = spawnSync('node', [path.join('scripts', `e2e-${name}.mjs`)], {
      cwd: webDir,
      stdio: 'inherit',
      env: {
        ...process.env,
        ...ENVIRONMENT[name],
        NEXUS_E2E_ARTIFACTS_DIR: path.join(artifacts, name),
      },
      timeout: 10 * 60 * 1000,
    });
    const seconds = Math.round((Date.now() - started) / 1000);
    console.log(`--- ${name}: ${result.status === 0 ? 'PASS' : 'FAIL'} (${seconds}s)`);
    if (result.status !== 0) failed.push(name);
  }
  console.log(`\n${chosen.length - failed.length} of ${chosen.length} journeys passed`);
  if (failed.length) {
    console.log(`failed: ${failed.join(', ')}`);
    process.exitCode = 1;
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main();
