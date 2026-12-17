import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { MessageSquarePlus, Pencil, RotateCcw, Square, Trash2, Users } from 'lucide-react';
import { Button, ConfirmDialog, IconButton, Select, Spinner } from '../../design-system';
import {
  ConversationSurface,
  useNexusConversationRuntime,
  type NexusConversationEvent,
} from '../conversation';
import {
  nexus,
  type WorkspaceChatPromotion,
  type WorkspaceChatRunView,
  type WorkspaceChatSession,
  type WorkspaceChatTurn,
} from '../../nexus/api';
import { getWebSocketEndpoint } from '../../api';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { decodeTerminalSocketEnvelope } from '../../nexus/terminalProtocol';
import { ChatTeamProposalCard, type ChatTeamProposalCardProps } from './ChatTeamProposalCard';
import styles from './ChatSurface.module.scss';

export type ChatSurfaceProps = {
  projectId: string;
};

// A request for a team is a conversational imperative that names multiple
// agents/roles explicitly. Simple questions stay in the direct chat (no
// proposal): the team path is opt-in by language, never a hidden heuristic.
export function isTeamRequest(text: string): boolean {
  const normalized = text
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '');
  const namesTeam =
    /(equipe|team|colabor|colabora|outro agente|outros agentes|revisar a analise|revisar a analise|analise e a outro|analisar os testes e a outro|agentes trabalhando|orquestr|orquestra)/.test(
      normalized,
    );
  const mentionsTwoRoles = /(analis|revis|test|implement|pesquis|explor)/.test(normalized);
  return namesTeam && mentionsTwoRoles;
}

// statusKey maps the run state to the i18n suffix used in the header.
function statusKey(status: string): 'Queued' | 'Running' | 'Completed' | 'Failed' | 'Cancelled' {
  switch (status) {
    case 'QUEUED':
      return 'Queued';
    case 'COMPLETED':
      return 'Completed';
    case 'FAILED':
      return 'Failed';
    case 'CANCELLED':
      return 'Cancelled';
    default:
      return 'Running';
  }
}

function turnsToEvents(turns: readonly WorkspaceChatTurn[]): NexusConversationEvent[] {
  return turns.map((turn) => {
    let payload: Record<string, unknown> | undefined;
    if (turn.payload_json) {
      try {
        const parsed: unknown = JSON.parse(turn.payload_json);
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
          payload = parsed as Record<string, unknown>;
        }
      } catch {
        payload = undefined;
      }
    }
    return {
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
      // Attribution recorded by the backend (agent/provider/profile) — the UI
      // must show who answered, never fabricate it.
      payload,
      createdAt: turn.created_at,
      status: 'complete' as const,
    };
  });
}

/**
 * Durable project chat (Workspace Chat, Fase B). Threads and turns persist in
 * the Nexus store; sending a message delegates one headless CLI turn through
 * the canonical DelegateSingleTurn path and renders the provider output as
 * the assistant turn. No Maestro involvement, no fabricated output.
 */
