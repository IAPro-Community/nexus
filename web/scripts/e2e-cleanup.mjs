// Stops what an end-to-end run leaves behind. It has no dependencies, so its
// test runs without installing anything.
import { spawnSync } from 'node:child_process';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const defaultRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

/** Folders that only tests write to. Anything else may be a person's own Nexus. */
const isThrowaway = (dir, repoRoot) =>
  Boolean(dir) &&
  [tmpdir(), path.join(repoRoot, '.tempmediaStorage')].some((parent) =>
    path.resolve(dir).startsWith(path.resolve(parent) + path.sep),
  );

export function cleanupIsolatedHosts(env, binary, repoRoot = defaultRoot) {
  if (!env) return;
  const run = (args) =>
    spawnSync(binary, ['control', ...args], {
      cwd: repoRoot,
      env,
      timeout: 4000,
      encoding: 'utf8',
    });
  try {
    // Terminals outlive the web server by design, and `cleanup` only removes
    // what is already dead: a throwaway folder has to be stopped one by one.
    if (isThrowaway(env.NEXUS_DATA_DIR, repoRoot)) {
      for (const runtime of JSON.parse(run(['list', '--json']).stdout || '[]') ?? []) {
        run(['stop', runtime.runtime_id]);
      }
    }
    run(['cleanup']);
  } catch (_) {
    /* best-effort isolated host cleanup */
  }
}
