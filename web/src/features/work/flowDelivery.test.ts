import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { expect, it } from 'vitest';
import type { MissionRun } from '../../types';
import { flowDelivery } from './flowDelivery';

const sha = 'a'.repeat(40);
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
  const steps = [step('/w/a', 'a.ts', sha), step('/w/a', 'b.ts', 'd'.repeat(40))];
  const found = flowDelivery(run({ workspace: '/p', package_runs: steps }), null, '/p');
  expect(found).toMatchObject({ folder: '/w/a', files: ['a.ts', 'b.ts'] });
  expect(found?.command).toContain(`${sha} -- 'a.ts' 'b.ts'`);
  const inProject = [step('/p', 'a.ts', sha)];
  expect(flowDelivery(run({ workspace: '/p', package_runs: inProject }), null, '/p')).toBeNull();
});

it('never puts an unexpected base in the command and says when the list is cut', () => {
  const files = Array.from({ length: 512 }, (_, i) => `f${i}.ts`);
  const ready = (base_revision: string, changed_files: string[]) =>
    flowDelivery(
      run({ integrated_workspace: '/w', delivery_integration: { base_revision, changed_files } }),
      null,
      '/p',
    );
  expect(ready('abc; touch /tmp/x #', ['a.ts'])?.command).toBe('');
  expect(ready(sha, ['a.ts'])?.incomplete).toBe(false);
  const large = ready(sha, files);
  expect(large?.incomplete).toBe(true);
  expect(large?.command).not.toContain('f1.ts');
});

it('does not take the files of several steps for a list that was cut', () => {
  const step = (name: string, count: number) => ({
    workspace: '/w/a',
    context_capsule: { head: sha },
    work_receipt: { changed_files: Array.from({ length: count }, (_, i) => `${name}${i}.ts`) },
  });
  const delivery = (...package_runs: object[]) =>
    flowDelivery(run({ workspace: '/p', package_runs }), null, '/p');
  expect(delivery(step('a', 200), step('b', 200))?.incomplete).toBe(false);
  expect(delivery(step('a', 1), step('b', 256))?.incomplete).toBe(true);
});

it.skipIf(process.platform === 'win32').each(['.', 'app'])(
  'brings only the listed files to a project in "%s" of its repository',
  (place) => {
    const root = mkdtempSync(path.join(tmpdir(), "entrega d'agua "));
    const repository = path.join(root, 'projeto');
    const folder = path.join(root, 'resultado');
    const git = (...args: string[]) =>
      execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...args], {
        encoding: 'utf8',
        stdio: ['ignore', 'pipe', 'ignore'],
      }).trim();
    try {
      git('init', '-q', repository);
      // Common settings that change the text of a diff.
      git('-C', repository, 'config', 'diff.noprefix', 'true');
      git('-C', repository, 'config', 'color.ui', 'always');
      git('-C', repository, 'config', 'diff.external', 'false');
      git('-C', repository, 'config', 'diff.context', '0');
      git('-C', repository, 'config', 'diff.submodule', 'log');
      git('-C', repository, 'config', 'apply.whitespace', 'error');
      mkdirSync(path.join(repository, 'app'));
      writeFileSync(path.join(repository, 'a.txt'), '1\n2\n3\nantes\n4\n5\n6\n');
      writeFileSync(path.join(repository, 'app/velho.txt'), 'sai\n');
      git('-C', repository, 'add', '-A');
      git('-C', repository, 'commit', '-qm', 'base');
      const base = git('-C', repository, 'rev-parse', 'HEAD');
      git('-C', repository, 'worktree', 'add', '-q', '--detach', folder);
      writeFileSync(path.join(folder, 'a.txt'), '1\n2\n3\ndepois \n4\n5\n6\n');
      writeFileSync(path.join(folder, 'app/novo [1].bin'), Buffer.from([0, 1, 2, 255]));
      writeFileSync(path.join(folder, 'NAO_LISTADO.txt'), 'sobra de uma verificacao\n');
      rmSync(path.join(folder, 'app/velho.txt'));
      const changed_files = ['a.txt', 'app/novo [1].bin', 'app/velho.txt', 'app/temporario.txt'];
      const delivery = flowDelivery(
        run({
          integrated_workspace: folder,
          delivery_integration: { base_revision: base, changed_files },
        }),
        null,
        path.join(repository, place),
      );
      execFileSync('sh', ['-c', delivery?.command || 'false'], { stdio: 'ignore' });
      expect(readFileSync(path.join(repository, 'a.txt'), 'utf8')).toBe(
        '1\n2\n3\ndepois \n4\n5\n6\n',
      );
      expect([...readFileSync(path.join(repository, 'app/novo [1].bin'))]).toEqual([0, 1, 2, 255]);
      expect(existsSync(path.join(repository, 'app/velho.txt'))).toBe(false);
      expect(existsSync(path.join(repository, 'NAO_LISTADO.txt'))).toBe(false);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  },
);
