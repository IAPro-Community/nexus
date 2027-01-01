import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { expect, it } from 'vitest';
import type { MissionRun } from '../../types';
import { flowDelivery } from './flowDelivery';

const run = (extra: object) => ({ state: 'COMPLETED_VERIFIED', ...extra }) as unknown as MissionRun;

it('shows nothing while there is no verified code to apply', () => {
  const ready = {
    integrated_workspace: '/w',
    delivery_integration: { base_revision: 'a', changed_files: ['x'] },
  };
  expect(flowDelivery(run({ ...ready, state: 'FAILED' }), null, '/p')).toBeNull();
  expect(flowDelivery(run({ integrated_workspace: '/w' }), null, '/p')).toBeNull();
  expect(flowDelivery(run(ready), null, 'C:\\p')?.command).toBe('');
});

it('uses the folder of the step when there was nothing to bring together', () => {
  const step = (workspace: string, file: string, head: string) => ({
    workspace,
    context_capsule: { head },
    work_receipt: { changed_files: [file] },
  });
  const steps = [step('/w/a', 'a.ts', 'abc'), step('/w/a', 'b.ts', 'def')];
  const found = flowDelivery(run({ workspace: '/p', package_runs: steps }), null, '/p');
  expect(found).toMatchObject({ folder: '/w/a', files: ['a.ts', 'b.ts'] });
  expect(found?.command).toContain(' --binary abc ');
  const inProject = [step('/p', 'a.ts', 'abc')];
  expect(flowDelivery(run({ workspace: '/p', package_runs: inProject }), null, '/p')).toBeNull();
});

it.skipIf(process.platform === 'win32')('gives a command that brings new and changed files', () => {
  const root = mkdtempSync(path.join(tmpdir(), "entrega d'agua "));
  const project = path.join(root, 'projeto');
  const folder = path.join(root, 'resultado');
  const git = (...args: string[]) =>
    execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...args], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim();
  try {
    git('init', '-q', project);
    writeFileSync(path.join(project, 'a.txt'), 'antes\n');
    git('-C', project, 'add', '-A');
    git('-C', project, 'commit', '-qm', 'base');
    const base = git('-C', project, 'rev-parse', 'HEAD');
    git('-C', project, 'worktree', 'add', '-q', '--detach', folder);
    writeFileSync(path.join(folder, 'a.txt'), 'depois\n');
    writeFileSync(path.join(folder, 'novo.bin'), Buffer.from([0, 1, 2, 255]));
    const delivery = flowDelivery(
      run({
        integrated_workspace: folder,
        delivery_integration: { base_revision: base, changed_files: ['a.txt', 'novo.bin'] },
      }),
      null,
      project,
    );
    execFileSync('sh', ['-c', delivery?.command || 'false'], { stdio: 'ignore' });
    expect(readFileSync(path.join(project, 'a.txt'), 'utf8')).toBe('depois\n');
    expect([...readFileSync(path.join(project, 'novo.bin'))]).toEqual([0, 1, 2, 255]);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});
