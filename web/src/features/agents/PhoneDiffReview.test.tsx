// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import type { GitDiffResult, Project } from '../../types';
import { PhoneDiffReview } from './PhoneDiffReview';

let check: () => Promise<boolean>;
const askInstances = vi.hoisted(() => ({ count: 0 }));
let committed: () => Promise<void>;
vi.mock('../../nexus/api', () => ({
  nexus: { getProjectBranches: vi.fn(), listAgents: vi.fn(), getProjectGitDiff: vi.fn() },
}));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => 'controller' }));
vi.mock('./review/ReviewSecondOpinion', () => ({
  ReviewSecondOpinion: ({ worktree }: { worktree: string }) => (
    <span data-second-opinion={worktree} />
  ),
}));
vi.mock('./PhoneDiffCommit', () => ({
  PhoneDiffCommit: ({ onChanged }: { onChanged: () => Promise<void> }) => {
    committed = onChanged;
    return <span data-commit />;
  },
}));
vi.mock('./PhoneDiffAsk', async () => {
  const ReactModule = await import('react');
  return {
    PhoneDiffAsk: ({
      stillCurrent,
      file,
    }: {
      stillCurrent: () => Promise<boolean>;
      file?: string;
    }) => {
      const instance = ReactModule.useRef(0);
      if (instance.current === 0) instance.current = ++askInstances.count;
      check = stillCurrent;
      return <span data-ask-instance={instance.current} data-file={file ?? ''} />;
    },
  };
});

const diffOf = (path: string, patch = path) =>
  ({
    files: [
      { path, additions: 1, deletions: 0 },
      { path: 'other.ts', additions: 1, deletions: 0 },
    ],
    file_patches: [
      { path, patch },
      { path: 'other.ts', patch: 'other' },
    ],
  }) as unknown as GitDiffResult;

let host: HTMLDivElement;
let root: Root;

beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  vi.clearAllMocks();
  vi.mocked(nexus.getProjectBranches).mockResolvedValue({
    worktrees: [
      { path: '/repo', branch: 'main' },
      { path: '/repo-b', branch: 'b' },
    ],
  } as never);
  vi.mocked(nexus.listAgents).mockResolvedValue([] as never);
  vi.mocked(nexus.getProjectGitDiff).mockResolvedValueOnce(diffOf('primary.ts'));
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  await act(async () =>
    root.render(
      <PhoneDiffReview
        project={{ id: 'p', name: 'P', canonical_path: '/repo' } as Project}
        onClose={() => undefined}
      />,
    ),
  );
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
});

it('shows the newer diff when the one being read is outdated', async () => {
  vi.mocked(nexus.getProjectGitDiff).mockResolvedValue(diffOf('primary.ts', 'edited'));
  let current = true;
  await act(async () => {
    current = await check();
  });
  expect(current).toBe(false);
  expect(document.body.textContent).toContain('O diff mudou desde que você abriu');
  await act(async () => {
    current = await check();
  });
  expect(current).toBe(true);
});

it('restarts the adjustment request state when the reviewed file changes', async () => {
  const first = document.querySelector('[data-ask-instance]')?.getAttribute('data-ask-instance');
  const other = [...document.querySelectorAll<HTMLButtonElement>('li button')].find((button) =>
    button.textContent?.includes('other.ts'),
  );
  expect(other).toBeTruthy();
  await act(async () => other?.click());
  const current = document.querySelector('[data-ask-instance]');
  expect(current?.getAttribute('data-file')).toBe('other.ts');
  expect(current?.getAttribute('data-ask-instance')).not.toBe(first);
});

it('never shows the diff of a folder that was left during the check', async () => {
  let answer: (diff: GitDiffResult) => void = () => undefined;
  vi.mocked(nexus.getProjectGitDiff)
    .mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)))
    .mockResolvedValueOnce(diffOf('other.ts'));
  const checking = check();
  const folder = document.querySelector('select') as HTMLSelectElement;
  await act(async () => {
    folder.value = '/repo-b';
    folder.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(document.body.textContent).toContain('other.ts');
  let current = true;
  await act(async () => {
    answer(diffOf('primary.ts', 'edited'));
    current = await checking;
  });
  expect(current).toBe(false);
  expect(document.body.textContent).toContain('other.ts');
  expect(document.body.textContent).not.toContain('primary.ts');
});

it.each([
  { status: 'passed', command: 'go test ./...', passed_count: 2, failed_count: 0 },
  { status: 'failed', command: 'npm test', passed_count: 1, failed_count: 1 },
  { status: 'pending' },
  { status: 'stale', commit_sha: 'abcdef1234567890' },
  { status: 'missing' },
] as const)('renders distinct verification alert for status=%s', async (verification) => {
  vi.mocked(nexus.getProjectGitDiff).mockResolvedValueOnce({
    ...diffOf('primary.ts'),
    verification,
  } as unknown as GitDiffResult);
  await act(async () =>
    root.render(
      <PhoneDiffReview
        key={`verify-${verification.status}`}
        project={{ id: 'p', name: 'P', canonical_path: '/repo' } as Project}
        onClose={() => undefined}
      />,
    ),
  );
  const banner = document.querySelector(`[data-verification-status="${verification.status}"]`);
  expect(banner).not.toBeNull();
  expect(banner?.querySelector('[role="alert"], [role="status"]')).not.toBeNull();
  if (verification.status === 'stale') {
    expect(banner?.textContent).toContain('abcdef1');
  }
  if (verification.status === 'passed' || verification.status === 'failed') {
    expect(banner?.textContent).toContain(verification.command);
  }
});

it('keeps the commit hidden until the phone review is released for changes', async () => {
  expect(document.querySelector('[data-commit]')).toBeNull();
  const release = [...document.querySelectorAll('button')].find((item) =>
    item.textContent?.includes('Liberar alterações'),
  );
  expect(release).toBeDefined();
  await act(async () => release!.click());
  expect(document.querySelector('[data-commit]')).not.toBeNull();
});

it('reloads the folder on screen, locked, after a commit started in another one', async () => {
  vi.mocked(nexus.getProjectGitDiff).mockResolvedValue(diffOf('primary.ts'));
  const unlock = [...document.querySelectorAll('button')].find((button) =>
    button.textContent?.includes('Liberar alterações'),
  )!;
  await act(async () => unlock.click());
  const lateCommit = committed;
  const folder = document.querySelector('select') as HTMLSelectElement;
  await act(async () => {
    folder.value = '/repo-b';
    folder.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(document.querySelector('[data-commit]')).toBeNull();
  await act(async () => lateCommit());
  expect(vi.mocked(nexus.getProjectGitDiff).mock.lastCall?.[1]).toBe('/repo-b');
});

it('offers a second opinion on the phone too, and keeps it while a file is read', async () => {
  const opinion = () => document.body.querySelector('[data-second-opinion]');
  expect(opinion()).not.toBeNull();
  expect(opinion()!.closest('[hidden]')).toBeNull();
  const first = opinion();
  await act(async () => document.body.querySelector<HTMLButtonElement>('li button')!.click());
  // Still mounted, so a consultation under way is not lost.
  expect(opinion()).toBe(first);
  expect(opinion()!.closest('[hidden]')).not.toBeNull();
});
