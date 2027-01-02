import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { asArray } from '../../lib/safeArray';
import { nexus, type AgentSummary, type FinishedAgent } from '../../nexus/api';
import { readSeenFinished, unseenFinished, writeSeenFinished } from './agentSummaryModel';

const REFRESH_MS = 5000;
const REQUEST_TIMEOUT_MS = 15000;

/** Who waits and who finished, for the top of the phone's agent list. */
export function useAgentSummary(enabled: boolean, openRuntimeId: string) {
  const [summary, setSummary] = useState<AgentSummary | null>(null);
  const [summaryStatus, setSummaryStatus] = useState<'loading' | 'ready' | 'unavailable'>(
    'loading',
  );
  const [seen, setSeen] = useState(readSeenFinished);
  const requestSequence = useRef(0);
  const appliedSequence = useRef(0);
  const previousOpenRuntimeId = useRef(openRuntimeId);
  const runtimeExitAt = useRef(new Map<string, number>());

  const refresh = useCallback(async () => {
    const sequence = ++requestSequence.current;
    const controller = new AbortController();
    let timeout: number | undefined;
    try {
      const next = await Promise.race([
        nexus.agentSummary(controller.signal),
        new Promise<AgentSummary>((_resolve, reject) => {
          timeout = window.setTimeout(() => {
            controller.abort();
            reject(new DOMException('Request timed out', 'TimeoutError'));
          }, REQUEST_TIMEOUT_MS);
        }),
      ]);
      if (sequence <= appliedSequence.current) return;
      appliedSequence.current = sequence;
      setSummary(next);
      setSummaryStatus('ready');
    } catch {
      // Unreachable computer: keep what was known instead of "nobody waits".
      if (sequence <= appliedSequence.current) return;
      appliedSequence.current = sequence;
      setSummaryStatus('unavailable');
    } finally {
      if (timeout !== undefined) window.clearTimeout(timeout);
    }
  }, []);

  useEffect(() => {
    if (!enabled) {
      requestSequence.current += 1;
      appliedSequence.current = requestSequence.current;
    }
  }, [enabled]);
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

  // If the summary request finishes after leaving a terminal, its end still
  // counts as seen when the runtime completed before the user left.
  useEffect(() => {
    const previous = previousOpenRuntimeId.current;
    if (previous && previous !== openRuntimeId) {
      runtimeExitAt.current.set(previous, Date.now());
      while (runtimeExitAt.current.size > 32) {
        const oldest = runtimeExitAt.current.keys().next().value;
        if (!oldest) break;
        runtimeExitAt.current.delete(oldest);
      }
    }
    previousOpenRuntimeId.current = openRuntimeId;

    const finished = asArray<FinishedAgent>(summary?.finished);
    const seenWhileOpen = finished.filter((item) => item.runtime_id === openRuntimeId);
    const seenBeforeExit = finished.filter((item) => {
      const exitedAt = runtimeExitAt.current.get(item.runtime_id);
      if (exitedAt === undefined) return false;
      const finishedAt = Date.parse(item.finished_at);
      if (!Number.isFinite(finishedAt) || finishedAt > exitedAt) return false;
      runtimeExitAt.current.delete(item.runtime_id);
      return true;
    });
    markSeen([...seenWhileOpen, ...seenBeforeExit]);
  }, [markSeen, openRuntimeId, summary]);

  const finished = useMemo(() => unseenFinished(summary, seen), [seen, summary]);
  return { summary, summaryStatus, finished, markSeen };
}
