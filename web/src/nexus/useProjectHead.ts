import { createContext, useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { GitBranchesResult } from '../types';
import { nexus } from './api';

type Observation = Pick<GitBranchesResult, 'project_id' | 'current_branch' | 'head_detached'>;

export const ProjectHeadContext = createContext<{ projectId: string; label: string } | null>(null);

// The shell owns the only periodic observer, including when the taskbar is hidden.
export function useProjectHead(projectId: string) {
  const { t } = useTranslation();
  const [head, setHead] = useState<Observation | null>(null);
  const sequence = useRef(0);
  const pending = useRef(false);

  const invalidate = useCallback(() => {
    sequence.current++;
    pending.current = false;
  }, []);

  const read = useCallback(
    async (summary = false) => {
      const request = ++sequence.current;
      pending.current = true;
      try {
        const result = await nexus.getProjectBranches(projectId, { summary });
        if (request !== sequence.current) return null;
        if (result.project_id !== projectId) {
          setHead(null);
          return null;
        }
        const { project_id, current_branch, head_detached } = result;
        setHead({ project_id, current_branch, head_detached });
        return result;
      } catch (error) {
        if (request !== sequence.current) return null;
        setHead(null);
        if (!summary) throw error;
        return null;
      } finally {
        if (request === sequence.current) pending.current = false;
      }
    },
    [projectId],
  );

  const onCheckout = useCallback(
    (branch: string) => {
      // A read started before checkout must never undo the confirmed result.
      invalidate();
      setHead({ project_id: projectId, current_branch: branch });
    },
    [projectId, invalidate],
  );

  useEffect(() => {
    setHead(null);
    if (!projectId) return;
    const refresh = () => {
      if (!document.hidden && !pending.current) void read(true);
    };
    refresh();
    const timer = window.setInterval(refresh, 30_000);
    window.addEventListener('focus', refresh);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      invalidate();
      window.clearInterval(timer);
      window.removeEventListener('focus', refresh);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [projectId, read, invalidate]);

  const current = head?.project_id === projectId ? head : null;
  const branch = current?.current_branch || '';
  const label = !branch
    ? t('git.branchUnknown')
    : current?.head_detached
      ? `${t('git.detachedHead')} · ${branch}`
      : branch;
  return { projectId, label, branch: current?.head_detached ? '' : branch, read, onCheckout };
}

export type ProjectHead = ReturnType<typeof useProjectHead>;
