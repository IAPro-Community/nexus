import { useCallback, useEffect, useRef, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus, type WorkspaceChatSession } from '../../nexus/api';

const POLL_MS = 5000;

/** The conversations of a project, most recent first. */
export function useChatSessions(projectId: string) {
  const [sessions, setSessions] = useState<WorkspaceChatSession[] | null>(null);
  const [error, setError] = useState('');
  const turn = useRef(0);

  const refresh = useCallback(async () => {
    const mine = ++turn.current;
    try {
      const list = await nexus.listWorkspaceChatSessions(projectId);
      if (mine !== turn.current) return;
      setSessions(asArray<WorkspaceChatSession>(list));
      setError('');
    } catch (cause) {
      if (mine === turn.current) setError(cause instanceof Error ? cause.message : String(cause));
    }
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
    setSessions((current) => [session, ...(current ?? [])]);
  }, []);

  const replace = useCallback((updated: WorkspaceChatSession) => {
    turn.current += 1;
    setSessions((current) =>
      (current ?? []).map((session) =>
        session.id === updated.id ? { ...session, ...updated } : session,
      ),
    );
  }, []);

  const drop = useCallback((id: string) => {
    turn.current += 1;
    setSessions((current) => (current ?? []).filter((session) => session.id !== id));
  }, []);

  return { sessions, error, refresh, add, replace, drop };
}
