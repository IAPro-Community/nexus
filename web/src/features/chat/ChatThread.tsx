import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus, type WorkspaceChatSession, type WorkspaceChatTurn } from '../../nexus/api';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { ConversationSurface, useNexusConversationRuntime } from '../conversation';
import { ChatRunStatus } from './ChatRunStatus';
import { ChatTeamProposalCard } from './ChatTeamProposalCard';
import { ChatTeamTracker } from './ChatTeamTracker';
import { isTeamRequest, titleFrom, turnsToEvents } from './chatTurns';
import { useChatRun } from './useChatRun';
import { useChatTeam } from './useChatTeam';
import styles from './ChatThread.module.scss';

export type ProviderChoice = { value: string; label: string };

/** One conversation. Everything here belongs to it: opening another mounts another. */
export const ChatThread: React.FC<{
  projectId: string;
  /** Absent until the first message: an empty conversation is not worth keeping. */
  session?: WorkspaceChatSession;
  providers: ProviderChoice[];
  provider: string;
  onProvider: (id: string) => void;
  onCreated: (session: WorkspaceChatSession) => void;
  onChanged: () => void;
}> = ({ projectId, session, providers, provider, onProvider, onCreated, onChanged }) => {
  const { t } = useTranslation();
  // Teams need the Mission spine on the server; questions never do.
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const [turns, setTurns] = useState<WorkspaceChatTurn[]>([]);
  const [loading, setLoading] = useState(Boolean(session));
  const [loadError, setLoadError] = useState('');
  const [mode, setMode] = useState<'SAFE' | 'YOLO'>('SAFE');
  const rootRef = useRef<HTMLDivElement>(null);
  const sessionId = useRef(session?.id ?? '');
  const alive = useRef(true);

  const reload = useCallback(
    async (id: string) => {
      const list = await nexus.listWorkspaceChatTurns(projectId, id);
      if (!alive.current) return;
      setTurns(asArray<WorkspaceChatTurn>(list));
      setLoadError('');
    },
    [projectId],
  );
  const open = useCallback(() => {
    if (!sessionId.current) return;
    setLoading(true);
    reload(sessionId.current)
      .catch(
        (cause: unknown) =>
          alive.current && setLoadError(cause instanceof Error ? cause.message : String(cause)),
      )
      .finally(() => alive.current && setLoading(false));
  }, [reload]);
  useEffect(() => {
    alive.current = true;
    open();
    return () => {
      alive.current = false;
    };
  }, [open]);

  const ensureSession = async (text: string) => {
    if (!sessionId.current) {
      const created = await nexus.createWorkspaceChatSession(projectId, titleFrom(text));
      sessionId.current = created.id;
      if (alive.current) onCreated(created);
    }
    return sessionId.current;
  };

  const chat = useChatRun({
    projectId,
    initialRun: session?.active_run,
    ensureSession,
    reload,
    onChanged,
  });
  const team = useChatTeam({ projectId, sessionId: session?.id ?? '', ensureSession, reload });
  const working = chat.busy || team.busy;
  const proposed = team.promotion?.status === 'PREPARED' ? team.promotion : null;

  const ask = (text: string) => chat.send(text, { provider, mode });
  const onSend = async ({ text }: { text: string }) => {
    if (working || !text.trim()) return;
    if (COMPOSER_FLOW_ENABLED && isTeamRequest(text)) await team.propose(text, provider);
    else await ask(text);
  };

  const events = useMemo(() => {
    const name = (id: string) => providers.find(({ value }) => value === id)?.label ?? id;
    const known = turnsToEvents(turns, t, name);
    return chat.pending
      ? [
          ...known,
          {
            id: 'pending',
            sessionId: sessionId.current,
            sequence: Number.MAX_SAFE_INTEGER,
            kind: 'user' as const,
            content: chat.pending,
            createdAt: new Date().toISOString(),
          },
        ]
      : known;
  }, [turns, chat.pending, providers, t]);
  const runtime = useNexusConversationRuntime({ events, isRunning: working, onSend });

  // Writing is one step away: the field takes the focus unless something here has it.
  useEffect(() => {
    if (loading) return;
    const active = document.activeElement;
    if (active && active !== document.body) return;
    rootRef.current?.querySelector('textarea')?.focus({ preventScroll: true });
  }, [loading]);

  return (
    <div className={styles.thread} ref={rootRef} data-tour="chat-composer">
      <ConversationSurface
        variant="plain"
        runtime={runtime}
        loading={loading}
        emptyLabel={loading || loadError ? ' ' : t('workspaceChat.composerEmpty')}
        composerLeading={
          <>
            <Select
              value={provider}
              onChange={onProvider}
              aria-label={t('workspaceChat.providerPreference')}
              options={[{ value: '', label: t('workspaceChat.providerAuto') }, ...providers]}
            />
            <Select
              value={mode}
              onChange={(value) => setMode(value === 'YOLO' ? 'YOLO' : 'SAFE')}
              aria-label={t('workspaceChat.executionMode')}
              options={[
                { value: 'SAFE', label: t('workspaceChat.executionSafe') },
                { value: 'YOLO', label: t('workspaceChat.executionYolo') },
              ]}
            />
          </>
        }
        threadEnd={
          <>
            {loadError ? (
              <InlineAlert tone="danger" title={t('workspaceChat.loadFailed')}>
                {loadError}{' '}
                <Button size="sm" onClick={open}>
                  {t('common.retry')}
                </Button>
              </InlineAlert>
            ) : null}
            {proposed ? (
              <ChatTeamProposalCard
                busy={team.busy}
                error={team.error}
                steps={asArray(proposed.steps)}
                limits={team.facts.limits}
                cost={team.facts.cost}
                onApprove={() => void team.approve()}
                onDecline={() => void team.decline()}
                onContinueAlone={() =>
                  void team.decline().then((done) => (done ? ask(proposed.goal) : undefined))
                }
              />
            ) : team.promotion ? (
              <ChatTeamTracker
                promotion={team.promotion}
                busy={team.busy}
                error={team.error}
                onCancel={() => void team.cancel()}
                onDismiss={team.dismiss}
              />
            ) : team.error ? (
              <InlineAlert tone="danger" title={t('workspaceChat.teamFailed')}>
                {team.error}
              </InlineAlert>
            ) : null}
            <ChatRunStatus
              chat={chat}
              providers={providers}
              onRetry={() => void ask(chat.retryText)}
            />
          </>
        }
      />
    </div>
  );
};
