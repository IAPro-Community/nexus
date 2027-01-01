import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { getCSRFToken } from '../../api';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type {
  Agent,
  ComposerSession,
  ComposerSessionView,
  ComposerSkillCatalogItem,
  Project,
  PromptArtifact,
} from '../../types';
import {
  composerTurnsToEvents,
  type NexusActivityItem,
  type NexusActivityPayload,
  type NexusConversationEvent,
} from '../conversation';
import { selectResumableComposerSession } from './composerSessionModel';
import {
  composerNeedsGapConfirmation,
  latestComposerArtifact,
  selectComposerNextUnknown,
} from './composerModel';
import type { ComposerStartCreateArgs } from './ComposerStart';
import {
  bootstrapStepsToActivity,
  createComposerSessionWithProgress,
  mapNetworkError,
} from './composerBootstrapStream';
import { saveComposerDraft } from './composerDraft';

/**
 * Owns all Composer elaboration state, API orchestration and derived view
 * models. Keeping this in a colocated hook lets ComposerSurface stay a thin
 * presentational orchestrator that only wires the decomposed subcomponents.
 */
export function useComposerSession(project: Project) {
  const { t } = useTranslation();
  const [sessions, setSessions] = useState<ComposerSession[]>([]);
  const [view, setView] = useState<ComposerSessionView | null>(null);
  /** False until the saved plans were read once: nothing is "empty" before that. */
  const [loaded, setLoaded] = useState(false);
  const [sessionsFailed, setSessionsFailed] = useState(false);
  const [artifact, setArtifact] = useState<PromptArtifact | null>(null);
  const [error, setError] = useState('');
  const [confirmGaps, setConfirmGaps] = useState(false);
  const [busy, setBusy] = useState(false);
  /** Only true for chat-shaped work (create/send). Never for resolve/attach — that freezes assistant-ui. */
  const [conversationRunning, setConversationRunning] = useState(false);
  const [agents, setAgents] = useState<Agent[]>([]);
  const [skillCatalog, setSkillCatalog] = useState<ComposerSkillCatalogItem[]>([]);
  const [selectedAgentId, setSelectedAgentId] = useState('');
  const [bootstrapActivity, setBootstrapActivity] = useState<NexusActivityPayload | null>(null);
  const conversationAbort = useRef<AbortController | null>(null);
  const skillCatalogRequest = useRef(0);
  /** The plan on screen. An answer about another one must not replace it. */
  const openId = useRef('');
  const show = useCallback((next: ComposerSessionView | null) => {
    openId.current = next?.session.id ?? '';
    setConfirmGaps(false);
    setView(next);
    setArtifact(latestComposerArtifact(next));
  }, []);
  const update = useCallback((next: ComposerSessionView) => {
    if (next.session.id !== openId.current) return;
    setView(next);
    setArtifact(latestComposerArtifact(next));
  }, []);

  const selectedSkillIds = useMemo(
    () =>
      (view?.skills || [])
        .filter((skill) => skill.state === 'ACCEPTED' || skill.state === 'APPLIED')
        .map((skill) => skill.skill_id),
    [view?.skills],
  );

  const conversationEvents: NexusConversationEvent[] = useMemo(() => {
    if (!view) return [];
    return composerTurnsToEvents(view.session.id, view.turns || []);
  }, [view]);

  const refreshSessions = useCallback(async () => {
    try {
      const next = asArray<ComposerSession>(await nexus.listComposerSessions(project.id));
      setSessions(next);
      setSessionsFailed(false);
      return next;
    } catch (err) {
      setSessionsFailed(true);
      throw err;
    }
  }, [project.id]);

  const runBusy = useCallback(
    async (fn: () => Promise<void>, opts?: { conversation?: boolean }): Promise<boolean> => {
      const origin = openId.current;
      setBusy(true);
      if (opts?.conversation) setConversationRunning(true);
      setError('');
      try {
        await fn();
        return true;
      } catch (err) {
        // A plan left behind must not leave its problem on the next screen.
        if (openId.current === origin) setError(mapNetworkError(err, t));
        return false;
      } finally {
        if (opts?.conversation) setConversationRunning(false);
        setBusy(false);
      }
    },
    [t],
  );

  useEffect(
    () => () => {
      conversationAbort.current?.abort();
    },
    [],
  );

  useEffect(() => {
    void (async () => {
      try {
        const next = await refreshSessions().catch((): ComposerSession[] => []);
        const focusKey = `nexus:composer:focus:${project.id}`;
        let requestedId = '';
        try {
          requestedId = window.sessionStorage.getItem(focusKey) || '';
          if (requestedId) window.sessionStorage.removeItem(focusKey);
        } catch {
          // Browser storage is optional; regular resume remains available.
        }
        const id = requestedId || selectResumableComposerSession(next);
        if (id) {
          const saved = await nexus.getComposerSession(id);
          if (saved.session.project_id !== project.id) {
            throw new Error(t('work.composer.otherProject'));
          }
          show(saved);
        }
      } catch (err) {
        setError(mapNetworkError(err, t));
      } finally {
        setLoaded(true);
      }
    })();
  }, [project.id, refreshSessions, show, t]);

  // Work surfaces may remain mounted in a hidden workspace tab. The event
  // complements sessionStorage so a review created by Flow opens immediately
  // without depending on an unmount/remount cycle.
  useEffect(() => {
    const focus = (event: Event) => {
      const detail = (event as CustomEvent<{ projectId: string; sessionId: string }>).detail;
      if (!detail || detail.projectId !== project.id || !detail.sessionId) return;
      void nexus
        .getComposerSession(detail.sessionId)
        .then((saved) => {
          if (saved.session.project_id !== project.id) {
            setError(t('work.composer.otherProject'));
            return;
          }
          show(saved);
          setError('');
          try {
            window.sessionStorage.removeItem(`nexus:composer:focus:${project.id}`);
          } catch {
            // Optional browser storage.
          }
        })
        .catch((reason: unknown) => {
          setError(mapNetworkError(reason, t));
        });
    };
    window.addEventListener('nexus:composer:focus', focus);
    return () => window.removeEventListener('nexus:composer:focus', focus);
  }, [project.id, show, t]);

  useEffect(() => {
    void nexus
      .listAgents(project.id)
      .then((items) => {
        const next = items || [];
        setAgents(next);
        setSelectedAgentId((current) => current || next[0]?.id || '');
      })
      .catch(() => undefined);
  }, [project.id]);

  useEffect(() => {
    const request = ++skillCatalogRequest.current;
    void nexus
      .listComposerSkillCatalog(project.id)
      .then((items) => {
        if (request === skillCatalogRequest.current) setSkillCatalog(items || []);
      })
      .catch(() => {
        if (request === skillCatalogRequest.current) setSkillCatalog([]);
      });
  }, [project.id]);

  const nextUnknown = useMemo(() => selectComposerNextUnknown(view), [view]);

  const loadSession = (id: string) =>
    runBusy(async () => {
      conversationAbort.current?.abort();
      const saved = await nexus.getComposerSession(id);
      show(saved);
    });

  const deleteSession = (sessionId: string, expectedRevision: number) =>
    runBusy(async () => {
      await nexus.deleteComposerSession(sessionId, expectedRevision);
      if (view?.session.id === sessionId) {
        conversationAbort.current?.abort();
        show(null);
        setBootstrapActivity(null);
      }
      await refreshSessions().catch(() => undefined);
    });

  const create = ({ mode, interviewMode, draft, sourcePrompt }: ComposerStartCreateArgs) =>
    runBusy(
      async () => {
        if (!draft.trim()) return;
        conversationAbort.current?.abort();
        const controller = new AbortController();
        conversationAbort.current = controller;
        const steps = new Map<string, NexusActivityItem['status']>();
        const refreshActivity = () =>
          setBootstrapActivity(bootstrapStepsToActivity(steps, t('work.composer.starting'), t));
        refreshActivity();
        try {
          const next = await createComposerSessionWithProgress(
            project.id,
            {
              goal: draft.trim(),
              input_mode: mode,
              interview_mode: interviewMode,
              source_prompt: mode === 'EXISTING_PROMPT' ? sourcePrompt.trim() : '',
            },
            {
              signal: controller.signal,
              csrfToken: getCSRFToken(),
              onEvent: (event) => {
                if (event.type === 'step') {
                  const status =
                    event.status === 'started'
                      ? 'running'
                      : event.status === 'done'
                        ? 'done'
                        : event.status === 'error'
                          ? 'error'
                          : 'skipped';
                  steps.set(event.id, status);
                  refreshActivity();
                }
              },
            },
          );
          show(next);
          saveComposerDraft(project.id, {});
          setBootstrapActivity(null);
          await refreshSessions().catch(() => undefined);
        } catch (err) {
          const message = err instanceof Error ? err.message : String(err);
          if (/empty progress stream|unsupported|NDJSON|405|406/i.test(message)) {
            const next = await nexus.createComposerSessionWithMode(
              project.id,
              draft.trim(),
              mode,
              mode === 'EXISTING_PROMPT' ? sourcePrompt.trim() : undefined,
              interviewMode,
              controller.signal,
            );
            show(next);
            saveComposerDraft(project.id, {});
            setBootstrapActivity(null);
            await refreshSessions().catch(() => undefined);
            return;
          }
          throw err;
        } finally {
          // A failed provider probe or an interrupted stream must never leave
          // the startup activity projected as "pending". This block also
          // runs when fallback JSON creation fails.
          setBootstrapActivity(null);
          if (conversationAbort.current === controller) conversationAbort.current = null;
        }
      },
      { conversation: true },
    );

  const cancelConversation = () => {
    conversationAbort.current?.abort();
  };

  const sendText = (
    text: string,
    attachments?: Array<{
      id: string;
      name?: string;
      mimeType?: string;
      url?: string;
      size?: number;
    }>,
  ) =>
    runBusy(
      async () => {
        if (!view) return;
        if (!text.trim() && !(attachments && attachments.length)) return;
        conversationAbort.current?.abort();
        const controller = new AbortController();
        conversationAbort.current = controller;
        try {
          update(
            await nexus.addComposerTurn(
              view.session.id,
              text.trim(),
              view.session.revision,
              attachments,
              controller.signal,
            ),
          );
          await refreshSessions().catch(() => undefined);
        } finally {
          if (conversationAbort.current === controller) conversationAbort.current = null;
        }
      },
      { conversation: true },
    );

  const finalize = async (confirmed = false) => {
    if (!view) return;
    if (!confirmed && composerNeedsGapConfirmation(view.brief)) {
      setConfirmGaps(true);
      setError(t('work.confirmGaps'));
      return;
    }
    const { id } = view.session;
    await runBusy(async () => {
      try {
        await nexus.finalizeComposerSession(id, selectedSkillIds, confirmed);
      } catch (err) {
        const detail = mapNetworkError(err, t);
        if (openId.current === id && /open questions|gaps/.test(detail)) setConfirmGaps(true);
        throw err;
      }
      update(await nexus.getComposerSession(id));
      await refreshSessions().catch(() => undefined);
    });
  };

  const refine = (text: string) =>
    runBusy(async () => {
      if (!view) return;
      const { id } = view.session;
      await nexus.refineComposerArtifact(id, text);
      update(await nexus.getComposerSession(id));
      await refreshSessions().catch(() => undefined);
    });

  const resolveUnknown = (unknownId: string, status: string, answerOverride?: string) =>
    runBusy(async () => {
      if (!view) return;
      update(
        await nexus.resolveComposerUnknown(
          view.session.id,
          unknownId,
          answerOverride ?? '',
          status,
          view.session.revision,
        ),
      );
      await refreshSessions().catch(() => undefined);
    });

  const rememberUnknown = async (unknown: { id: string; field?: string }, answer: string) => {
    if (!(await resolveUnknown(unknown.id, 'ANSWERED', answer))) return;
    try {
      await nexus.upsertIntelligenceMemory({
        scope: 'PROJECT',
        project_id: project.id,
        key: unknown.field || unknown.id,
        value: answer,
        source: 'explicit',
        force: true,
      });
    } catch (err) {
      setError(t('work.composer.notRemembered', { reason: mapNetworkError(err, t) }));
    }
  };

  const updateSkill = (skillId: string, state: 'ACCEPTED' | 'REJECTED') =>
    runBusy(async () => {
      if (!view) return;
      update(await nexus.updateComposerSkillState(view.session.id, skillId, state));
    });

  const searchSkillCatalog = useCallback(
    async (query: string) => {
      const request = ++skillCatalogRequest.current;
      try {
        const items = await nexus.listComposerSkillCatalog(project.id, query);
        if (request === skillCatalogRequest.current) setSkillCatalog(items || []);
      } catch {
        if (request === skillCatalogRequest.current) setSkillCatalog([]);
      }
    },
    [project.id],
  );

  const selectCatalogSkill = (skillId: string) =>
    runBusy(async () => {
      if (!view) return;
      update(await nexus.selectComposerSkill(view.session.id, skillId));
    });

  const attachContext = (path: string) =>
    runBusy(async () => {
      if (!view) return;
      update(await nexus.attachComposerContext(view.session.id, path, view.session.revision));
      await refreshSessions().catch(() => undefined);
    });

  const detachContext = (path: string) =>
    runBusy(async () => {
      if (!view) return;
      update(await nexus.detachComposerContext(view.session.id, path, view.session.revision));
      await refreshSessions().catch(() => undefined);
    });

  const copy = async () => {
    if (!artifact) return;
    try {
      await navigator.clipboard.writeText(artifact.content);
      toast.success(t('work.composer.copied'));
    } catch {
      setError(t('work.composer.copyFailed'));
    }
  };

  const sendToAgent = async (
    prompt: string,
    skills: string[],
    startIfNeeded: boolean,
    contextFingerprintId: string,
  ) => {
    await nexus.askAgent(selectedAgentId, prompt, startIfNeeded, skills, {
      projectId: project.id,
      contextFingerprintId,
    });
    toast.success(t('work.composer.sentToAgent'));
  };

  const resetSession = () => {
    cancelConversation();
    show(null);
    setError('');
    setBootstrapActivity(null);
  };

  return {
    loaded,
    sessions,
    sessionsFailed,
    retrySessions: () => runBusy(async () => void (await refreshSessions().catch(() => undefined))),
    setError,
    view,
    artifact,
    error,
    busy,
    conversationRunning,
    confirmGaps,
    agents,
    skillCatalog,
    selectedAgentId,
    nextUnknown,
    conversationEvents,
    bootstrapActivity,
    setSelectedAgentId,
    create,
    cancelConversation,
    sendText,
    finalize,
    refine,
    resolveUnknown,
    rememberUnknown,
    updateSkill,
    searchSkillCatalog,
    selectCatalogSkill,
    attachContext,
    detachContext,
    copy,
    sendToAgent,
    loadSession,
    deleteSession,
    resetSession,
  };
}
