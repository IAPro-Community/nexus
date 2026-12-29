import React from 'react';
import { useTranslation } from 'react-i18next';
import { MessageCircle, ChevronDown, ChevronUp } from 'lucide-react';
import { nexus } from '../../nexus/api';
import type {
  NexActionProposal,
  NexAssistantOverview,
  NexAssistantSuggestion,
  NexChatTurn,
} from './nexAssistantTypes';
import {
  readNexAssistantPreferences,
  saveNexAssistantPreferences,
} from './nexAssistantPreferences';
import { NexProactivityControls } from './NexProactivityControls';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { NexAssistantActions } from './NexAssistantActions';
import styles from './NexAssistantPanel.module.scss';

export interface NexAssistantPanelProps {
  projectId?: string;
  revision?: string;
  privacyMode?: boolean;
  onOpenMissions?: () => void;
  onOpenAgents?: () => void;
  onOpenUsage?: () => void;
  onOpenNexus?: () => void;
  onOpenSettings?: () => void;
  onOpenNewAgent?: () => void;
}

export function normalizeNexConversationTurns(turns: unknown): NexChatTurn[] {
  if (!Array.isArray(turns)) return [];
  return turns.flatMap((turn): NexChatTurn[] => {
    if (!turn || typeof turn !== 'object') return [];
    const candidate = turn as { role?: unknown; content?: unknown };
    if (
      (candidate.role !== 'user' && candidate.role !== 'assistant') ||
      typeof candidate.content !== 'string'
    ) {
      return [];
    }
    return [{ role: candidate.role, content: candidate.content }];
  });
}

/**
 * Separate from HUD operational presentation: conversations never mutate
 * missions, capacity, agent state, or the character's canonical mood.
 * Persisted history is opt-in and stored by Nexus Core in SQLite, never in
 * the browser localStorage or Maestro's semantic project memory.
 */
