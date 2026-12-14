import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { MessageSquarePlus, Trash2 } from 'lucide-react';
import { Button, EmptyState, IconButton, Spinner } from '../../design-system';
import {
  ConversationSurface,
  useNexusConversationRuntime,
  type NexusConversationEvent,
} from '../conversation';
import {
  nexus,
  type WorkspaceChatRunView,
  type WorkspaceChatSession,
  type WorkspaceChatTurn,
} from '../../nexus/api';
import styles from './ChatSurface.module.scss';

export type ChatSurfaceProps = {
  projectId: string;
};

function turnsToEvents(turns: readonly WorkspaceChatTurn[]): NexusConversationEvent[] {
  return turns.map((turn) => ({
    id: turn.id,
    sessionId: turn.session_id,
    sequence: turn.sequence,
    kind:
      turn.role === 'USER'
        ? ('user' as const)
        : turn.role === 'ASSISTANT'
          ? ('assistant' as const)
          : ('system' as const),
    content: turn.content,
    createdAt: turn.created_at,
    status: 'complete' as const,
  }));
}

/**
 * Durable project chat (Workspace Chat, Fase B). Threads and turns persist in
 * the Nexus store; sending a message delegates one headless CLI turn through
 * the canonical DelegateSingleTurn path and renders the provider output as
 * the assistant turn. No Maestro involvement, no fabricated output.
 */
