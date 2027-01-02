import { asArray } from '../../../lib/safeArray';
import type {
  GitDiffCheck,
  GitDiffFile,
  GitDiffVerification,
  RuntimeSession,
} from '../../../types';

export type CheckState = 'passed' | 'failed' | 'skipped';

/** A skipped command proved nothing, so it is neither a pass nor a failure. */
export function checkState(check: GitDiffCheck): CheckState {
  if (check.skipped) return 'skipped';
  return check.passed ? 'passed' : 'failed';
}

const ORDER: Record<CheckState, number> = { failed: 0, skipped: 1, passed: 2 };

/** What needs attention first; the recorded order inside each group. */
export function orderedChecks(verification?: GitDiffVerification): GitDiffCheck[] {
  return [...asArray<GitDiffCheck>(verification?.results)].sort(
    (a, b) => ORDER[checkState(a)] - ORDER[checkState(b)],
  );
}

/** "2/3" for the tab, or "" when nothing was recorded. */
export function checksCount(verification?: GitDiffVerification): string {
  const checks = asArray<GitDiffCheck>(verification?.results);
  if (checks.length === 0) return '';
  return `${checks.filter((check) => checkState(check) === 'passed').length}/${checks.length}`;
}

export const isUntracked = (file: GitDiffFile) => file.index_status === '?';
export const isStaged = (file: GitDiffFile) =>
  Boolean(file.index_status?.trim()) && !isUntracked(file);
export const stagedPaths = (files: GitDiffFile[]) =>
  files.filter(isStaged).map((file) => file.path);
export const unstagedPaths = (files: GitDiffFile[]) =>
  files
    .filter((file) => Boolean(file.worktree_status?.trim()) || isUntracked(file))
    .map((file) => file.path);

/** The agent that ran last in this folder: the best evidence of who made the change. */
export function lastAgentInFolder(runtimes: RuntimeSession[], folder: string): string | undefined {
  const seen = (item: RuntimeSession) => Date.parse(item.updated_at || item.started_at) || 0;
  return runtimes
    .filter((item) => item.agent_id && item.workspace === folder)
    .sort((a, b) => seen(b) - seen(a))[0]?.agent_id;
}
