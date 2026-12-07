import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Select, Textarea } from '../../design-system';
import { ConversationSurface, useNexusConversationRuntime } from '../conversation';
import {
  workspaceChatAPI,
  type PreparedWorkspaceTurn,
  type WorkspaceChatSession,
  type WorkspaceChatTurn,
} from './api';
import { workspaceChatEvents } from './history';
import styles from './WorkspaceChatSurface.module.scss';

const errorMessage = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** First operational surface: durable history and real Maestro preview.
 * No native provider dispatch until SessionHost admission is wired.
 */
export function WorkspaceChatSurface({ projectId }: { projectId: string }) {
  const { t } = useTranslation();
  const [sessions, setSessions] = useState<WorkspaceChatSession[]>([]);
  const [sessionId, setSessionId] = useState('');
  const [turns, setTurns] = useState<WorkspaceChatTurn[]>([]);
  const [cursor, setCursor] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [prompt, setPrompt] = useState('');
  const [prepared, setPrepared] = useState<PreparedWorkspaceTurn | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [inspectorOpen, setInspectorOpen] = useState(false);
  const requestRef = useRef<AbortController | null>(null);
  const alive = useRef(true);

  useEffect(() => {
    alive.current = true;
    const controller = new AbortController();
    setLoading(true);
    void workspaceChatAPI
      .list(projectId, controller.signal)
      .then(({ sessions: items }) => {
        if (controller.signal.aborted) return;
        setSessions(items);
        setSessionId(items[0]?.id || '');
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
      requestRef.current?.abort();
    };
  }, [projectId]);

  useEffect(() => {
    const controller = new AbortController();
    setTurns([]);
    setCursor(0);
    setHasMore(false);
    setPrepared(null);
    setPrompt('');
    if (!sessionId) return () => controller.abort();
    setLoading(true);
    void workspaceChatAPI
      .history(projectId, sessionId, 0, controller.signal)
      .then(({ turns: items, next_cursor }) => {
        if (controller.signal.aborted) return;
        setTurns(items);
        setCursor(next_cursor);
        setHasMore(items.length === 100);
      })
      .catch((err: unknown) => {
        if (!controller.signal.aborted) setError(errorMessage(err));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [projectId, sessionId]);

  const events = useMemo(() => workspaceChatEvents(turns), [turns]);
  const runtime = useNexusConversationRuntime({
    events,
    isDisabled: true,
    onSend: () => {},
  });

  const create = async () => {
    setBusy(true);
    setError('');
    try {
      const chat = await workspaceChatAPI.create(
        projectId,
        t('workspaceChat.newTitle', 'New chat'),
      );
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
    if (!sessionId || busy) return;
    const controller = new AbortController();
    requestRef.current = controller;
    setBusy(true);
    setError('');
    try {
      const page = await workspaceChatAPI.history(projectId, sessionId, cursor, controller.signal);
      if (controller.signal.aborted) return;
      setTurns((previous) => [...previous, ...page.turns]);
      setCursor(page.next_cursor);
      setHasMore(page.turns.length === 100);
    } catch (err) {
      if (!controller.signal.aborted) setError(errorMessage(err));
    } finally {
      if (!controller.signal.aborted) setBusy(false);
    }
  };

  const prepare = async () => {
    if (!sessionId || busy || !prompt.trim()) return;
    const controller = new AbortController();
    requestRef.current = controller;
    setBusy(true);
    setError('');
    setPrepared(null);
    try {
      const result = await workspaceChatAPI.prepare(
        projectId,
        sessionId,
        prompt.trim(),
        controller.signal,
      );
      if (controller.signal.aborted) return;
      if (result.sessionId !== sessionId || result.dispatchAllowed !== false) {
        throw new Error(t('workspaceChat.invalidPreview', 'Invalid Maestro preview'));
      }
      setPrepared(result);
      setInspectorOpen(true);
    } catch (err) {
      if (!controller.signal.aborted) setError(errorMessage(err));
    } finally {
      if (!controller.signal.aborted) setBusy(false);
    }
  };

  const inspector = prepared ? (
    <section className={styles.details}>
      <strong>{t('workspaceChat.routing', 'Maestro routing preview')}</strong>
      <dl>
        <dt>{t('workspaceChat.provider', 'Provider')}</dt>
        <dd>{prepared.provider}</dd>
        <dt>{t('workspaceChat.complexity', 'Complexity')}</dt>
        <dd>{prepared.complexity}</dd>
        <dt>{t('workspaceChat.contextBudget', 'Context budget')}</dt>
        <dd>{prepared.contextBudget.toLocaleString()}</dd>
        <dt>{t('workspaceChat.skillTokens', 'Estimated skill tokens')}</dt>
        <dd>{prepared.estimatedSkillTokens.toLocaleString()}</dd>
      </dl>
      {prepared.estimatedContextOverBudget && (
        <InlineAlert tone="warning">
          {t('workspaceChat.overBudget', 'The estimated context exceeds the Maestro budget.')}
        </InlineAlert>
      )}
      <strong>{t('workspaceChat.skills', 'Selected skills')}</strong>
      <ul>
        {prepared.skills.map((skill) => (
          <li key={skill}>{skill}</li>
        ))}
      </ul>
      {!prepared.skills.length && (
        <p>{t('workspaceChat.noSkills', 'No additional skills selected.')}</p>
      )}
      <p>{t('workspaceChat.notExecuted', 'Preview only. No model was invoked.')}</p>
    </section>
  ) : undefined;

  return (
    <ConversationSurface
      runtime={runtime}
      hideComposer
      loading={loading}
      error={error}
      emptyLabel={t('workspaceChat.empty', 'No executed turns in this conversation.')}
      inspector={inspector}
      inspectorOpen={inspectorOpen}
      onToggleInspector={() => setInspectorOpen((value) => !value)}
      header={
        <header className={styles.header}>
          <div className={styles.toolbar}>
            <Select
              aria-label={t('workspaceChat.session', 'Conversation')}
              value={sessionId}
              onChange={(id) => {
                setError('');
                setSessionId(id);
              }}
              disabled={loading || busy || !sessions.length}
              options={[
                { value: '', label: t('workspaceChat.select', 'Select conversation') },
                ...sessions.map((chat) => ({ value: chat.id, label: chat.title })),
              ]}
            />
            <Button disabled={loading || busy} onClick={() => void create()}>
              {t('workspaceChat.newTitle', 'New chat')}
            </Button>
            {hasMore && (
              <Button disabled={loading || busy} onClick={() => void loadMore()}>
                {t('workspaceChat.more', 'Load more')}
              </Button>
            )}
          </div>
          <InlineAlert tone="info">
            {t(
              'workspaceChat.previewOnly',
              'Local validation: history and Maestro preparation are available. Native model execution is not enabled yet.',
            )}
          </InlineAlert>
        </header>
      }
      footer={
        <form
          className={styles.preview}
          onSubmit={(event) => {
            event.preventDefault();
            void prepare();
          }}
        >
          <Textarea
            aria-label={t('workspaceChat.prompt', 'Prompt for preparation')}
            placeholder={t('workspaceChat.prompt', 'Prompt for preparation')}
            value={prompt}
            onChange={(value) => {
              setPrompt(value);
              setPrepared(null);
            }}
            maxLength={16384}
            rows={3}
            disabled={!sessionId || busy || loading}
          />
          <div className={styles.toolbar}>
            <span>OpenCode ACP · Maestro</span>
            <Button
              type="submit"
              tone="brand"
              disabled={!sessionId || !prompt.trim() || busy || loading}
            >
              {busy
                ? t('common.loading', 'Loading…')
                : t('workspaceChat.prepare', 'Prepare with Maestro')}
            </Button>
          </div>
        </form>
      }
    />
  );
}