export const NexAssistantPanel: React.FC<NexAssistantPanelProps> = ({
  projectId,
  revision,
  privacyMode = false,
  onOpenMissions,
  onOpenAgents,
  onOpenUsage,
  onOpenNexus,
  onOpenSettings,
  onOpenNewAgent,
}) => {
  const { NEX_PROACTIVITY_ENABLED } = useOptionalFeatures();
  const { t } = useTranslation();
  const [expanded, setExpanded] = React.useState(false);
  const [overview, setOverview] = React.useState<NexAssistantOverview | null>(null);
  const [showOverviewSuggestions, setShowOverviewSuggestions] = React.useState(
    () => readNexAssistantPreferences().mode === 'contextual',
  );
  const [turns, setTurns] = React.useState<NexChatTurn[]>([]);
  const [proposal, setProposal] = React.useState<NexActionProposal | null>(null);
  const [persistHistory, setPersistHistory] = React.useState(
    () => readNexAssistantPreferences().persistHistory,
  );
  const [confirmClear, setConfirmClear] = React.useState(false);
  const [draft, setDraft] = React.useState('');
  const [includeProjectContext, setIncludeProjectContext] = React.useState(false);
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState('');
  const inFlight = React.useRef(false);
  const chatAbortController = React.useRef<AbortController | null>(null);
  const inputRef = React.useRef<HTMLInputElement>(null);
  const allowResultsRef = React.useRef(!privacyMode);
  allowResultsRef.current = !privacyMode;

  React.useEffect(() => {
    chatAbortController.current?.abort();
    setTurns([]);
    setProposal(null);
    setOverview(null);
    setDraft('');
    setError('');
    setIncludeProjectContext(false);
    setConfirmClear(false);
    setShowOverviewSuggestions(readNexAssistantPreferences().mode === 'contextual');
  }, [projectId]);

  React.useEffect(() => () => chatAbortController.current?.abort(), []);

  React.useEffect(() => {
    if (expanded && !privacyMode) inputRef.current?.focus();
  }, [expanded, privacyMode]);

  React.useEffect(() => {
    if (privacyMode) {
      chatAbortController.current?.abort();
      setExpanded(false);
      setTurns([]);
      setProposal(null);
      setDraft('');
      setError('');
      setIncludeProjectContext(false);
      setShowOverviewSuggestions(false);
    }
  }, [privacyMode]);

  React.useEffect(() => {
    if (!expanded || privacyMode) return;
    let active = true;
    nexus
      .getNexAssistantOverview(projectId)
      .then((next) => {
        if (active) setOverview(next);
      })
      .catch(() => {
        if (active) setError(t('hud.assistant.stateFailed'));
      });
    return () => {
      active = false;
    };
  }, [expanded, projectId, privacyMode, t]);

  const changePersistence = (next: boolean) => {
    setPersistHistory(next);
    saveNexAssistantPreferences({
      version: 1,
      mode: readNexAssistantPreferences().mode,
      persistHistory: next,
    });
    setTurns([]);
    setConfirmClear(false);
  };

  React.useEffect(() => {
    if (!expanded || privacyMode || !persistHistory) return;
    let active = true;
    nexus
      .getNexConversationHistory(projectId)
      .then((history) => {
        if (!active || inFlight.current) return;
        setTurns(normalizeNexConversationTurns(history.turns));
      })
      .catch(() => {
        if (active) setError(t('hud.assistant.historyFailed'));
      });
    return () => {
      active = false;
    };
  }, [expanded, privacyMode, persistHistory, projectId, t]);

  const clearHistory = async () => {
    if (!confirmClear || busy || privacyMode) return;
    try {
      await nexus.deleteNexConversationHistory(projectId);
      setTurns([]);
      setConfirmClear(false);
    } catch {
      setError(t('hud.assistant.deleteFailed'));
    }
  };

  const runSuggestion = (suggestion: NexAssistantSuggestion) => {
    switch (suggestion.target) {
      case 'missions':
        onOpenMissions?.();
        break;
      case 'agents':
        onOpenAgents?.();
        break;
      case 'usage':
        onOpenUsage?.();
        break;
      case 'settings':
        onOpenSettings?.();
        break;
      case 'new-agent':
        onOpenNewAgent?.();
        break;
      default:
        onOpenNexus?.();
    }
  };

  const availableTarget = (suggestion: NexAssistantSuggestion): boolean => {
    switch (suggestion.target) {
      case 'missions':
        return Boolean(onOpenMissions);
      case 'agents':
        return Boolean(onOpenAgents);
      case 'usage':
        return Boolean(onOpenUsage);
      case 'settings':
        return Boolean(onOpenSettings);
      case 'new-agent':
        return Boolean(onOpenNewAgent);
      default:
        return Boolean(onOpenNexus);
    }
  };

  const sendMessage = async (event: React.FormEvent) => {
    event.preventDefault();
    const message = draft.trim();
    if (!message || inFlight.current || privacyMode) return;
    inFlight.current = true;
    setBusy(true);
    setError('');
    setDraft('');
    setProposal(null);
    const controller = new AbortController();
    chatAbortController.current = controller;
    const history = turns.slice(-8).map((turn) => ({
      role: turn.role,
      content: turn.content.slice(0, 200),
    }));
    setTurns((current) => [...current, { role: 'user' as const, content: message }].slice(-12));
    try {
      const reply = await nexus.askNexAssistant(
        {
          message,
          project_id: projectId || '',
          history,
          include_project_context: includeProjectContext && Boolean(projectId),
          persist: persistHistory,
          request_id: persistHistory ? window.crypto.randomUUID() : undefined,
        },
        controller.signal,
      );
      if (controller.signal.aborted || !allowResultsRef.current) return;
      setProposal(reply.proposal ?? null);
      setTurns((current) =>
        [...current, { role: 'assistant' as const, content: reply.answer }].slice(-12),
      );
    } catch {
      if (controller.signal.aborted || !allowResultsRef.current) return;
      setError(t('hud.assistant.replyFailed'));
    } finally {
      if (chatAbortController.current === controller) chatAbortController.current = null;
      inFlight.current = false;
      setBusy(false);
    }
  };

  return (
    <section className={styles.shell} aria-label={t('hud.assistant.title')} data-nex-assistant="v1">
      <button
        type="button"
        className={styles.openButton}
        onClick={() => setExpanded((current) => !current)}
        aria-expanded={expanded}
        disabled={privacyMode}
      >
        <span>
          <MessageCircle size={14} aria-hidden="true" /> {t('hud.assistant.title')}
        </span>
        {expanded ? (
          <ChevronUp size={14} aria-hidden="true" />
        ) : (
          <ChevronDown size={14} aria-hidden="true" />
        )}
      </button>
      {privacyMode && (
        <p className={styles.caption}>Assistente oculto pelo modo de privacidade do HUD.</p>
      )}
      {expanded && !privacyMode && (
        <div className={styles.body}>
          <p className={styles.caption}>
            Posso explicar o estado do Nexus e ajudar a encontrar o próximo passo. Nenhuma ação será
            executada apenas por conversar.
          </p>
          <button
            type="button"
            className={styles.send}
            aria-expanded={showOverviewSuggestions}
            onClick={() => setShowOverviewSuggestions((current) => !current)}
          >
            {showOverviewSuggestions
              ? t('hud.assistant.hideOptions')
              : t('hud.assistant.showOptions')}
          </button>
          <label className={styles.setting}>
            <input
              type="checkbox"
              checked={persistHistory}
              onChange={(event) => changePersistence(event.target.checked)}
              disabled={busy}
            />
            Guardar conversa neste Nexus para retomar em outro dispositivo
          </label>
          {persistHistory && (
            <div className={styles.historyActions}>
              {confirmClear ? (
                <>
                  <span className={styles.caption}>
                    Apagar permanentemente a conversa deste contexto?
                  </span>
                  <button
                    type="button"
                    className={styles.send}
                    onClick={() => void clearHistory()}
                    disabled={busy}
                  >
                    Confirmar exclusão
                  </button>
                  <button
                    type="button"
                    className={styles.send}
                    onClick={() => setConfirmClear(false)}
                  >
                    Cancelar
                  </button>
                </>
              ) : (
                <button type="button" className={styles.send} onClick={() => setConfirmClear(true)}>
                  Apagar histórico
                </button>
              )}
            </div>
          )}
          {showOverviewSuggestions && overview?.suggestions.length ? (
            <div
              className={styles.suggestions}
              aria-label={t('hud.assistant.evidenceOptionsLabel')}
            >
              {overview.suggestions.map((suggestion) => (
                <button
                  key={suggestion.id}
                  type="button"
                  className={styles.action}
                  disabled={!availableTarget(suggestion)}
                  onClick={() => runSuggestion(suggestion)}
                >
                  <strong>{suggestion.title}</strong>
                  <small>{suggestion.description}</small>
                </button>
              ))}
            </div>
          ) : null}
          {overview && (
            <p className={styles.caption}>
              Estado consultado: {overview.agent_count} agentes ativos · {overview.needs_user}{' '}
              decisões pendentes.
            </p>
          )}
          {projectId && (
            <label className={styles.setting}>
              <input
                type="checkbox"
                checked={includeProjectContext}
                onChange={(event) => setIncludeProjectContext(event.target.checked)}
              />
              Permitir enviar fatos estáticos do projeto ao modelo configurado
            </label>
          )}
          <div
            className={styles.chatLog}
            role="log"
            aria-live="polite"
            aria-label={t('hud.assistant.conversationLabel')}
          >
            {turns.map((turn, index) => (
              <p className={styles.turn} data-role={turn.role} key={index}>
                {turn.content}
              </p>
            ))}
          </div>
          {proposal && (
            <div className={styles.suggestions} aria-label={t('hud.assistant.suggestionLabel')}>
              <p className={styles.caption}>
                Proposta de navegação · nenhuma alteração foi executada
              </p>
              <button
                type="button"
                className={styles.action}
                disabled={!availableTarget(proposal)}
                onClick={() => {
                  runSuggestion(proposal);
                  setProposal(null);
                }}
              >
                <strong>{proposal.title}</strong>
                <small>{proposal.description}</small>
              </button>
            </div>
          )}
          <form onSubmit={sendMessage} className={styles.inputRow}>
            <input
              ref={inputRef}
              className={styles.input}
              value={draft}
              maxLength={2000}
              onChange={(event) => setDraft(event.target.value)}
              placeholder={t('hud.assistant.inputPlaceholder')}
              aria-label={t('hud.assistant.send')}
              disabled={busy}
            />
            <button className={styles.send} type="submit" disabled={busy || !draft.trim()}>
              {busy ? '...' : t('hud.assistant.submit')}
            </button>
          </form>
          {busy && (
            <p className={styles.caption} role="status">
              {t('hud.assistantReplyPending')}
            </p>
          )}
          {error && (
            <p className={styles.error} role="alert">
              {error}
            </p>
          )}
          <NexAssistantActions
            active={expanded}
            projectId={projectId}
            allowProjectContext={includeProjectContext}
            onResult={(message) => {
              if (!allowResultsRef.current) return;
              setTurns((current) =>
                [...current, { role: 'assistant' as const, content: message }].slice(-12),
              );
            }}
          />
          {NEX_PROACTIVITY_ENABLED && (
            <NexProactivityControls
              onOpenAgents={onOpenAgents}
              active={expanded}
              projectId={projectId}
              revision={revision}
              privacyMode={privacyMode}
              onOpenMissions={onOpenMissions}
              onOpenUsage={onOpenUsage}
            />
          )}
          <p className={styles.caption}>
            Sem voz · sem acesso automático a arquivos · contexto independente do Maestro
          </p>
        </div>
      )}
    </section>
  );
};
