import { beforeEach, describe, expect, it, vi } from 'vitest';
import { nexus } from '../../nexus/api';
import type { Project } from '../../types';
import { readProjectGit } from './useProjectsGit';

vi.mock('../../nexus/api', () => ({ nexus: { getProjectBranches: vi.fn(), inspectFS: vi.fn() } }));

const project = { id: 'a', canonical_path: '/w/a' } as Project;
const folder = (over: object) =>
  vi.mocked(nexus.inspectFS).mockResolvedValue({ exists: true, is_git: true, ...over } as never);

describe('reading the folder of a project', () => {
  beforeEach(() => {
    vi.mocked(nexus.getProjectBranches).mockRejectedValue(new Error('git status unavailable'));
  });

  it('keeps the branch that is checked out, not the preferred one', async () => {
    vi.mocked(nexus.getProjectBranches).mockResolvedValue({
      current_branch: 'fix/a',
      default_branch: 'main',
      modified_count: 3,
      worktrees: null,
    } as never);
    expect(await readProjectGit(project)).toEqual({
      kind: 'ready',
      branch: 'fix/a',
      detached: false,
      changes: 3,
      worktrees: [],
    });
  });

  it('tells a missing folder from one without Git and from a failed read', async () => {
    folder({ exists: false });
    expect(await readProjectGit(project)).toEqual({ kind: 'missing' });
    folder({ is_git: false });
    expect(await readProjectGit(project)).toEqual({ kind: 'noGit' });
    folder({});
    expect(await readProjectGit(project)).toEqual({ kind: 'unread' });
    // A remote session may not inspect folders: nothing is concluded from that.
    vi.mocked(nexus.inspectFS).mockRejectedValue(new Error('403'));
    expect(await readProjectGit(project)).toEqual({ kind: 'unread' });
  });
});
