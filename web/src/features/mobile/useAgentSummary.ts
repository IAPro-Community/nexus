import { useCallback, useEffect, useMemo, useState } from 'react';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { asArray } from '../../lib/safeArray';
import { nexus, type AgentSummary, type FinishedAgent } from '../../nexus/api';
import { readSeenFinished, unseenFinished, writeSeenFinished } from './agentSummaryModel';

const REFRESH_MS = 5000;

/** Who waits and who finished, for the top of the phone's agent list. */
export function useAgentSummary(enabled: boolean, openRuntimeId: string) {
  const [summary, setSummary] = useState<AgentSummary | null>(null);
  const [seen, setSeen] = useState(readSeenFinished);

  const refresh = useCallback(async () => {
    try {
      setSummary(await nexus.agentSummary());
    } catch {
      // Unreachable computer: keep what was known instead of "nobody waits".
    }
  }, []);
  useEffect(() => {
    if (enabled) void refresh();
  }, [enabled, refresh]);
  useVisibilityInterval(() => void refresh(), enabled ? REFRESH_MS : null, {
    refreshOnVisible: true,
  });

  const markSeen = useCallback(
    (items: FinishedAgent[]) => {
      setSeen((current) => {
        const added = items.map((item) => item.key).filter((key) => !current.includes(key));
        if (added.length === 0) return current;
        // Ends the computer no longer reports cannot come back.
        const reported = new Set(asArray<FinishedAgent>(summary?.finished).map((item) => item.key));
        const next = [...current.filter((key) => reported.has(key)), ...added];
        writeSeenFinished(next);
        return next;
      });
    },
    [summary],
  );

  // However its terminal was opened, the end was seen.
  useEffect(() => {
    if (!openRuntimeId) return;
    markSeen(
      asArray<FinishedAgent>(summary?.finished).filter((item) => item.runtime_id === openRuntimeId),
    );
  }, [markSeen, openRuntimeId, summary]);

  const finished = useMemo(() => unseenFinished(summary, seen), [seen, summary]);
  return { summary, finished, markSeen };
}
