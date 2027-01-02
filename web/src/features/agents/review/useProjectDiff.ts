import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import type { GitDiffResult, GitDiffScope, GitWorktree } from '../../../types';

export type IndexAction = 'stage' | 'unstage' | 'commit';

const text = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

/** The changes of one folder of a project, and the only actions that alter its index. */
export function useProjectDiff(projectId: string, worktree: string, scope: GitDiffScope) {
  const { t } = useTranslation();
  const [diff, setDiff] = useState<GitDiffResult | null>(null);
  const [worktrees, setWorktrees] = useState<GitWorktree[]>([]);
  const [loading, setLoading] = useState(false);
  const [indexBusy, setIndexBusy] = useState<IndexAction | ''>('');
  const [error, setError] = useState('');
  const request = useRef(0);

  const reload = useCallback(async () => {
    const id = ++request.current;
    setLoading(true);
    setError('');
    try {
      const [nextDiff, branches] = await Promise.all([
        nexus.getProjectGitDiff(projectId, worktree || undefined, scope),
        nexus.getProjectBranches(projectId),
      ]);
      if (id !== request.current) return;
      setDiff(nextDiff);
      setWorktrees(asArray<GitWorktree>(branches.worktrees));
    } catch (reason) {
      if (id !== request.current) return;
      // Changes that could not be read again are not shown as current.
      setDiff(null);
      setError(text(reason));
    } finally {
      if (id === request.current) setLoading(false);
    }
  }, [projectId, scope, worktree]);

  // An action can finish after the folder or the scope changed. What happens
  // next always concerns what is on screen now, never what was there before.
  const current = useRef(reload);
  useEffect(() => {
    current.current = reload;
  }, [reload]);

  useEffect(() => {
    setDiff(null);
    void reload();
    return () => {
      request.current += 1;
    };
  }, [reload]);

  /**
   * Every outcome reloads the diff: the screen never assumes that Git changed
   * beyond what the server confirms. Returns whether the action was accepted.
   */
  const runIndex = async (action: IndexAction, paths?: string[], message?: string) => {
    setIndexBusy(action);
    setError('');
    try {
      await nexus.gitIndex(
        projectId,
        action,
        paths,
        message,
        worktree || undefined,
        action === 'commit' && diff?.index_head && diff.index_fingerprint
          ? { head: diff.index_head, fingerprint: diff.index_fingerprint }
          : undefined,
      );
      toast.success(t(`agents.diffDialog.${action === 'commit' ? 'commit' : `${action}d`}Done`));
      await current.current();
      return true;
    } catch (reason) {
      if (current.current === reload) setError(text(reason));
      return false;
    } finally {
      setIndexBusy('');
    }
  };

  return { diff, worktrees, loading, indexBusy, error, reload, runIndex };
}

export type ProjectDiff = ReturnType<typeof useProjectDiff>;
