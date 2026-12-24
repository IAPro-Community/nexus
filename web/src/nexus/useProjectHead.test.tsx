// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { nexus } from './api';
import { type ProjectHead, useProjectHead } from './useProjectHead';
import type { GitBranchesResult } from '../types';

vi.mock('./api', () => ({ nexus: { getProjectBranches: vi.fn() } }));
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (key: string) => key }) }));

function observation(
  project_id: string,
  current_branch: string,
  head_detached = false,
): GitBranchesResult {
  return {
    project_id,
    current_branch,
    head_detached,
    default_branch: 'main',
    canonical_path: '/fixture',
    branches: [],
    remote_branches: [],
    is_clean: true,
    modified_count: 0,
  };
}

describe('project HEAD observation', () => {
  let root: ReturnType<typeof createRoot>;
  let head: ProjectHead;
  const get = vi.mocked(nexus.getProjectBranches);

  function Probe({ id }: { id: string }) {
    head = useProjectHead(id);
    return null;
  }
  const render = (id: string) => act(async () => root.render(<Probe id={id} />));

  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.useFakeTimers();
    get.mockReset();
    root = createRoot(document.createElement('div'));
  });
  afterEach(() => {
    act(() => root.unmount());
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('isolates projects and ignores a late response even after switching back', async () => {
    const old = Promise.withResolvers<GitBranchesResult>();
    get
      .mockReturnValueOnce(old.promise)
      .mockResolvedValueOnce(observation('b', 'fix/b'))
      .mockResolvedValueOnce(observation('a', 'release/a'));
    await render('a');
    expect(head.label).toBe('git.branchUnknown');
    await render('b');
    expect(head.label).toBe('fix/b');
    await render('a');
    await act(async () => old.resolve(observation('a', 'obsolete')));
    expect(head.label).toBe('release/a');
  });

  it('coalesces focus and polling, and prioritizes checkout over older requests', async () => {
    const pending = Promise.withResolvers<GitBranchesResult>();
    get.mockReturnValueOnce(pending.promise);
    await render('test');
    await act(async () => {
      window.dispatchEvent(new Event('focus'));
      vi.advanceTimersByTime(30_000);
    });
    expect(get).toHaveBeenCalledTimes(1);
    expect(get).toHaveBeenCalledWith('test', { summary: true });
    act(() => head.onCheckout('feature'));
    await act(async () => pending.reject(new Error('late failure')));
    expect(head.label).toBe('feature');
  });

  it('distinguishes a detached HEAD from a branch named like a short SHA and handles unavailable HEAD', async () => {
    get
      .mockResolvedValueOnce(observation('x', 'abc1234'))
      .mockResolvedValueOnce(observation('x', 'abc1234', true))
      .mockResolvedValueOnce(observation('x', ''))
      .mockRejectedValueOnce(new Error('offline'));
    await render('x');
    expect(head.branch).toBe('abc1234');
    await act(async () => {
      await head.read();
    });
    expect(head.label).toBe('git.detachedHead · abc1234');
    expect(head.branch).toBe('');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(30_000);
    });
    expect(head.label).toBe('git.branchUnknown');
    act(() => head.onCheckout('feature'));
    await act(async () => {
      window.dispatchEvent(new Event('focus'));
    });
    expect(head.label).toBe('git.branchUnknown');
  });
});
