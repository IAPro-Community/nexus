import type { GitDiffResult } from '../../types';

export function buildDiffCommentPrompt(
  diff: Pick<GitDiffResult, 'branch' | 'dir'>,
  comment: string,
  selectedFile?: string,
): string {
  const parts = [`[Git Diff Review · ${diff.branch || 'HEAD'}]`, `Workspace: ${diff.dir}`];
  if (selectedFile) {
    parts.push(`File: ${selectedFile}`);
  }
  parts.push('', comment.trim());
  return parts.join('\n');
}