export const ChatSurface: React.FC<ChatSurfaceProps> = ({ projectId }) => {
  const { t } = useTranslation();
  const [sessions, setSessions] = useState<WorkspaceChatSession[]>([]);
  const [activeId, setActiveId] = useState<string>('');
  const [turns, setTurns] = useState<WorkspaceChatTurn[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const refreshSessions = useCallback(
    async (selectFirst = false) => {
      try {
        const list = await nexus.listWorkspaceChatSessions(projectId);
        setSessions(list || []);
        if (selectFirst && list.length > 0) setActiveId(list[0].id);
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [projectId],
  );

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    void refreshSessions(true).finally(() => {
      if (!cancelled) setLoading(false);
    });
    return () => {
      cancelled = true;
    };
  }, [refreshSessions]);

  useEffect(() => {
    if (!activeId) {
      setTurns([]);
      return;
    }
    let cancelled = false;
    void nexus
      .listWorkspaceChatTurns(projectId, activeId)
      .then((list) => {
        if (!cancelled) setTurns(list || []);
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof Error ? err.message : String(err));
      });
    return () => {
      cancelled = true;
    };
  }, [activeId, projectId]);

  const [running, setRunning] = useState(false);
  const [activeRun, setActiveRun] = useState<WorkspaceChatRunView | null>(null);
  const pendingIdempotencyKey = useRef<string>('');

  const appendTurn = useCallback((turn: WorkspaceChatTurn) => {
    setTurns((current) => [...current, turn]);
  }, []);

  // Poll the run row until it reaches a terminal state, then reload the
  // thread turns so the ASSISTANT/SYSTEM outcome comes from the store.
  const pollRun = useCallback(
    async (sessionId: string, runId: string) => {
      const deadline = Date.now() + 11 * 60 * 1000;
      try {
        while (Date.now() < deadline) {
          await new Promise((resolve) => setTimeout(resolve, 1500));
          const run = await nexus.getWorkspaceChatRun(projectId, sessionId, runId);
          setActiveRun(run);
          if (run.status === 'COMPLETED' || run.status === 'FAILED') {
            if (run.status === 'FAILED') {
              setError(run.error || t('workspaceChat.runFailed'));
            }
            const list = await nexus.listWorkspaceChatTurns(projectId, sessionId);
            setTurns(list || []);
            return;
          }
        }
        setError(t('workspaceChat.runTimeout'));
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [projectId, t],
  );

  const onSend = useCallback(
    async ({ text }: { text: string }) => {
      if (running) return;
      setError('');
      setRunning(true);
      try {
        // Auto-create the thread on the first message: no pre-name decision,
        // the composer is always the entry point.
        let sessionId = activeId;
        if (!sessionId) {
          const session = await nexus.createWorkspaceChatSession(projectId);
          sessionId = session.id;
          setActiveId(sessionId);
          setSessions((current) => [session, ...current]);
          setTurns([]);
        }
        pendingIdempotencyKey.current =
          pendingIdempotencyKey.current || `msg_${crypto.randomUUID()}`;
        const run = await nexus.startWorkspaceChatRun(
          projectId,
          sessionId,
          text,
          pendingIdempotencyKey.current,
        );
        pendingIdempotencyKey.current = '';
        setActiveRun(run);
        // Optimistic user bubble from the request text; the poll reload
        // replaces it with the persisted store truth.
        appendTurn({
          id: `pending_${run.id}`,
          session_id: sessionId,
          sequence: Number.MAX_SAFE_INTEGER,
          role: 'USER',
          content: text,
          created_at: new Date().toISOString(),
        });
        await pollRun(sessionId, run.id);
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      } finally {
        setRunning(false);
        setActiveRun(null);
      }
    },
    [activeId, projectId, running, appendTurn, pollRun, t],
  );

  const runtime = useNexusConversationRuntime({
    events: useMemo(() => turnsToEvents(turns), [turns]),
    isDisabled: running,
    isRunning: running,
    onSend,
  });

  const createThread = useCallback(async () => {
    setError('');
    try {
      const session = await nexus.createWorkspaceChatSession(projectId);
      await refreshSessions();
      setActiveId(session.id);
      setTurns([]);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, [projectId, refreshSessions]);

  const removeThread = useCallback(
    async (id: string) => {
      setError('');
      try {
        await nexus.deleteWorkspaceChatSession(projectId, id);
        setTurns([]);
        setActiveId('');
        await refreshSessions();
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [projectId, refreshSessions],
  );

  if (loading) {
    return (
      <div className={styles.shell}>
        <Spinner label={t('workspaceChat.loading')} />
      </div>
    );
  }

  return (
    <div className={styles.shell} data-workspace-chat="v1">
      <aside className={styles.rail} aria-label={t('workspaceChat.threads')}>
        <Button type="button" onClick={() => void createThread()}>
          <MessageSquarePlus aria-hidden />
          {t('workspaceChat.newThread')}
        </Button>
        <ul className={styles.list}>
          {sessions.map((session) => (
            <li
              key={session.id}
              className={session.id === activeId ? styles.activeItem : undefined}
            >
              <button
                type="button"
                className={styles.item}
                onClick={() => setActiveId(session.id)}
                aria-current={session.id === activeId || undefined}
              >
                <span className={styles.title}>{session.title || t('workspaceChat.untitled')}</span>
                <IconButton
                  label={t('workspaceChat.deleteThread')}
                  onClick={(event) => {
                    event.stopPropagation();
                    void removeThread(session.id);
                  }}
                >
                  <Trash2 aria-hidden />
                </IconButton>
              </button>
            </li>
          ))}
        </ul>
      </aside>
      <div className={styles.conversation}>
        {error ? <p className={styles.error}>{error}</p> : null}
        <ConversationSurface
          runtime={runtime}
          emptyLabel={t('workspaceChat.composerEmpty')}
          header={
            activeRun ? (
              <div className={styles.runStatus} data-status={activeRun.status}>
                {t('workspaceChat.runStatus', {
                  provider: activeRun.provider || '…',
                  status: activeRun.status,
                })}
              </div>
            ) : null
          }
          hideInspectorChrome
          inspectorVariant="split"
          inspector={
            <div className={styles.inspector}>
              <h3>{t('workspaceChat.inspectorTitle')}</h3>
              <p>{t('workspaceChat.inspectorBody')}</p>
            </div>
          }
        />
      </div>
    </div>
  );
};
