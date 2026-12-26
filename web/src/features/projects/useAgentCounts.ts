import { useEffect, useState } from 'react';
import { nexus } from '../../nexus/api';
import { summariesByProjectId } from './useProjectRailOutline';

/** Agents registered in each project; null while unknown or when the read failed. */
export function useAgentCounts(revision: number): ReadonlyMap<string, number> | null {
  const [counts, setCounts] = useState<ReadonlyMap<string, number> | null>(null);
  useEffect(() => {
    let active = true;
    nexus.listProjectSummaries().then(
      (summaries) => {
        if (!active) return;
        const byProject = summariesByProjectId(summaries);
        setCounts(new Map([...byProject].map(([id, summary]) => [id, summary.agent_count])));
      },
      () => active && setCounts(null),
    );
    return () => {
      active = false;
    };
  }, [revision]);
  return counts;
}
