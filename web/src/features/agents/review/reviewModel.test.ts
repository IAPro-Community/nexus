import { describe, expect, it } from 'vitest';
import type { GitDiffCheck, GitDiffVerification, RuntimeSession } from '../../../types';
import {
  checksCount,
  checkState,
  lastAgentInFolder,
  orderedChecks,
  stagedPaths,
  unstagedPaths,
} from './reviewModel';

const check = (command: string, passed: boolean, skipped = false): GitDiffCheck => ({
  command,
  passed,
  skipped,
  exit_code: passed ? 0 : 1,
});
const verification = (results: GitDiffCheck[] | null): GitDiffVerification => ({
  status: 'failed',
  results,
});

describe('review model', () => {
  it('never counts a skipped command as a pass', () => {
    expect(checkState(check('a', true, true))).toBe('skipped');
    expect(checksCount(verification([check('a', true, true), check('b', true)]))).toBe('1/2');
  });

  it('puts failures first and keeps the recorded order inside each group', () => {
    const checks = [check('ok1', true), check('bad', false), check('ok2', true)];
    expect(orderedChecks(verification(checks)).map((item) => item.command)).toEqual([
      'bad',
      'ok1',
      'ok2',
    ]);
  });

  it('shows no count when nothing ran, even if the API sends null', () => {
    expect(checksCount(verification(null))).toBe('');
    expect(checksCount(undefined)).toBe('');
  });

  it('separates staged, partly staged and untracked files', () => {
    const file = (path: string, index_status: string, worktree_status: string) => ({
      path,
      status: 'modified',
      additions: 1,
      deletions: 0,
      index_status,
      worktree_status,
    });
    const files = [file('a', 'M', ' '), file('b', 'M', 'M'), file('c', '?', '?')];
    expect(stagedPaths(files)).toEqual(['a', 'b']);
    expect(unstagedPaths(files)).toEqual(['b', 'c']);
  });
});

describe('lastAgentInFolder', () => {
  const ran = (agent_id: string | undefined, workspace: string, started_at: string) =>
    ({ agent_id, workspace, started_at }) as RuntimeSession;

  it('takes the agent that ran last in exactly that folder', () => {
    const runtimes = [
      ran('old', '/repo', '2026-01-01T00:00:00Z'),
      ran('new', '/repo', '2026-02-01T00:00:00Z'),
      ran('other', '/repo/.worktrees/x', '2026-03-01T00:00:00Z'),
      ran(undefined, '/repo', '2026-04-01T00:00:00Z'),
    ];
    expect(lastAgentInFolder(runtimes, '/repo')).toBe('new');
    expect(lastAgentInFolder(runtimes, '/elsewhere')).toBeUndefined();
  });
});
