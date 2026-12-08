import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { api, NexusRequestError } from '../../api';
import { Button, InlineAlert, Select } from '../../design-system';
import { ConversationSurface, useNexusConversationRuntime } from '../conversation';
import {
  workspaceChatAPI,
  type PreparedWorkspaceTurn,
  type WorkspaceChatSession,
  type WorkspaceChatState,
  type WorkspaceChatTurn,
} from './api';
import { mergeWorkspaceChatTurns, workspaceChatEvents } from './history';
import styles from './WorkspaceChatSurface.module.scss';

const errorMessage = (error: unknown) => (error instanceof Error ? error.message : String(error));

const pendingKey = (projectId: string, sessionId: string) =>
  `nexus.workspace-chat.pending.${projectId}.${sessionId}`;

// Store only the opaque turn ID, never prompts, responses or credentials.
// Retain it across reloads if the admission acknowledgement was lost.
function readPending(projectId: string, sessionId: string): string {
  try {
    return localStorage.getItem(pendingKey(projectId, sessionId)) || '';
  } catch {
    return '';
  }
}

function savePending(projectId: string, sessionId: string, turnId: string) {
  try {
    const key = pendingKey(projectId, sessionId);
    if (turnId) localStorage.setItem(key, turnId);
    else localStorage.removeItem(key);
  } catch {
    // The SQLite reservation is still authoritative.
  }
}

function preparedTurn(turn?: WorkspaceChatTurn): PreparedWorkspaceTurn | null {
  if (!turn) return null;
  try {
    const p = JSON.parse(turn.prepared_json || 'null') as PreparedWorkspaceTurn | null;
    if (!p || p.schemaVersion !== 1 || p.turnId !== turn.turn_id ||
        p.sessionId !== turn.session_id || p.dispatchAllowed !== false ||
        !Array.isArray(p.skills) || !Number.isFinite(p.contextBudget) ||
        !Number.isFinite(p.estimatedSkillTokens)) return null;
    return p;
  } catch {
    return null;
  }
}

/** Local-validation surface. Native turns are owned by SessionHost and Maestro.
 * Poll durable outcomes; never retry a request with an uncertain acknowledgement.
 */