export const ChatSurface: React.FC<ChatSurfaceProps> = ({ projectId }) => {
  const { t } = useTranslation();
  // Backup/rollback: team promotion is only offered when the Mission spine
  // (COMPOSER + FLOW + MISSIONS) is enabled on the server. Questions stay in
  // the direct chat; existing Missions remain accessible through their own
  // read APIs even when the flag is off.
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  // "Digite a pergunta" must be one Tab away, not a hunt: focus the composer
  // as soon as the surface is ready and no other field owns the focus.
  const shellRef = useRef<HTMLDivElement>(null);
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
        return list || [];
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
        return [];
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

  // A thread with an accepted run still in flight must reattach after a
  // reload/restart of the UI instead of looking idle: poll the real run by
  // id (the server reconciles orphans on startup and returns them as
  // CANCELLED, so this always terminates).
  const reattachedRef = useRef<string>('');
  useEffect(() => {
    if (loading) return;
    const running = sessions.find((session) => session.active_run);
    if (!running?.active_run) return;
    const key = `${running.id}:${running.active_run.id}`;
    if (reattachedRef.current === key) return;
    reattachedRef.current = key;
    setActiveId(running.id);
    setRunning(true);
    setActiveRun(running.active_run);
    setError('');
    void pollRunRef.current(running.id, running.active_run.id).finally(() => {
      setRunning(false);
      setActiveRun(null);
      setStreamingRuntimeId('');
      setLiveOutput('');
    });
  }, [loading, sessions]);

  useEffect(() => {
    let cancelled = false;
    void nexus
      .listProviderInstallations()
      .then((providers) => {
        if (cancelled) return;
        const installed = (providers || []).filter((prov) => prov.installed);
        setProviderOptions(
          installed.map((prov) => ({
            value: prov.id,
            label: prov.display_name || prov.id,
          })),
        );
      })
      .catch(() => {
        // Provider enumeration is optional chrome; the scheduler still works.
      });
    return () => {
      cancelled = true;
    };
  }, []);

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

  // Registered providers offered in the optional preference selector. The
  // backend still owns eligibility: an unavailable pick fails closed honestly.
  const [providerOptions, setProviderOptions] = useState<{ value: string; label: string }[]>([]);

  const [running, setRunning] = useState(false);
  const [activeRun, setActiveRun] = useState<WorkspaceChatRunView | null>(null);
  const pollRunRef = useRef<
    (sessionId: string, runId: string) => Promise<'COMPLETED' | 'FAILED' | 'CANCELLED' | 'TIMEOUT'>
  >(async () => 'FAILED');
  const [cancelling, setCancelling] = useState(false);
  // Live output preview while the run is executing: the backend persists the
  // provider runtime id as soon as the process launches; we attach to the
  // runtime's terminal stream read-only and show its bytes under the status
  // pill. This is observation only — input stays with the Terminal surface.
  const [streamingRuntimeId, setStreamingRuntimeId] = useState('');
  const [liveOutput, setLiveOutput] = useState('');
  // Text of the last request whose turn ended in failure, so the user can
  // retry the exact same prompt without retyping it.
  const [retryText, setRetryText] = useState('');
  // Optional provider preference for the next run ('' = let the scheduler
  // choose). The backend still validates eligibility and fails closed.
  const [preferProvider, setPreferProvider] = useState('');
  // Execution mode for the next run (review item 1): SAFE keeps write tasks
  // with the Lead (the honest refusal the user just saw); YOLO is the
  // explicit consent for the delegated specialist to modify files without
  // interactive approvals. The provider's YOLO contract is still verified
  // server-side and fails closed.
  const [executionMode, setExecutionMode] = useState<'SAFE' | 'YOLO'>('SAFE');
  // Delete confirmation: deletion cascades every turn of the thread, so it
  // must never happen from a single stray click.
  const [pendingDeleteId, setPendingDeleteId] = useState('');
  const [renamingId, setRenamingId] = useState('');
  const [renameValue, setRenameValue] = useState('');
  const pendingIdempotencyKey = useRef<string>('');
  // Team proposal (review step 4): the conversation is the control point. A
  // team request is proposed (roles/deps/limits/cost), approved or declined by
  // the user, then tracked by the real Mission state; nothing dispatches
  // before approval.
  const [teamProposal, setTeamProposal] = useState<{
    promotionId: string;
    goal: string;
    steps: ChatTeamProposalCardProps['steps'];
    limits?: Record<string, string>;
    cost?: { known: boolean; note?: string };
  } | null>(null);
  const [teamBusy, setTeamBusy] = useState(false);
  const [teamError, setTeamError] = useState('');
  const [promotion, setPromotion] = useState<WorkspaceChatPromotion | null>(null);
  const promotionKey = useRef<string>('');

  const appendTurn = useCallback((turn: WorkspaceChatTurn) => {
    setTurns((current) => [...current, turn]);
  }, []);

  // Live output preview (review item 3): while a run executes, its provider
  // runtime id appears in the run row; attaching to that runtime's terminal
  // stream shows the provider working instead of a static status line. The
  // socket is opened only while `running` and the accumulated bytes are
  // observation only — the persisted turn remains the single source of truth
  // for the final answer.
  const wsRef = useRef<WebSocket | null>(null);
  useEffect(() => {
    if (!running || !streamingRuntimeId) {
      if (wsRef.current) {
        try {
          wsRef.current.close();
        } catch {
          // ignore
        }
        wsRef.current = null;
      }
      return;
    }
    const ws = new WebSocket(
      getWebSocketEndpoint(`/api/v1/runtimes/${streamingRuntimeId}/terminal`),
    );
    wsRef.current = ws;
    let cancelled = false;
    ws.onmessage = (event) => {
      if (cancelled) return;
      const envelope = decodeTerminalSocketEnvelope(event.data);
      if (envelope.kind === 'invalid' || envelope.kind === 'frame') {
        // Control frames (lease, state) are not PTY bytes; the preview shows
        // output only.
        return;
      }
      const data = envelope.data;
      if (typeof data !== 'string' || !data) return;
      setLiveOutput((prev) => {
        // Bounded live buffer: the preview is a convenience window, not a
        // scrollback replacement — keep the last ~16 KiB.
        const next = prev + data;
        return next.length > 16384 ? next.slice(next.length - 16384) : next;
      });
    };
    ws.onclose = () => {
      if (!cancelled) wsRef.current = null;
    };
    ws.onerror = () => {
      // Preview failure never fails the turn: the run keeps its own transport.
    };
    return () => {
      cancelled = true;
      try {
        ws.close();
      } catch {
        // ignore
      }
      wsRef.current = null;
    };
  }, [running, streamingRuntimeId]);

  // Poll the run row until it reaches a terminal state, then reload the
  // thread turns so the ASSISTANT/SYSTEM outcome comes from the store.
  const pollRun = useCallback(
    async (
      sessionId: string,
      runId: string,
    ): Promise<'COMPLETED' | 'FAILED' | 'CANCELLED' | 'TIMEOUT'> => {
      const deadline = Date.now() + 11 * 60 * 1000;
      try {
        while (Date.now() < deadline) {
          await new Promise((resolve) => setTimeout(resolve, 1500));
          const run = await nexus.getWorkspaceChatRun(projectId, sessionId, runId);
          setActiveRun(run);
          // First time the runtime id shows up, start the live preview.
          if (run.runtime_id && run.runtime_id !== streamingRuntimeId) {
            setStreamingRuntimeId(run.runtime_id);
            setLiveOutput('');
          }
          if (run.status === 'COMPLETED' || run.status === 'FAILED' || run.status === 'CANCELLED') {
            if (run.status === 'FAILED') {
              setError(run.error || t('workspaceChat.runFailed'));
            }
            // Always reload from the store: the outcome (answer, error note or
            // cancellation) is persisted server-side, never fabricated here.
            const list = await nexus.listWorkspaceChatTurns(projectId, sessionId);
            setTurns(list || []);
            return run.status;
          }
        }
        setError(t('workspaceChat.runTimeout'));
        return 'TIMEOUT';
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
        return 'FAILED';
      }
    },
    [projectId, t, streamingRuntimeId],
  );
  pollRunRef.current = pollRun;

  const proposeTeam = useCallback(
    async (text: string) => {
      if (teamBusy) return;
      setTeamError('');
      setTeamBusy(true);
      try {
        let sessionId = activeId;
        if (!sessionId) {
          const session = await nexus.createWorkspaceChatSession(projectId);
          sessionId = session.id;
          setActiveId(sessionId);
          setSessions((current) => [session, ...current]);
          setTurns([]);
        }
        // The user message is persisted first so the thread shows the
        // request that the proposal answers; the proposal is not a reply yet.
        await nexus.appendWorkspaceChatTurn(projectId, sessionId, text);
        const list = await nexus.listWorkspaceChatTurns(projectId, sessionId);
        setTurns(list || []);
        promotionKey.current = promotionKey.current || `team_${crypto.randomUUID()}`;
        const result = await nexus.proposeWorkspaceChatTeam(
          projectId,
          sessionId,
          text,
          promotionKey.current,
          preferProvider || undefined,
        );
        setTeamProposal({
          promotionId: result.promotion.id,
          goal: text,
          steps: result.proposal.steps || [],
          limits: result.proposal.limits,
          cost: result.proposal.cost,
        });
      } catch (err) {
        setTeamError(err instanceof Error ? err.message : String(err));
      } finally {
        setTeamBusy(false);
      }
    },
    [activeId, projectId, teamBusy, preferProvider],
  );

  const approveTeam = useCallback(async () => {
    if (!teamProposal || !activeId || teamBusy) return;
    setTeamError('');
    setTeamBusy(true);
    try {
      const result = await nexus.approveWorkspaceChatTeam(
        projectId,
        activeId,
        teamProposal.promotionId,
        teamProposal.goal,
      );
      setPromotion(result);
      setTeamProposal(null);
      promotionKey.current = '';
      const list = await nexus.listWorkspaceChatTurns(projectId, activeId);
      setTurns(list || []);
    } catch (err) {
      setTeamError(err instanceof Error ? err.message : String(err));
    } finally {
      setTeamBusy(false);
    }
  }, [teamProposal, activeId, projectId, teamBusy]);

  const declineTeam = useCallback(async () => {
    if (!teamProposal || !activeId || teamBusy) return;
    setTeamError('');
    setTeamBusy(true);
    try {
      await nexus.cancelWorkspaceChatTeam(projectId, activeId, teamProposal.promotionId);
      setTeamProposal(null);
      promotionKey.current = '';
    } catch (err) {
      setTeamError(err instanceof Error ? err.message : String(err));
    } finally {
      setTeamBusy(false);
    }
  }, [teamProposal, activeId, projectId, teamBusy]);

  const cancelTeamRun = useCallback(async () => {
    if (!promotion || !activeId || teamBusy) return;
    setTeamError('');
    setTeamBusy(true);
    try {
      const result = await nexus.cancelWorkspaceChatTeam(projectId, activeId, promotion.id);
      setPromotion(result);
    } catch (err) {
      setTeamError(err instanceof Error ? err.message : String(err));
    } finally {
      setTeamBusy(false);
    }
  }, [promotion, activeId, projectId, teamBusy]);

  // Poll the sequential team record while it runs: the chat shows the real
  // status of each step from the server, never an inferred success.
  useEffect(() => {
    if (!promotion || !activeId) return;
    const terminal = ['COMPLETED', 'PARTIAL', 'FAILED', 'CANCELED'];
    if (terminal.includes(promotion.status.toUpperCase())) return;
    let cancelled = false;
    const timer = window.setInterval(() => {
      void nexus
        .getWorkspaceChatTeamPromotion(projectId, activeId, promotion.id)
        .then((fresh) => {
          if (cancelled) return;
          setPromotion(fresh);
          if (terminal.includes((fresh.status || '').toUpperCase())) {
            void nexus.listWorkspaceChatTurns(projectId, activeId).then((list) => {
              if (!cancelled) setTurns(list || []);
            });
          }
        })
        .catch(() => undefined);
    }, 1500);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [promotion, activeId, projectId]);

  const onSend = useCallback(
    async ({ text, direct }: { text: string; direct?: boolean }) => {
      if (running || teamBusy) return;
      if (!direct && COMPOSER_FLOW_ENABLED && isTeamRequest(text)) {
        await proposeTeam(text);
        return;
      }
      setError('');
      setRetryText('');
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
          preferProvider || undefined,
          undefined,
          executionMode,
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
        const outcome = await pollRun(sessionId, run.id);
        setRetryText(outcome === 'COMPLETED' ? '' : text);
      } catch (err) {
        // A 409 carries the run already active in this thread: reattach to it
        // instead of reporting a cryptic failure the user cannot act on.
        const payload =
          err && typeof err === 'object' && 'payload' in err
            ? ((err as { payload?: { active_run?: WorkspaceChatRunView } }).payload ?? {})
            : {};
        if (payload.active_run) {
          const activeSessionId =
            activeId ||
            (await nexus.listWorkspaceChatSessions(projectId)).find(
              (candidate) => candidate.active_run?.id === payload.active_run?.id,
            )?.id ||
            '';
          setActiveRun(payload.active_run);
          setRunning(true);
          const outcome = activeSessionId
            ? await pollRun(activeSessionId, payload.active_run.id)
            : 'FAILED';
          setRetryText(outcome === 'COMPLETED' ? '' : text);
          return;
        }
        setError(err instanceof Error ? err.message : String(err));
        setRetryText(text);
      } finally {
        setRunning(false);
        setActiveRun(null);
        setStreamingRuntimeId('');
        setLiveOutput('');
      }
    },
    [
      activeId,
      projectId,
      running,
      teamBusy,
      COMPOSER_FLOW_ENABLED,
      proposeTeam,
      appendTurn,
      pollRun,
      preferProvider,
      executionMode,
    ],
  );

  const continueTeamAlone = useCallback(async () => {
    if (!teamProposal || !activeId || teamBusy) return;
    const goal = teamProposal.goal;
    setTeamError('');
    setTeamBusy(true);
    try {
      // Refusing the team proposal never starts a Mission. Continuing alone
      // runs the same request in the direct chat path (Lead only).
      await nexus.cancelWorkspaceChatTeam(projectId, activeId, teamProposal.promotionId);
      setTeamProposal(null);
      promotionKey.current = '';
      setTeamBusy(false);
      await onSend({ text: goal, direct: true });
    } catch (err) {
      setTeamError(err instanceof Error ? err.message : String(err));
      setTeamBusy(false);
    }
  }, [teamProposal, activeId, projectId, teamBusy, onSend]);

  // Cancel is explicit and server-authoritative: the endpoint stops the
  // delegated runtime and the poll then reloads the persisted outcome.
  const cancelRun = useCallback(async () => {
    const run = activeRun;
    if (!run || cancelling) return;
    setCancelling(true);
    try {
      const next = await nexus.cancelWorkspaceChatRun(projectId, run.session_id, run.id);
      setActiveRun(next);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setCancelling(false);
    }
  }, [activeRun, cancelling, projectId]);

  const runtime = useNexusConversationRuntime({
    events: useMemo(() => turnsToEvents(turns), [turns]),
    isDisabled: running || teamBusy,
    isRunning: running || teamBusy,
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
        if (id === activeId) {
          setTurns([]);
          setActiveId('');
        }
        await refreshSessions();
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [activeId, projectId, refreshSessions],
  );

  const renameThread = useCallback(
    async (id: string, title: string) => {
      const next = title.trim();
      if (!next) return;
      try {
        await nexus.renameWorkspaceChatSession(projectId, id, next);
        await refreshSessions();
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    },
    [projectId, refreshSessions],
  );

  useEffect(() => {
    if (loading) return;
    const root = shellRef.current;
    if (!root) return;
    const active = document.activeElement;
    if (active && active !== document.body && root.contains(active)) return;
    const input = root.querySelector<HTMLElement>(
      'textarea:not([disabled]), [contenteditable="true"]',
    );
    input?.focus({ preventScroll: true });
  }, [loading, activeId]);

  if (loading) {
    return (
      <div className={styles.shell} ref={shellRef}>
        <Spinner label={t('workspaceChat.loading')} />
      </div>
    );
  }

  return (
    <div className={styles.shell} data-workspace-chat="v1" ref={shellRef}>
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
              {renamingId === session.id ? (
                <form
                  className={styles.renameForm}
                  onSubmit={(event) => {
                    event.preventDefault();
                    const value = renameValue;
                    setRenamingId('');
                    void renameThread(session.id, value);
                  }}
                >
                  <input
                    autoFocus
                    className={styles.renameInput}
                    value={renameValue}
                    onChange={(e) => setRenameValue(e.target.value)}
                    onBlur={() => setRenamingId('')}
                    aria-label={t('workspaceChat.renameThread')}
                  />
                </form>
              ) : (
                <button
                  type="button"
                  className={styles.item}
                  onClick={() => setActiveId(session.id)}
                  aria-current={session.id === activeId || undefined}
                >
                  <span className={styles.title}>
                    {session.title || t('workspaceChat.untitled')}
                  </span>
                  <IconButton
                    label={t('workspaceChat.renameThread')}
                    onClick={(event) => {
                      event.stopPropagation();
                      setRenameValue(session.title || '');
                      setRenamingId(session.id);
                    }}
                  >
                    <Pencil aria-hidden />
                  </IconButton>
                  <IconButton
                    label={t('workspaceChat.deleteThread')}
                    onClick={(event) => {
                      event.stopPropagation();
                      setPendingDeleteId(session.id);
                    }}
                  >
                    <Trash2 aria-hidden />
                  </IconButton>
                </button>
              )}
            </li>
          ))}
        </ul>
      </aside>
      <ConfirmDialog
        open={pendingDeleteId !== ''}
        title={t('workspaceChat.deleteThread')}
        description={t('workspaceChat.deleteConfirm')}
        confirmLabel={t('workspaceChat.deleteThread')}
        tone="danger"
        onConfirm={() => {
          const id = pendingDeleteId;
          setPendingDeleteId('');
          void removeThread(id);
        }}
        onCancel={() => setPendingDeleteId('')}
      />
      <div className={styles.conversation} data-tour="chat-composer">
        {error ? (
          <div className={styles.errorBlock} role="alert">
            <p className={styles.error}>{error}</p>
            {/SAFE|no eligible registered resource|not registered/i.test(error) ? (
              <p className={styles.errorHint}>{t('workspaceChat.preflightHint')}</p>
            ) : null}
          </div>
        ) : null}
        <div className={styles.chatControls}>
          <Select
            value={preferProvider}
            onChange={setPreferProvider}
            aria-label={t('workspaceChat.providerPreference')}
            options={[{ value: '', label: t('workspaceChat.providerAuto') }, ...providerOptions]}
          />
          <Select
            value={executionMode}
            onChange={(value) => setExecutionMode(value === 'YOLO' ? 'YOLO' : 'SAFE')}
            aria-label={t('workspaceChat.executionMode')}
            options={[
              { value: 'SAFE', label: t('workspaceChat.executionSafe') },
              { value: 'YOLO', label: t('workspaceChat.executionYolo') },
            ]}
          />
        </div>
        <ConversationSurface
          runtime={runtime}
          emptyLabel={t('workspaceChat.composerEmpty')}
          header={
            <>
              {teamProposal ? (
                <ChatTeamProposalCard
                  goal={teamProposal.goal}
                  busy={teamBusy}
                  error={teamError}
                  steps={teamProposal.steps}
                  limits={teamProposal.limits}
                  cost={teamProposal.cost}
                  onApprove={() => void approveTeam()}
                  onDecline={() => void declineTeam()}
                  onContinueAlone={() => void continueTeamAlone()}
                />
              ) : null}
              {promotion ? (
                <div
                  className={styles.teamTracker}
                  role="status"
                  data-status={promotion.status}
                  data-tour="chat-team-tracker"
                >
                  <Users size={14} aria-hidden="true" />
                  <span className={styles.teamTrackerText}>
                    {promotion.status === 'RUNNING' || promotion.status === 'PREPARED'
                      ? t('workspaceChat.teamRunningSimple', {
                          done: (promotion.steps || []).filter((s) => s.status === 'DONE').length,
                          total: (promotion.steps || []).length,
                        })
                      : promotion.status === 'FAILED'
                        ? t('workspaceChat.teamRejected', { error: promotion.error || '' })
                        : promotion.status === 'PARTIAL'
                          ? t('workspaceChat.teamPartial', {
                              done: (promotion.steps || []).filter((s) => s.status === 'DONE')
                                .length,
                              total: (promotion.steps || []).length,
                            })
                          : t('workspaceChat.teamDone', { state: promotion.status })}
                  </span>
                  {promotion.status === 'RUNNING' ? (
                    <Button
                      type="button"
                      tone="ghost"
                      size="sm"
                      disabled={teamBusy}
                      onClick={() => void cancelTeamRun()}
                    >
                      {t('workspaceChat.teamCancel')}
                    </Button>
                  ) : null}
                  {(promotion.steps || []).length > 0 ? (
                    <span className={styles.teamTrackerSteps}>
                      {(promotion.steps || [])
                        .map((step) => `${step.title}: ${step.status}`)
                        .join(' · ')}
                    </span>
                  ) : null}
                  {teamError ? (
                    <span className={styles.errorHint} role="alert">
                      {teamError}
                    </span>
                  ) : null}
                  <Button type="button" tone="ghost" size="sm" onClick={() => setPromotion(null)}>
                    {t('workspaceChat.teamDismiss')}
                  </Button>
                </div>
              ) : null}
              {activeRun ? (
                <div className={styles.runStatus} data-status={activeRun.status} role="status">
                  <span className={styles.runStatusText}>
                    {t('workspaceChat.runStatus', {
                      provider: activeRun.provider || t('workspaceChat.unknownProvider'),
                      status: t(`workspaceChat.status${statusKey(activeRun.status)}`),
                    })}
                  </span>
                  {activeRun.status === 'QUEUED' || activeRun.status === 'RUNNING' ? (
                    <Button
                      type="button"
                      tone="ghost"
                      size="sm"
                      onClick={() => void cancelRun()}
                      disabled={cancelling}
                    >
                      <Square aria-hidden />
                      {cancelling ? t('workspaceChat.cancelling') : t('workspaceChat.cancelRun')}
                    </Button>
                  ) : null}
                  {running && liveOutput ? (
                    <pre className={styles.livePreview} aria-label={t('workspaceChat.livePreview')}>
                      {liveOutput}
                    </pre>
                  ) : null}
                </div>
              ) : retryText ? (
                <div className={styles.runStatus} data-status="FAILED" role="status">
                  <span className={styles.runStatusText}>{t('workspaceChat.retryHint')}</span>
                  <Button
                    type="button"
                    tone="ghost"
                    size="sm"
                    onClick={() => {
                      const text = retryText;
                      setRetryText('');
                      void onSend({ text });
                    }}
                    disabled={running}
                  >
                    <RotateCcw aria-hidden />
                    {t('workspaceChat.retry')}
                  </Button>
                </div>
              ) : null}
            </>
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
