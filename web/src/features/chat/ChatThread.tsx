import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import {
  nexus,
  type WorkspaceChatResolvedResource,
  type WorkspaceChatSession,
  type WorkspaceChatTurn,
} from '../../nexus/api';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { useSessionRole } from '../../shared/useSessionRole';
import { ConversationSurface, useNexusConversationRuntime } from '../conversation';
import { ChatControlsBar, type ChatAccountOption } from './ChatControlsBar';
import { ChatProjectChoice } from './ChatProjectChoice';
import { ChatRunStatus } from './ChatRunStatus';
import { ChatPendingFiles } from './ChatPendingFiles';
import { ChatTeamProposalCard } from './ChatTeamProposalCard';
import { ChatTeamTracker } from './ChatTeamTracker';
import { ChatTurnFiles } from './ChatTurnFiles';
import { ACCEPTED_FILES } from './chatFiles';
import { filesByTurn, isTeamRequest, titleFrom, turnsToEvents } from './chatTurns';
import { RefusedFileError, UntranscribedAudioError, useChatFiles } from './useChatFiles';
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
  accounts?: ChatAccountOption[];
  onCreated: (session: WorkspaceChatSession) => void;
  onSessionUpdated?: (session: WorkspaceChatSession) => void;
  onChanged: () => void;
  /** Told what is in the message field, to bring it back to this conversation. */
  onDraft?: (text: string) => void;
  /** Written before this conversation was opened, such as in another project. */
  initialText?: string;
  projects?: { id: string; name: string }[];
  /** Starts this new conversation in another project, with what was written. */
  onProject?: (projectId: string, text: string) => void;
}> = ({
  projectId,
  session,
  providers,
  accounts = [],
  onCreated,
  onSessionUpdated,
  onChanged,
  onDraft,
  initialText = '',
  projects = [],
  onProject,
}) => {
  const { t } = useTranslation();
  // Teams need the Mission spine on the server; questions never do.
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const [turns, setTurns] = useState<WorkspaceChatTurn[]>([]);
  const [loading, setLoading] = useState(Boolean(session));
  const [loadError, setLoadError] = useState('');
  const [provider, setProvider] = useState(session?.provider ?? '');
  const [profile, setProfile] = useState(session?.profile ?? '');
  const [model, setModel] = useState(session?.model ?? '');
  const [mode, setMode] = useState<'SAFE' | 'YOLO'>(
    session?.execution_mode === 'YOLO' ? 'YOLO' : 'SAFE',
  );
  const [viaMaestro, setViaMaestro] = useState(session?.via_maestro === true);
  const [resolved, setResolved] = useState<WorkspaceChatResolvedResource | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const sessionId = useRef(session?.id ?? '');
  const alive = useRef(true);

  // One save at a time: a slow older one must not overwrite the newer choice.
  const saving = useRef<Promise<unknown>>(Promise.resolve());
  const saveControls = useCallback(
    (controls: Parameters<typeof nexus.updateWorkspaceChatSessionControls>[2]) => {
      if (!sessionId.current || !nexus.updateWorkspaceChatSessionControls) return;
      const id = sessionId.current;
      saving.current = saving.current
        .then(() => nexus.updateWorkspaceChatSessionControls(projectId, id, controls))
        .then((updated) => {
          if (alive.current && updated) onSessionUpdated?.(updated);
        })
        .catch(() => undefined);
    },
    [projectId, onSessionUpdated],
  );
  const persistControls = (next: {
    provider: string;
    profile: string;
    model: string;
    mode: 'SAFE' | 'YOLO';
  }) =>
    saveControls({
      provider: next.provider,
      profile: next.profile,
      model: next.model,
      execution_mode: next.mode,
    });
  const handleMaestro = (on: boolean) => {
    setViaMaestro(on);
    saveControls({ via_maestro: on });
  };

  const handleProvider = (nextProvider: string) => {
    const keepProfile =
      profile &&
      accounts.some(
        (account) =>
          account.provider.toLowerCase() === nextProvider.toLowerCase() &&
          account.profile === profile,
      );
    const next = { provider: nextProvider, profile: keepProfile ? profile : '', model, mode };
    setProvider(next.provider);
    setProfile(next.profile);
    persistControls(next);
  };
  const handleAccount = (nextProfile: string, nextProvider: string) => {
    const next = { provider: nextProvider, profile: nextProfile, model, mode };
    setProvider(nextProvider);
    setProfile(nextProfile);
    persistControls(next);
  };
  const handleModelDone = () => {
    if (model !== (session?.model ?? '')) persistControls({ provider, profile, model, mode });
  };
  const handleMode = (nextMode: 'SAFE' | 'YOLO') => {
    const next = { provider, profile, model, mode: nextMode };
    setMode(nextMode);
    persistControls(next);
  };

  useEffect(() => {
    if (!nexus.resolveWorkspaceChatResource) return;
    let active = true;
    const timer = window.setTimeout(() => {
      void nexus
        .resolveWorkspaceChatResource(projectId, sessionId.current, {
          provider,
          profile,
          model,
          execution_mode: mode,
        })
        .then((result) => {
          if (active && result) setResolved(result);
        })
        .catch(() => {
          if (active) setResolved(null);
        });
    }, 150);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [projectId, provider, profile, model, mode]);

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
      const created = await nexus.createWorkspaceChatSession(projectId, titleFrom(text), provider, {
        profile,
        model,
        execution_mode: mode,
        ...(viaMaestro ? { via_maestro: true } : {}),
      });
      sessionId.current = created.id;
      if (alive.current) onCreated(created);
    }
    return sessionId.current;
  };

  const chatFiles = useChatFiles(projectId);
  const uploading = chatFiles.files.some(({ state }) => state === 'uploading');
  const prepareFiles = async (id: string) => {
    try {
      return await chatFiles.upload(id);
    } catch (cause) {
      if (cause instanceof UntranscribedAudioError) {
        throw new Error(t('workspaceChat.audioFailed', { name: cause.message }), { cause });
      }
      if (cause instanceof RefusedFileError) {
        const key = `workspaceChat.fileProblem.${cause.reason}`;
        throw new Error(t(key, { name: cause.message }), { cause });
      }
      if (cause instanceof Error && cause.name === 'AbortError') throw cause;
      throw new Error(t('workspaceChat.uploadFailed'), { cause });
    }
  };
  const keepDelivery = useRef<(text: string, delivered: boolean) => void>(() => undefined);
  const chat = useChatRun({
    projectId,
    initialRun: session?.active_run,
    ensureSession,
    prepareFiles,
    onAccepted: chatFiles.clear,
    onDelivery: (text, delivered) => keepDelivery.current(text, delivered),
    reload,
    onChanged,
  });
  // Someone else wrote in this conversation: read it again, but never over a
  // message of this screen still on its way.
  const readAt = useRef(session?.updated_at);
  const updatedAt = session?.updated_at;
  useEffect(() => {
    if (!updatedAt || updatedAt === readAt.current || chat.busy) return;
    readAt.current = updatedAt;
    // A conversation just created has nothing older to lose.
    if (sessionId.current) reload(sessionId.current).catch(() => undefined);
  }, [updatedAt, chat.busy, reload]);
  const team = useChatTeam({ projectId, sessionId: session?.id ?? '', ensureSession, reload });
  const working = chat.busy || team.busy;
  const proposed = team.promotion?.status === 'PREPARED' ? team.promotion : null;

  const activeRunLabel = chat.run?.provider
    ? [
        chat.run.profile ? `${chat.run.provider} · ${chat.run.profile}` : chat.run.provider,
        chat.run.model || '',
      ]
        .filter(Boolean)
        .join(' · ')
    : undefined;

  const options = { provider, profile, model, mode, viaMaestro };
  const ask = (text: string) => chat.send(text, options);
  const onSend = async ({ text }: { text: string }) => {
    if (working || !text.trim()) return;
    // A team works from words only: a message with files goes to one agent.
    if (COMPOSER_FLOW_ENABLED && chatFiles.files.length === 0 && isTeamRequest(text))
      await team.propose(text, provider);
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
  const sentFiles = useMemo(() => filesByTurn(turns), [turns]);
  const messageExtra = useCallback(
    (id: string) => {
      const files = sentFiles.get(id);
      return files ? <ChatTurnFiles projectId={projectId} files={files} /> : null;
    },
    [projectId, sentFiles],
  );
  // Another project was chosen and is opening: nothing is sent from this one.
  const [leaving, setLeaving] = useState(false);
  // The server refuses writing from a read-only device; the screen says so.
  const readOnly = useSessionRole() === 'viewer';
  const runtime = useNexusConversationRuntime({
    events,
    isRunning: working,
    isDisabled: leaving || readOnly,
    onSend,
  });
  const firstText = useRef(initialText);
  useEffect(() => {
    if (!firstText.current) return;
    runtime.thread.composer.setText(firstText.current);
    firstText.current = '';
  }, [runtime]);
  const draftListener = useRef(onDraft);
  draftListener.current = onDraft;
  // A message that did not arrive is kept for this conversation, and one that
  // did is not offered again. What is typed in the field has priority.
  keepDelivery.current = (text, delivered) => {
    if (runtime.thread.composer.getState().text) return;
    draftListener.current?.(delivered ? '' : text);
  };
  useEffect(() => {
    const composer = runtime.thread.composer;
    return composer.subscribe(() => draftListener.current?.(composer.getState().text));
  }, [runtime]);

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
        onAddFiles={working ? undefined : chatFiles.add}
        acceptedFiles={ACCEPTED_FILES}
        messageExtra={messageExtra}
        composerTop={
          <>
            {readOnly ? <InlineAlert tone="info">{t('mobile.viewerNotice')}</InlineAlert> : null}
            {!session && !working && onProject && projects.length > 1 ? (
              <ChatProjectChoice
                projectId={projectId}
                projects={projects}
                locked={chatFiles.files.length > 0}
                onProject={(next) => {
                  setLeaving(true);
                  // A message that failed left the field, but was not sent either.
                  onProject(
                    next,
                    runtime.thread.composer.getState().text || chat.retryText || team.unsentText,
                  );
                }}
              />
            ) : null}
            <ChatPendingFiles chatFiles={chatFiles} disabled={working} />
          </>
        }
        emptyLabel={loading || loadError ? ' ' : t('workspaceChat.composerEmpty')}
        composerLeading={
          <ChatControlsBar
            providers={providers}
            accounts={accounts}
            provider={provider}
            profile={profile}
            model={model}
            mode={mode}
            resolved={resolved}
            activeLabel={activeRunLabel}
            disabled={working}
            onProvider={handleProvider}
            onAccount={handleAccount}
            onModel={setModel}
            onModelDone={handleModelDone}
            onMode={handleMode}
            viaMaestro={viaMaestro}
            onMaestro={handleMaestro}
          />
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
              onRetry={() => void chat.retry(options)}
              onCancelUpload={uploading ? chatFiles.cancelUpload : undefined}
            />
          </>
        }
      />
    </div>
  );
};
