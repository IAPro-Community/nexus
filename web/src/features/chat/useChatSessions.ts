import { useCallback, useEffect, useRef, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus, type WorkspaceChatSession } from '../../nexus/api';

const POLL_MS = 5000;
const PAGE = 50;

/** The conversations of a project, most recent first. */
export function useChatSessions(projectId: string) {
  const [sessions, setSessions] = useState<WorkspaceChatSession[] | null>(null);
  const [error, setError] = useState('');
  const [page, setPage] = useState({ projectId, limit: PAGE });
  const limit = page.projectId === projectId ? page.limit : PAGE;
  const [hasOlder, setHasOlder] = useState(false);
  const turn = useRef(0);
  // Older than the list holds, opened by a link: kept through the refreshes.
  const opened = useRef(new Map<string, WorkspaceChatSession>());

  const refresh = useCallback(async () => {
    const mine = ++turn.current;
    try {
      const list = await (limit > PAGE
        ? nexus.listWorkspaceChatSessions(projectId, { limit })
        : nexus.listWorkspaceChatSessions(projectId));
      if (mine !== turn.current) return;
      const recent = asArray<WorkspaceChatSession>(list);
      setHasOlder(recent.length >= limit);
      // One that is written again comes back as recent, with what is new.
      recent.forEach(({ id }) => opened.current.delete(id));
      setSessions([...recent, ...opened.current.values()]);
      setError('');
    } catch (cause) {
      if (mine === turn.current) setError(cause instanceof Error ? cause.message : String(cause));
    }
  }, [projectId, limit]);

  const showOlder = useCallback(
    () => setPage({ projectId, limit: limit + PAGE }),
    [projectId, limit],
  );

  useEffect(() => {
    opened.current.clear();
  }, [projectId]);
  useEffect(() => {
    void refresh();
    return () => {
      turn.current += 1;
    };
  }, [refresh]);
  useVisibilityInterval(() => void refresh(), POLL_MS, { refreshOnVisible: true });

  const add = useCallback((session: WorkspaceChatSession) => {
    // An answer already on its way does not know this conversation.
    turn.current += 1;
    opened.current.set(session.id, session);
    setSessions((current) => [session, ...(current ?? [])]);
  }, []);

  const replace = useCallback((updated: WorkspaceChatSession) => {
    turn.current += 1;
    const kept = opened.current.get(updated.id);
    if (kept) opened.current.set(updated.id, { ...kept, ...updated });
    setSessions((current) =>
      (current ?? []).map((session) =>
        session.id === updated.id ? { ...session, ...updated } : session,
      ),
    );
  }, []);

  const drop = useCallback((id: string) => {
    turn.current += 1;
    opened.current.delete(id);
    setSessions((current) => (current ?? []).filter((session) => session.id !== id));
  }, []);

  return { sessions, error, refresh, add, replace, drop, hasOlder, showOlder };
}