export function WorkspaceChatSurface({ projectId }: { projectId: string }) {
  const { t } = useTranslation();
  const [sessions, setSessions] = useState<WorkspaceChatSession[]>([]);
  const [sessionId, setSessionId] = useState('');
  const [turns, setTurns] = useState<WorkspaceChatTurn[]>([]);
  const [cursor, setCursor] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [profiles, setProfiles] = useState<string[]>([]);
  const [profile, setProfile] = useState('');
  const [state, setState] = useState<WorkspaceChatState | null>(null);
  const [pendingId, setPendingId] = useState('');
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [inspectorOpen, setInspectorOpen] = useState(false);
  const [refresh, setRefresh] = useState(0);
  const actionRef = useRef<AbortController | null>(null);
  const sendLock = useRef(false);
  const cancelRef = useRef<AbortController | null>(null);
  const alive = useRef(true);

  useEffect(() => {
    alive.current = true;
    const controller = new AbortController();
    setLoading(true);
    void Promise.all([workspaceChatAPI.list(projectId, controller.signal), api.getProfiles()])
      .then(([{ sessions: items }, registered]) => {
        if (controller.signal.aborted) return;
        setSessions(items);
        setSessionId(items[0]?.id || '');
        setProfiles(registered.filter((item) => item.provider === 'opencode' && item.authenticated)
          .map((item) => item.name).sort());
      })
      .catch((err: unknown) => {
        if (!controller.signal.aborted) setError(errorMessage(err));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => {
      alive.current = false;
      controller.abort();
      actionRef.current?.abort();
    };
  }, [projectId]);

  useEffect(() => {
    const controller = new AbortController();
    setTurns([]);
    setCursor(0);
    setHasMore(false);
    setState(null);
    setProfile('');
    setPendingId(sessionId ? readPending(projectId, sessionId) : '');
    if (!sessionId) return () => controller.abort();
    setLoading(true);
    void Promise.all([
      workspaceChatAPI.history(projectId, sessionId, 0, controller.signal),
      workspaceChatAPI.state(projectId, sessionId, controller.signal),
    ]).then(([page, head]) => {
      if (controller.signal.aborted) return;
      setTurns(mergeWorkspaceChatTurns(page.turns, head.latest ? [head.latest] : []));
      setCursor(page.next_cursor);
      setHasMore(page.turns.length === 100);
      setState(head);
      setProfile(head.profile);
      if (head.latest?.outcome === 'pending' && !readPending(projectId, sessionId)) {
        savePending(projectId, sessionId, head.latest.turn_id);
        setPendingId(head.latest.turn_id);
      }
    }).catch((err: unknown) => {
      if (!controller.signal.aborted) setError(errorMessage(err));
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [projectId, sessionId, refresh]);

  useEffect(() => () => {
    cancelRef.current?.abort();
    cancelRef.current = null;
  }, [projectId, sessionId]);

  // Poll the exact turn after admission. A missing row after a lost ACK is
  // not proof that dispatch failed. Never send a second request here.
  useEffect(() => {
    if (!sessionId || !pendingId || sending || loading) return;
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    const startedAt = Date.now();
    const poll = async () => {
      try {
        const turn = await workspaceChatAPI.turn(projectId, sessionId, pendingId, controller.signal);
        if (controller.signal.aborted) return;
        setTurns((previous) => mergeWorkspaceChatTurns(previous, [turn]));
        setState((previous) => previous ? {
          ...previous,
          latest: turn,
          send_enabled: previous.send_enabled && turn.outcome !== 'unverified',
          reason: turn.outcome === 'unverified' ? 'turn_reconciliation_required' : previous.reason,
        } : previous);
        if (turn.outcome !== 'pending') {
          savePending(projectId, sessionId, '');
          setPendingId('');
          if (turn.outcome !== 'unverified') setError('');
          return;
        }
      } catch (err) {
        if (controller.signal.aborted) return;
        if (!(err instanceof NexusRequestError && err.status === 404)) setError(errorMessage(err));
      }
      if (controller.signal.aborted) return;
      const elapsed = Date.now() - startedAt;
      if (elapsed >= 11 * 60 * 1000) {
        setError(t('workspaceChat.pollPaused', 'Status polling paused. Refresh status to reconcile this turn; do not resend.'));
        return;
      }
      timer = setTimeout(() => void poll(), elapsed < 30000 ? 2000 : 5000);
    };
    void poll();
    return () => {
      controller.abort();
      if (timer) clearTimeout(timer);
    };
  }, [projectId, sessionId, pendingId, sending, loading, t]);

  const create = async () => {
    if (busy || sending) return;
    setBusy(true);
    setError('');
    try {
      const chat = await workspaceChatAPI.create(projectId, t('workspaceChat.newTitle', 'New chat'));
      if (!alive.current) return;
      setSessions((previous) => [chat, ...previous]);
      setSessionId(chat.id);
    } catch (err) {
      if (alive.current) setError(errorMessage(err));
    } finally {
      if (alive.current) setBusy(false);
    }
  };

  const loadMore = async () => {
    if (!sessionId || busy || sending) return;
    const controller = new AbortController();
    actionRef.current = controller;
    setBusy(true);
    setError('');
    try {
      const page = await workspaceChatAPI.history(projectId, sessionId, cursor, controller.signal);
      if (controller.signal.aborted) return;
      setTurns((previous) => mergeWorkspaceChatTurns(previous, page.turns));
      setCursor(page.next_cursor);
      setHasMore(page.turns.length === 100);
    } catch (err) {
      if (!controller.signal.aborted) setError(errorMessage(err));
    } finally {
      if (!controller.signal.aborted) setBusy(false);
    }
  };

  const blocked = !state?.send_enabled || state.latest?.outcome === 'unverified' ||
    state.latest?.outcome === 'pending';
  const send = async ({ text }: { text: string }) => {
    if (!sessionId || !profile || pendingId || blocked || busy || loading || sendLock.current) return;
    if (!text.trim() || new TextEncoder().encode(text).byteLength > 8192) {
      setError(t('workspaceChat.invalidPrompt', 'Enter a message of up to 8 KiB.'));
      return;
    }
    sendLock.current = true;
    const turnId = crypto.randomUUID();
    const controller = new AbortController();
    actionRef.current = controller;
    savePending(projectId, sessionId, turnId);
    setPendingId(turnId);
    setSending(true);
    setError('');
    try {
      const result = await workspaceChatAPI.send(projectId, sessionId, turnId, profile, text, controller.signal);
      if (controller.signal.aborted) return;
      if (result.turn_id !== turnId || result.session_id !== sessionId || !result.reserved) {
        setError(t('workspaceChat.uncertain', 'Admission uncertain. Checking the same turn; do not resend.'));
      } else {
        setState((previous) => previous ? { ...previous, profile } : previous);
      }
    } catch (err) {
      if (controller.signal.aborted) return;
      if (err instanceof NexusRequestError && err.code === 'WORKSPACE_CHAT_NOT_DISPATCHED') {
        savePending(projectId, sessionId, '');
        setPendingId('');
        setRefresh((n) => n + 1);
      }
      setError(errorMessage(err));
    } finally {
      sendLock.current = false;
      if (!controller.signal.aborted) setSending(false);
    }
  };

  // Cancellation is available only after observing the durable pending turn.
  // Acknowledging the request is not proof of a cancelled native outcome.
  const canCancel = Boolean(pendingId && state?.latest?.turn_id === pendingId &&
    state.latest.outcome === 'pending');
  const cancelTurn = async () => {
    if (!canCancel || cancelRef.current) return;
    const controller = new AbortController();
    cancelRef.current = controller;
    try {
      const result = await workspaceChatAPI.cancel(projectId, sessionId, pendingId, controller.signal);
      if (!controller.signal.aborted && alive.current && (result.turn_id !== pendingId || !result.cancel_requested)) {
        setError(t('workspaceChat.uncertainCancel', 'Cancellation not confirmed. Checking the same turn.'));
      }
    } catch (err) {
      if (!controller.signal.aborted && alive.current) setError(errorMessage(err));
    } finally {
      if (cancelRef.current === controller) cancelRef.current = null;
    }
  };

  const latest = turns[turns.length - 1];
  const prepared = useMemo(() => preparedTurn(latest), [latest]);
  const events = useMemo(() => workspaceChatEvents(turns), [turns]);
  const runtime = useNexusConversationRuntime({
    events,
    isRunning: sending || Boolean(pendingId),
    isDisabled: loading || busy || blocked || !sessionId || !profile || Boolean(pendingId),
    onSend: send,
    onCancel: canCancel ? cancelTurn : undefined,
  });

  const inspector = prepared ? (
    <section className={styles.details}>
      <strong>{t('workspaceChat.routing', 'Maestro routing')}</strong>
      <dl>
        <dt>{t('workspaceChat.provider', 'Provider')}</dt>
        <dd>{prepared.provider}</dd>
        <dt>{t('workspaceChat.complexity', 'Complexity')}</dt>
        <dd>{prepared.complexity}</dd>
        <dt>{t('workspaceChat.contextBudget', 'Context budget')}</dt>
        <dd>{prepared.contextBudget.toLocaleString()}</dd>
        <dt>{t('workspaceChat.skillTokens', 'Estimated skill tokens')}</dt>
        <dd>{prepared.estimatedSkillTokens.toLocaleString()}</dd>
        <dt>{t('workspaceChat.outcome', 'Native outcome')}</dt>
        <dd>{latest?.outcome}</dd>
      </dl>
      <strong>{t('workspaceChat.skills', 'Selected skills')}</strong>
      <ul>{prepared.skills.map((skill) => <li key={skill}>{skill}</li>)}</ul>
      {!prepared.skills.length && <p>{t('workspaceChat.noSkills', 'No additional skills selected.')}</p>}
      <p>{t('workspaceChat.estimateOnly', 'Preparation estimates, not observed token consumption or proof of skill application.')}</p>
    </section>
  ) : undefined;

  const choices = state?.profile && !profiles.includes(state.profile)
    ? [state.profile, ...profiles] : profiles;

  return (
    <ConversationSurface
      runtime={runtime}
      loading={loading}
      error={error}
      emptyLabel={t('workspaceChat.empty', 'Choose a conversation and OpenCode profile to start.')}
      inspector={inspector}
      inspectorOpen={inspectorOpen}
      onToggleInspector={() => setInspectorOpen((value) => !value)}
      header={
        <header className={styles.header}>
          <div className={styles.toolbar}>
            <Select
              aria-label={t('workspaceChat.session', 'Conversation')}
              value={sessionId}
              onChange={(id) => { setError(''); setSessionId(id); }}
              disabled={loading || busy || sending || !sessions.length}
              options={[
                { value: '', label: t('workspaceChat.select', 'Select conversation') },
                ...sessions.map((chat) => ({ value: chat.id, label: chat.title })),
              ]}
            />
            <Button disabled={loading || busy || sending} onClick={() => void create()}>
              {t('workspaceChat.newTitle', 'New chat')}
            </Button>
            {hasMore && (
              <Button disabled={loading || busy || sending} onClick={() => void loadMore()}>
                {t('workspaceChat.more', 'Load more')}
              </Button>
            )}
            <Button disabled={!sessionId || loading || busy || sending} onClick={() => {
              setError('');
              setRefresh((n) => n + 1);
            }}>
              {t('workspaceChat.refresh', 'Refresh status')}
            </Button>
          </div>
          <div className={styles.toolbar}>
            <span>OpenCode ACP · Maestro</span>
            <Select
              aria-label={t('workspaceChat.profile', 'OpenCode profile')}
              value={profile}
              onChange={setProfile}
              disabled={loading || busy || sending || Boolean(pendingId) || Boolean(state?.profile)}
              options={[
                { value: '', label: t('workspaceChat.chooseProfile', 'Choose profile') },
                ...choices.map((name) => ({ value: name, label: name })),
              ]}
            />
          </div>
          <InlineAlert tone="info">
            {t('workspaceChat.localValidation', 'Experimental local validation. Partial native responses are displayed after safe persistence.')}
          </InlineAlert>
          {state && !state.send_enabled && (
            <InlineAlert tone="warning">
              {t(`workspaceChat.reason.${state.reason}`, state.reason || 'Execution unavailable')}
            </InlineAlert>
          )}
          {pendingId && (
            <InlineAlert tone="info">
              {t('workspaceChat.pending', 'Checking the admitted or uncertain turn. Do not resend.')} · {pendingId}
            </InlineAlert>
          )}
        </header>
      }
    />
  );
}
