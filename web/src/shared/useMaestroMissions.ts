import { useEffect, useRef, useState } from 'react';
import { nexusApi } from '../nexus/api';
import type { MaestroSubmissionSnapshot, MaestroSubmissionStatus } from '../types';

export const MISSIONS_PAGE = 20;
const REFRESH_MS = 4000;
const ACTIVE = new Set<MaestroSubmissionStatus>([
  'PENDING_WORKER',
  'CLAIMED',
  'DISPATCHED',
  'CANCEL_REQUESTED',
]);

export const isMissionActive = (status: MaestroSubmissionStatus) => ACTIVE.has(status);

/**
 * Maestro-owned durable submissions of one project. Observation only: the Nexus
 * never redispatches, reschedules or fabricates state, and an unavailable
 * Maestro is reported as such, without any local fallback execution.
 */
export function useMaestroMissions(projectId: string, enabled: boolean, offset = 0) {
  const [snapshot, setSnapshot] = useState<MaestroSubmissionSnapshot | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [cancelling, setCancelling] = useState<string | null>(null);
  const [cancelFailed, setCancelFailed] = useState(false);
  const [usageImported, setUsageImported] = useState(0);
  const [refresh, setRefresh] = useState(0);
  const active = useRef<symbol | null>(null);
  const imported = useRef<string | null>(null);
  const importing = useRef<symbol | null>(null);

  useEffect(() => {
    setUsageImported(0);
    imported.current = null;
    return () => {
      importing.current = null;
    };
  }, [projectId]);

  useEffect(() => {
    setSnapshot(null);
    setUnavailable(false);
    setRefreshing(false);
    setCancelFailed(false);
    setCancelling(null);
  }, [projectId, enabled]);

  useEffect(() => {
    if (!enabled) return;
    const scope = Symbol();
    active.current = scope;
    let pending = false;
    let timer: number | undefined;

    // An import can span several pages. Keep observing the queue while it
    // runs, but never start a second import for the same mounted project.
    const importUsage = async (cursor: string) => {
      if (importing.current || imported.current === cursor) return;
      const request = Symbol();
      importing.current = request;
      try {
        const usage = await nexusApi.importMaestroSubmissionUsage(projectId);
        if (importing.current !== request) return;
        imported.current = cursor;
        if (usage.imported > 0) setUsageImported((count) => count + usage.imported);
      } catch {
        // Retry on the next poll without discarding the observed queue.
      } finally {
        if (importing.current === request) importing.current = null;
      }
    };

    // The Bridge deadline exceeds the refresh interval. Wait for settlement
    // before scheduling again so a slow but valid snapshot can be displayed.
    const poll = async () => {
      if (pending || document.hidden || active.current !== scope) return;
      window.clearTimeout(timer);
      pending = true;
      setRefreshing(true);
      try {
        const query = { limit: MISSIONS_PAGE, ...(offset ? { offset } : {}) };
        const result = await nexusApi.listMaestroSubmissions(projectId, query);
        if (active.current !== scope) return;
        setSnapshot(result);
        setUnavailable(false);
        if (result.total > 0) void importUsage(result.cursor);
      } catch {
        if (active.current === scope) {
          setSnapshot(null);
          setUnavailable(true);
        }
      } finally {
        pending = false;
        if (active.current === scope) {
          setRefreshing(false);
          timer = window.setTimeout(poll, REFRESH_MS);
        }
      }
    };
    void poll();
    document.addEventListener('visibilitychange', poll);
    return () => {
      active.current = null;
      window.clearTimeout(timer);
      document.removeEventListener('visibilitychange', poll);
    };
  }, [enabled, projectId, offset, refresh]);

  /** Asks the Maestro to cancel; only the next snapshot tells what happened. */
  const cancel = async (row: { submissionId: string; status: MaestroSubmissionStatus }) => {
    const scope = active.current;
    if (!scope || !isMissionActive(row.status) || cancelling) return;
    setCancelling(row.submissionId);
    setCancelFailed(false);
    try {
      await nexusApi.cancelMaestroSubmission(projectId, row.submissionId);
      if (active.current === scope) setRefresh((value) => value + 1);
    } catch {
      if (active.current === scope) setCancelFailed(true);
    } finally {
      // A page change replaces the scope but not the request in flight.
      if (active.current) setCancelling((id) => (id === row.submissionId ? null : id));
    }
  };

  return {
    snapshot,
    unavailable,
    refreshing,
    cancelling,
    cancelFailed,
    usageImported,
    cancel,
    retry: () => setRefresh((value) => value + 1),
  };
}
