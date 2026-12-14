import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { MessageSquarePlus, Trash2 } from 'lucide-react';
import { Button, EmptyState, IconButton, Spinner } from '../../design-system';
import {
  ConversationSurface,
  useNexusConversationRuntime,
  type NexusConversationEvent,
} from '../conversation';
import { nexus, type WorkspaceChatSession, type WorkspaceChatTurn } from '../../nexus/api';
import styles from './ChatSurface.module.scss';

export type ChatSurfaceProps = {
  projectId: string;
};

const BLOCKED_NOTE = 'workspace-chat-execution-pending';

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
 * Durable project chat (Workspace Chat, Fase A). Threads and turns persist in
 * the Nexus store; assistant execution stays out of this component until the
 * Maestro-governed dispatch path exists (Fase B). The composer records the
 * user turn and immediately shows an honest "execution pending" note — it
 * never fabricates assistant output.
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

  const appendEvent = useCallback((turn: WorkspaceChatTurn, note?: string) => {
    setTurns((current) => {
      const next = [...current, turn];
      if (note) {
        next.push({
          id: `${turn.id}_note`,
          session_id: turn.session_id,
          sequence: turn.sequence + 0.5,
          role: 'SYSTEM',
          content: note,
          kind: BLOCKED_NOTE,
          created_at: turn.created_at,
        });
      }
      return next;
    });
  }, []);

  const onSend = useCallback(
    async ({ text }: { text: string }) => {
      if (!activeId) return;
      setError('');
      try {
        const turn = await nexus.appendWorkspaceChatTurn(projectId, activeId, text);
        appendEvent(turn, t('workspaceChat.executionPending'));
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [activeId, projectId, appendEvent, t],
  );

  const runtime = useNexusConversationRuntime({
    events: useMemo(() => turnsToEvents(turns), [turns]),
    isDisabled: !activeId,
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

  if (sessions.length === 0) {
    return (
      <div className={styles.shell}>
        <EmptyState
          title={t('workspaceChat.emptyTitle')}
          hint={t('workspaceChat.emptyDescription')}
          action={
            <Button type="button" onClick={() => void createThread()}>
              <MessageSquarePlus aria-hidden />
              {t('workspaceChat.newThread')}
            </Button>
          }
        />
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
          error={t('workspaceChat.executionPending')}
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
