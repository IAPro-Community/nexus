import React, { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  ArrowDown,
  Bookmark,
  Database,
  ExternalLink,
  History,
  LockKeyhole,
  Pencil,
  Send,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react';
import { renderAssistantMarkdown } from '../lib/sanitizedMarkdown';
import type {
  NexV2ActionProposal,
  NexV2ActionReceipt,
  NexV2ChatErrorCode,
  NexV2ChatTurn,
  NexV2PersonalMemoryEntry,
} from './nexV2Types';
import {
  clearNexV2Conversation,
  deleteNexV2Memory,
  loadNexV2Conversation,
  loadNexV2Memories,
  loadNexV2Receipts,
  newNexRequestId,
  runNexV2Action,
  saveNexV2Memory,
  sendNexV2Chat,
  reconcileNexReply,
} from './nexV2Client';
import { NexConversationPicker, type NexSelection } from './NexConversationPicker';
import { NexCostReview, type PendingNexCost } from './NexCostReview';
import { NexRegenerateReply } from './NexRegenerateReply';
import { NexCopyReplyButton } from './NexCopyReplyButton';
import { NexChatRecoveryCard } from './NexChatRecoveryCard';
import { NexChatSetupCard } from './NexChatSetupCard';
import { NexReceiptsPanel } from './NexReceiptsPanel';
import { NexMaestroPanel } from './NexMaestroPanel';
import { buildNexWorkspaceChatDraft } from './nexChatHandoff';
import styles from './NexChatTab.module.scss';
import './nexPanelMessages';
import './nexWritingEntry';
import { appendDictation } from '../features/voice/appendDictation';

const NexDictation = React.lazy(() => import('./NexDictation'));

const NexWritingPanel = React.lazy(() => import('./NexWritingPanel'));

const chatErrorMessageKey: Record<NexV2ChatErrorCode, string> = {
  paid_fallback_denied: 'nexV2.chatErrorPaidFallbackDenied',
  spend_cap_exceeded: 'nexV2.chatErrorSpendCapExceeded',
  spend_confirmation_required: 'nexV2.chatErrorSpendConfirmationRequired',
  invalid_request: 'nexV2.chatErrorInvalidRequest',
  request_limits: 'nexV2.chatErrorRequestLimits',
  invalid_history: 'nexV2.chatErrorInvalidHistory',
  project_missing: 'nexV2.chatErrorProjectMissing',
  request_conflict: 'nexV2.chatErrorRequestConflict',
  rate_limited: 'nexV2.chatErrorRateLimited',
  request_rejected: 'nexV2.chatErrorRequestRejected',
};

export interface NexChatTabProps {
  projectId?: string;
  conversationId?: string;
  conversationLabel?: string;
  onSelectThread?: (selection: NexSelection) => void;
  privacyMode: boolean;
  initialHistory?: NexV2ChatTurn[];
  initialMemories?: NexV2PersonalMemoryEntry[];
  initialReceipts?: NexV2ActionReceipt[];
  initialReceiptsOpen?: boolean;
  onConfirmProposal?: (proposal: NexV2ActionProposal) => void;
  onSendingChange?: (sending: boolean) => void;
  onReplyResolved?: () => void;
  onOpenResources?: () => void;
  onOpenSettings?: () => void;
  onCoreReconnected?: () => void;
  /** Opens a new Workspace Chat draft in the same project without sending it. */
  onOpenWorkspaceChat?: (draft: string, projectId: string) => void | Promise<boolean>;
  /** A question typed outside the panel, sent as if typed here. */
  question?: string | null;
  onQuestionTaken?: () => void;
}

export const NexChatTab: React.FC<NexChatTabProps> = ({
  projectId = '',
  conversationId = '',
  conversationLabel,
  onSelectThread,
  privacyMode,
  initialHistory,
  initialMemories,
  initialReceipts,
  initialReceiptsOpen = false,
  onConfirmProposal,
  onSendingChange,
  onReplyResolved,
  onOpenResources,
  onOpenSettings,
  onCoreReconnected,
  onOpenWorkspaceChat,
  question = null,
  onQuestionTaken,
}) => {
  const { t, i18n } = useTranslation();
  const language = i18n.resolvedLanguage ?? i18n.language;
  const [savedDraft, setSavedDraft] = useState('');
  const [temporaryDraft, setTemporaryDraft] = useState('');
  // A model 429 must not block unrelated local queries. Retain deadlines
  // per trimmed question until expiry, even if another request succeeds.
  const [retryDeadlines, setRetryDeadlines] = useState<Map<string, number>>(() => new Map());
  const [retryClock, setRetryClock] = useState(0);
  const hasRetries = retryDeadlines.size > 0;
  useEffect(() => {
    if (!hasRetries) return;
    const timer = window.setInterval(() => {
      const now = Date.now();
      setRetryClock(now);
      setRetryDeadlines((current) => new Map([...current].filter(([, until]) => until > now)));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [hasRetries]);
  const retrySeconds = (text: string) =>
    Math.max(0, Math.ceil(((retryDeadlines.get(text.trim()) ?? 0) - retryClock) / 1000));
  const [picking, setPicking] = useState(false);
  const [sending, setSending] = useState(false);
  const [loadingSaved, setLoadingSaved] = useState(initialHistory === undefined);
  const [loadFailed, setLoadFailed] = useState(false);
  const [reload, setReload] = useState(0);
  const [clearing, setClearing] = useState(false);
  const [savedHistory, setSavedHistory] = useState<NexV2ChatTurn[]>(initialHistory ?? []);
  const [temporaryHistory, setTemporaryHistory] = useState<NexV2ChatTurn[]>([]);
  const [persistConversation, setPersistConversation] = useState(true);
  const history = persistConversation ? savedHistory : temporaryHistory;
  const setHistory = persistConversation ? setSavedHistory : setTemporaryHistory;
  const input = persistConversation ? savedDraft : temporaryDraft;
  const setInput = persistConversation ? setSavedDraft : setTemporaryDraft;
  const remaining = retrySeconds(input);
  const waiting = sending || clearing || (persistConversation && (loadingSaved || loadFailed));
  const [editingSequence, setEditingSequence] = useState<number | null>(null);
  const [chatEditError, setChatEditError] = useState<
    'conflict' | 'failed' | 'unconfirmed' | 'clear' | 'interrupted' | null
  >(null);
  const [costReview, setCostReview] = useState<PendingNexCost | null>(null);
  const restoreCostFocus = useRef(false);
  const [chatRequestError, setChatRequestError] = useState<NexV2ChatErrorCode | null>(null);
  const requestError = remaining > 0 ? 'rate_limited' : chatRequestError;
  const [memories, setMemories] = useState<NexV2PersonalMemoryEntry[]>(initialMemories ?? []);
  const [memoryOpen, setMemoryOpen] = useState(false);
  const [memKey, setMemKey] = useState('');
  const [memValue, setMemValue] = useState('');
  const [receipts, setReceipts] = useState<NexV2ActionReceipt[]>(initialReceipts ?? []);
  const [receiptsOpen, setReceiptsOpen] = useState(initialReceiptsOpen);
  const [maestroScope, setMaestroScope] = useState<string | null>(null);
  const [writing, setWriting] = useState<{ scope: string; text: string } | null>(null);
  const writingTrigger = useRef<HTMLButtonElement>(null);
  const restoreWritingFocus = useRef(false);
  const maestroTrigger = useRef<HTMLButtonElement>(null);
  const restoreMaestroFocus = useRef(false);
  const visibleReceipts = receipts.filter(
    (receipt) =>
      receipt &&
      (receipt.owner !== 'maestro' ||
        (!privacyMode && projectId && receipt.params?.project_id === projectId)),
  );
  const [runningAction, setRunningAction] = useState(false);
  const [openingWorkspaceChat, setOpeningWorkspaceChat] = useState(false);
  const [workspaceChatError, setWorkspaceChatError] = useState(false);
  const [showLatestButton, setShowLatestButton] = useState(false);
  const pendingRequest = useRef<{ controller: AbortController; restore: () => void } | null>(null);
  const submitLockRef = useRef(false);
  const submitTokenRef = useRef(0);
  const scopeKey = JSON.stringify([projectId, conversationId]);
  const loadedScopeRef = useRef(scopeKey);
  const activeScopeRef = useRef(scopeKey);
  const chatInputRef = useRef<HTMLTextAreaElement | null>(null);
  useLayoutEffect(() => {
    if (privacyMode || writing?.scope !== scopeKey) setWriting(null);
    if (!writing && restoreWritingFocus.current) {
      restoreWritingFocus.current = false;
      writingTrigger.current?.focus();
    }
  }, [privacyMode, scopeKey, writing]);
  useLayoutEffect(() => {
    if (privacyMode || maestroScope !== scopeKey) setMaestroScope(null);
    if (!maestroScope && restoreMaestroFocus.current) {
      restoreMaestroFocus.current = false;
      maestroTrigger.current?.focus();
    }
  }, [maestroScope, privacyMode, scopeKey]);
  useLayoutEffect(() => {
    if (privacyMode && costReview) {
      setCostReview(null);
      setChatRequestError('spend_confirmation_required');
    }
    if (!costReview && restoreCostFocus.current) {
      restoreCostFocus.current = false;
      chatInputRef.current?.focus();
    }
  }, [costReview, privacyMode]);
  const chatMessagesRef = useRef<HTMLDivElement | null>(null);
  const followsLatestMessageRef = useRef(true);
  const latestTurnRef = useRef<NexV2ChatTurn | undefined>(undefined);
  useLayoutEffect(() => {
    latestTurnRef.current = history.at(-1);
  }, [history]);

  useLayoutEffect(() => {
    activeScopeRef.current = privacyMode ? '' : scopeKey;
    if (privacyMode) {
      // Refresh the saved thread on return before enabling another submission.
      if (initialHistory === undefined || reload > 0) setLoadingSaved(true);
      setPicking(false);
      setClearing(false);
      if (pendingRequest.current) {
        const { controller, restore } = pendingRequest.current;
        pendingRequest.current = null;
        submitTokenRef.current += 1;
        submitLockRef.current = false;
        controller.abort();
        setSending(false);
        if (loadedScopeRef.current === scopeKey) restore();
      }
    }
    if (loadedScopeRef.current !== scopeKey) {
      loadedScopeRef.current = scopeKey;
      setLoadingSaved(initialHistory === undefined);
      setLoadFailed(false);
      setReload(0);
      setClearing(false);
      setSavedHistory(initialHistory ?? []);
      setTemporaryHistory([]);
      setRetryDeadlines(new Map());
      setCostReview(null);
      setPersistConversation(true);
      setSavedDraft('');
      setTemporaryDraft('');
      setSending(false);
      submitTokenRef.current += 1;
      submitLockRef.current = false;
      setEditingSequence(null);
      setChatEditError(null);
      setChatRequestError(null);
    }
  }, [scopeKey, initialHistory, privacyMode, reload]);

  useLayoutEffect(() => {
    const messageList = chatMessagesRef.current;
    if (!messageList) return;
    if (followsLatestMessageRef.current) {
      if (history.length > 0) messageList.scrollTop = messageList.scrollHeight;
      setShowLatestButton(false);
    } else if (history.length > 0) {
      setShowLatestButton(true);
    }
  }, [history]);

  useEffect(() => {
    if (privacyMode) return;
    let active = true;
    if (initialHistory === undefined || reload > 0) {
      void loadNexV2Conversation(projectId, conversationId).then((turns) => {
        if (active && activeScopeRef.current === scopeKey) {
          if (turns) setSavedHistory(turns);
          setLoadFailed(turns === null);
          setLoadingSaved(false);
        }
      });
    }
    if (initialMemories === undefined) {
      void loadNexV2Memories().then((entries) => {
        if (active) setMemories(entries);
      });
    }
    if (initialReceipts === undefined) {
      void loadNexV2Receipts().then((items) => {
        if (active) setReceipts(items);
      });
    }
    return () => {
      active = false;
      pendingRequest.current?.controller.abort();
      onSendingChange?.(false);
    };
  }, [
    initialHistory,
    initialMemories,
    initialReceipts,
    privacyMode,
    onSendingChange,
    projectId,
    conversationId,
    scopeKey,
    reload,
  ]);

  const submitMessage = useCallback(
    async (
      rawText: string,
      replaceSequence?: number,
      regenerate = false,
      approval?: PendingNexCost,
    ) => {
      const trimmed = rawText.trim();
      if (
        activeScopeRef.current !== scopeKey ||
        !trimmed ||
        waiting ||
        submitLockRef.current ||
        (regenerate && input)
      )
        return;
      if ((retryDeadlines.get(trimmed) ?? 0) > Date.now()) return;
      if (
        approval &&
        (approval !== costReview || privacyMode || approval.confirmation.expiresAt <= Date.now())
      )
        return;
      submitLockRef.current = true;
      setCostReview(null);
      const submitToken = ++submitTokenRef.current;

      setChatRequestError(null);
      setChatEditError(null);
      setWorkspaceChatError(false);
      const priorHistory =
        replaceSequence === undefined && !regenerate ? history : history.slice(0, -2);
      const controller = new AbortController();
      // Privacy can interrupt a stream after the provider has already received it.
      // Restore the local draft, invalidate late callbacks and never retry it here.
      pendingRequest.current = {
        controller,
        restore: () => {
          setHistory(history);
          setInput(input);
          setChatEditError('interrupted');
        },
      };
      followsLatestMessageRef.current = true;
      setShowLatestButton(false);
      const userTurn: NexV2ChatTurn = { role: 'user', content: trimmed };
      setHistory([...priorHistory, userTurn]);
      setInput('');
      setSending(true);
      onSendingChange?.(true);

      const requestId =
        approval?.requestId ?? (persistConversation ? newNexRequestId() : undefined);
      const reply = await sendNexV2Chat(trimmed, priorHistory, projectId, {
        persist: persistConversation,
        requestId,
        ...(approval ? { costConfirmationToken: approval.confirmation.token } : {}),
        replaceSequence,
        conversationId,
        language,
        signal: controller.signal,
        onProgress: (content) => {
          if (
            !controller.signal.aborted &&
            submitTokenRef.current === submitToken &&
            activeScopeRef.current === scopeKey
          ) {
            setHistory([
              ...priorHistory,
              userTurn,
              { role: 'assistant', content, incomplete: true },
            ]);
          }
        },
      });
      const conflict = replaceSequence !== undefined && reply.errorCode === 'request_conflict';
      const refreshed =
        conflict && !controller.signal.aborted
          ? await loadNexV2Conversation(projectId, conversationId)
          : undefined;
      if (activeScopeRef.current !== scopeKey || submitTokenRef.current !== submitToken) {
        if (pendingRequest.current?.controller === controller) pendingRequest.current = null;
        if (submitTokenRef.current === submitToken) submitLockRef.current = false;
        return;
      }
      if (pendingRequest.current?.controller === controller) {
        pendingRequest.current = null;
      }
      setSending(false);
      onSendingChange?.(false);
      if (reply.retryAfter && Number.isFinite(reply.retryAfter) && reply.retryAfter > 0) {
        const now = Date.now();
        const until = now + reply.retryAfter * 1000;
        setRetryClock(now);
        setRetryDeadlines((current) => new Map(current).set(trimmed, until));
      }
      if (reply.errorCode && !conflict) {
        setHistory(history);
        if (!regenerate) setInput((current) => (current.trim() ? current : trimmed));
        if (
          reply.errorCode === 'spend_confirmation_required' &&
          reply.costConfirmation &&
          !privacyMode &&
          !approval
        ) {
          setCostReview({
            confirmation: reply.costConfirmation,
            message: trimmed,
            requestId,
            replaceSequence,
            regenerate,
          });
        } else setChatRequestError(reply.errorCode);
        submitLockRef.current = false;
        return;
      }
      if (regenerate || replaceSequence !== undefined) {
        const confirmed = persistConversation
          ? reply.user_sequence !== undefined
          : !!reply.answer &&
            !reply.incomplete &&
            !reply.aborted &&
            !reply.offline &&
            reply.source !== 'unavailable';
        if (!confirmed) {
          setHistory(refreshed ?? history);
          if (refreshed) setEditingSequence(null);
          if (refreshed === null) setLoadFailed(true);
          if (!regenerate) setInput((current) => (current.trim() ? current : trimmed));
          setChatEditError(
            refreshed === null
              ? null
              : regenerate
                ? 'unconfirmed'
                : conflict
                  ? 'conflict'
                  : 'failed',
          );
          submitLockRef.current = false;
          return;
        }
        setEditingSequence(null);
      }
      if (!reply.aborted && !reply.offline && reply.source !== 'unavailable' && reply.answer) {
        onReplyResolved?.();
      }

      const replyContent = reply.incomplete
        ? reply.answer
        : reply.aborted
          ? t('nexV2.chatAbortedReply')
          : reply.recovery?.kind === 'auth_required'
            ? t('nexV2.chatAuthErrorReply')
            : reply.recovery?.kind === 'core_error'
              ? reply.answer || t('nexV2.chatCoreErrorReply')
              : reply.offline || !reply.answer
                ? t('nexV2.chatOfflineReply')
                : reply.answer;

      const nextHistory: NexV2ChatTurn[] = [
        ...priorHistory,
        { ...userTurn, sequence: reply.user_sequence },
        {
          role: 'assistant',
          content: replyContent,
          incomplete: reply.incomplete,
          provider: reply.provider,
          evidence_ids: reply.evidence_ids,
          source:
            reply.aborted ||
            reply.offline ||
            reply.incomplete ||
            reply.setup_assistance ||
            !reply.answer
              ? 'unavailable'
              : reply.source,
          proposal: reply.proposal,
          setup_assistance: reply.setup_assistance,
          recovery: reply.recovery,
          requestId: reply.recovery ? requestId : undefined,
        },
      ];
      setHistory(
        persistConversation && reply.historyExchanges
          ? nextHistory.slice(-2 * reply.historyExchanges)
          : nextHistory,
      );
      submitLockRef.current = false;
    },
    [
      history,
      language,
      onReplyResolved,
      onSendingChange,
      persistConversation,
      projectId,
      conversationId,
      scopeKey,
      waiting,
      retryDeadlines,
      costReview,
      privacyMode,
      input,
      setHistory,
      setInput,
      t,
    ],
  );

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    await submitMessage(input, editingSequence ?? undefined);
  };

  useEffect(() => {
    if (!question || privacyMode) return;
    if (loadFailed) setInput((current) => current || question);
    else if (waiting) return;
    else void submitMessage(question);
    onQuestionTaken?.();
  }, [loadFailed, onQuestionTaken, privacyMode, question, setInput, submitMessage, waiting]);

  const handleGoToLatest = () => {
    followsLatestMessageRef.current = true;
    const messageList = chatMessagesRef.current;
    if (messageList) messageList.scrollTop = messageList.scrollHeight;
    setShowLatestButton(false);
  };

  const handleOpenWorkspaceChat = useCallback(async () => {
    if (!onOpenWorkspaceChat || openingWorkspaceChat) return;
    setOpeningWorkspaceChat(true);
    setWorkspaceChatError(false);
    try {
      const handoffDraft = buildNexWorkspaceChatDraft(history, input, {
        contextHeading: t('nexV2.chatHandoffContext'),
        currentRequestHeading: t('nexV2.chatHandoffCurrentRequest'),
        continuePrompt: t('nexV2.chatHandoffContinue'),
        omittedNotice: t('nexV2.chatHandoffOmitted', { limit: 8000 }),
        userRole: t('nexV2.chatUserRole'),
        assistantRole: t('nexV2.chatAssistantRole'),
      });
      if ((await onOpenWorkspaceChat(handoffDraft, projectId)) === false) {
        setWorkspaceChatError(true);
      }
    } catch {
      setWorkspaceChatError(true);
    } finally {
      setOpeningWorkspaceChat(false);
    }
  }, [history, input, onOpenWorkspaceChat, openingWorkspaceChat, projectId, t]);

  const handleClear = async () => {
    if (waiting) return;
    setClearing(true);
    const ok = !persistConversation || (await clearNexV2Conversation(projectId, conversationId));
    if (activeScopeRef.current !== scopeKey) return;
    setClearing(false);
    if (!ok) {
      setChatEditError('clear');
      return;
    }
    setHistory([]);
    setInput('');
    setEditingSequence(null);
    setChatEditError(null);
    setChatRequestError(null);
  };

  const handleTogglePersistence = () => {
    if (sending || clearing || editingSequence !== null) return;
    setPersistConversation((saved) => !saved);
    setChatEditError(null);
    setChatRequestError(null);
    setWorkspaceChatError(false);
    followsLatestMessageRef.current = true;
  };

  const handleEditLatest = useCallback(
    (turn: NexV2ChatTurn) => {
      if (!turn.sequence) return;
      setInput(turn.content);
      setEditingSequence(turn.sequence);
      setChatEditError(null);
      setChatRequestError(null);
      chatInputRef.current?.focus();
    },
    [setInput],
  );

  const handleCancelEdit = useCallback(() => {
    setEditingSequence(null);
    setChatEditError(null);
  }, []);

  const handleSaveMemory = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!memKey.trim() || !memValue.trim()) return;
    const saved = await saveNexV2Memory(memKey.trim(), memValue.trim());
    if (saved && activeScopeRef.current === scopeKey) {
      setMemKey('');
      setMemValue('');
      const refreshed = await loadNexV2Memories();
      setMemories(refreshed);
    }
  };

  const handleDeleteMemory = async (id: string) => {
    const ok = await deleteNexV2Memory(id);
    if (ok) {
      setMemories((prev) => prev.filter((item) => item.id !== id));
    }
  };

  const recordReceipt = useCallback((receipt: NexV2ActionReceipt | null) => {
    if (!receipt) return;
    setReceipts((prev) => {
      const idx = prev.findIndex((item) => item.receipt_id === receipt.receipt_id);
      if (idx >= 0) {
        return prev.map((item, i) => (i === idx ? receipt : item));
      }
      return [...prev, receipt];
    });
  }, []);

  const handleRunReadHud = useCallback(async () => {
    setRunningAction(true);
    try {
      const receipt = await runNexV2Action(
        'read_hud_summary',
        projectId ? { project_id: projectId } : {},
        true,
      );
      recordReceipt(receipt);
    } finally {
      setRunningAction(false);
    }
  }, [projectId, recordReceipt]);

  const clearTurnProposal = (index: number) => {
    setHistory((prev) =>
      prev.map((turn, idx) => (idx === index ? { ...turn, proposal: undefined } : turn)),
    );
  };

  const handleConfirmProposal = async (index: number, proposal: NexV2ActionProposal) => {
    clearTurnProposal(index);
    const receipt = await runNexV2Action(
      'open_nexus_surface',
      proposal.target ? { target: proposal.target } : {},
      true,
    );
    if (receipt?.status === 'APPROVED' && activeScopeRef.current === scopeKey)
      onConfirmProposal?.(proposal);
    recordReceipt(receipt);
  };

  const handleDismissProposal = async (index: number, proposal: NexV2ActionProposal) => {
    clearTurnProposal(index);
    const receipt = await runNexV2Action(
      'open_nexus_surface',
      proposal.target ? { target: proposal.target } : {},
      false,
    );
    recordReceipt(receipt);
  };

  const toggleMemory = () => {
    setMemoryOpen((prev) => {
      const next = !prev;
      if (next) setReceiptsOpen(false);
      return next;
    });
  };

  const toggleReceipts = () => {
    setReceiptsOpen((prev) => {
      const next = !prev;
      if (next) setMemoryOpen(false);
      return next;
    });
  };

  const quickPrompts = [
    t('nexV2.chatPromptQuotas'),
    t('nexV2.chatPromptAttention'),
    t('nexV2.chatPromptAgents'),
  ];

  // Keep the saved and temporary drafts in state. No sensitive nodes or
  // actions, including disclosure through accessibility APIs, remain mounted.
  if (privacyMode)
    return (
      <div className={styles.chatContainer} data-nex-chat data-nex-chat-private>
        <div className={styles.chatMessages}>
          <div className={styles.welcomeBox}>
            <div className={styles.welcomeHeader}>
              <LockKeyhole size={16} className={styles.welcomeIcon} aria-hidden="true" />
              <strong className={styles.welcomeTitle}>{t('nexV2.privacyModeLabel')}</strong>
            </div>
            <p className={styles.chatText} role="status">
              {t('nexV2.chatPrivate')}
            </p>
            {onOpenSettings && (
              <div className={styles.promptChips}>
                <button
                  className={styles.smallBtn + ' ' + styles.copyReplyButton}
                  type="button"
                  onClick={onOpenSettings}
                >
                  {t('nexV2.openSettingsLabel')}
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    );

  if (costReview)
    return (
      <NexCostReview
        review={costReview}
        onCancel={() => {
          restoreCostFocus.current = true;
          setCostReview(null);
        }}
        onConfirm={() =>
          void submitMessage(
            costReview.message,
            costReview.replaceSequence,
            costReview.regenerate,
            costReview,
          )
        }
      />
    );

  if (writing?.scope === scopeKey)
    return (
      <React.Suspense fallback={<p role="status">{t('nexWriting:open')}</p>}>
        <NexWritingPanel
          key={scopeKey}
          projectId={projectId}
          initialText={writing.text}
          onSendingChange={onSendingChange}
          onClose={() => {
            restoreWritingFocus.current = true;
            setWriting(null);
          }}
        />
      </React.Suspense>
    );

  if (maestroScope === scopeKey && projectId)
    return (
      <NexMaestroPanel
        key={scopeKey}
        projectId={projectId}
        onReceipt={recordReceipt}
        onClose={() => {
          restoreMaestroFocus.current = true;
          setMaestroScope(null);
        }}
      />
    );

  if (picking && onSelectThread)
    return (
      <NexConversationPicker
        initial={{ projectId, conversationId, label: conversationLabel ?? '' }}
        onSelect={(next) => {
          setPicking(false);
          onSelectThread(next);
        }}
        onClose={() => setPicking(false)}
      />
    );
  return (
    <div className={styles.chatContainer} data-nex-chat>
      <div className={styles.toolbar}>
        {onSelectThread && (
          <button
            type="button"
            data-nex-threads
            className={`${styles.toolbarBtn} ${styles.threadName}`}
            disabled={
              sending ||
              clearing ||
              loadingSaved ||
              !!input ||
              !!temporaryDraft ||
              !persistConversation ||
              editingSequence !== null
            }
            onClick={() => setPicking(true)}
            aria-label={t('nexV2.threads')}
          >
            <span className={styles.threadName}>
              {conversationLabel || (projectId ? projectId : t('nexV2.threadGlobal'))} ·{' '}
              {t('nexV2.threads')}
            </span>
          </button>
        )}
        <button
          type="button"
          className={styles.toolbarBtn}
          ref={writingTrigger}
          data-nex-writing-open
          disabled={sending || clearing || editingSequence !== null}
          onClick={() => {
            const field = chatInputRef.current;
            const text =
              field && field.selectionEnd > field.selectionStart
                ? input.slice(field.selectionStart, field.selectionEnd)
                : input;
            setWriting({ scope: scopeKey, text });
          }}
        >
          <Pencil size={12} aria-hidden="true" />
          {t('nexWriting:open')}
        </button>
        <div className={styles.toolbarGroup}>
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-expanded={memoryOpen}
            aria-label={t('nexV2.memoryToggleLabel')}
            data-nex-memory-toggle
            onClick={toggleMemory}
          >
            <Bookmark size={12} aria-hidden="true" />
            <span>
              {t('nexV2.memoryToggleShort')} ({memories.length})
            </span>
          </button>
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-expanded={receiptsOpen}
            aria-label={t('nexV2.receiptsToggleLabel')}
            data-nex-receipts-toggle
            onClick={toggleReceipts}
          >
            <History size={12} aria-hidden="true" />
            <span>
              {t('nexV2.receiptsToggleShort')} ({visibleReceipts.length})
            </span>
          </button>
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-label={t('nexV2.chatPersistenceToggleLabel')}
            aria-pressed={persistConversation}
            title={t(
              persistConversation
                ? 'nexV2.chatPersistenceSavedHint'
                : 'nexV2.chatPersistenceTemporaryHint',
            )}
            data-nex-chat-persistence-toggle
            onClick={handleTogglePersistence}
            disabled={sending || clearing || editingSequence !== null}
          >
            <Database size={12} aria-hidden="true" />
            <span>
              {t(
                persistConversation
                  ? 'nexV2.chatPersistenceSaved'
                  : 'nexV2.chatPersistenceTemporary',
              )}
            </span>
          </button>
        </div>

        {history.length > 0 && (
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-label={t('nexV2.chatClear')}
            data-nex-chat-clear
            disabled={waiting || !!input || editingSequence !== null}
            onClick={() => void handleClear()}
          >
            <Trash2 size={12} aria-hidden="true" />
            <span>{t('nexV2.chatClear')}</span>
          </button>
        )}

        {projectId && onOpenWorkspaceChat && (
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-label={t('nexV2.openWorkspaceChat')}
            data-nex-chat-open-workspace
            onClick={() => void handleOpenWorkspaceChat()}
            disabled={openingWorkspaceChat}
            aria-busy={openingWorkspaceChat}
            title={t('nexV2.openWorkspaceChatTitle')}
          >
            <ExternalLink size={12} aria-hidden="true" />
            <span>
              {openingWorkspaceChat
                ? t('nexV2.openWorkspaceChatLoading')
                : t('nexV2.openWorkspaceChat')}
            </span>
          </button>
        )}
      </div>

      {workspaceChatError && (
        <p className={styles.handoffError} role="status" data-nex-chat-handoff-error>
          {t('nexV2.openWorkspaceChatError')}
        </p>
      )}

      {memoryOpen && (
        <section className={styles.memoryBox} data-nex-memory-panel>
          <form className={styles.memoryForm} onSubmit={(e) => void handleSaveMemory(e)}>
            <input
              type="text"
              className={styles.smallInput}
              value={memKey}
              onChange={(e) => setMemKey(e.target.value)}
              placeholder={t('nexV2.memoryKeyPlaceholder')}
              aria-label={t('nexV2.memoryKeyPlaceholder')}
              data-nex-memory-key
            />
            <input
              type="text"
              className={styles.smallInput}
              value={memValue}
              onChange={(e) => setMemValue(e.target.value)}
              placeholder={t('nexV2.memoryValuePlaceholder')}
              aria-label={t('nexV2.memoryValuePlaceholder')}
              data-nex-memory-value
            />
            <button type="submit" className={styles.primarySmallBtn} data-nex-memory-save>
              {t('nexV2.memorySaveBtn')}
            </button>
          </form>
          {memories.length === 0 ? (
            <p className={styles.emptyText}>{t('nexV2.memoryEmpty')}</p>
          ) : (
            <ul className={styles.memoryList}>
              {memories.map((entry) => (
                <li key={entry.id} className={styles.memoryItem}>
                  <span className={styles.memoryText}>
                    <strong>{entry.key}:</strong> {entry.value}
                  </span>
                  <button
                    type="button"
                    className={styles.smallBtn}
                    aria-label={t('nexV2.memoryDeleteBtn')}
                    data-nex-memory-delete={entry.id}
                    onClick={() => void handleDeleteMemory(entry.id)}
                  >
                    <X size={12} aria-hidden="true" />
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}

      {receiptsOpen && (
        <NexReceiptsPanel
          receipts={visibleReceipts}
          privacyMode={privacyMode}
          runningAction={runningAction}
          onRunReadHud={() => void handleRunReadHud()}
          maestroTrigger={maestroTrigger}
          onOpenMaestro={
            projectId && !privacyMode && !sending && !clearing
              ? () => setMaestroScope(scopeKey)
              : undefined
          }
        />
      )}

      <p
        className={styles.chatModeNotice}
        role="status"
        data-nex-chat-mode={persistConversation ? 'saved' : 'temporary'}
      >
        {t(
          persistConversation
            ? 'nexV2.chatPersistenceSavedHint'
            : 'nexV2.chatPersistenceTemporaryHint',
        )}
      </p>

      <div
        ref={chatMessagesRef}
        className={styles.chatMessages}
        data-nex-chat-messages
        role="log"
        aria-label={t('nexV2.chatHistoryLabel')}
        aria-live="polite"
        aria-relevant="additions text"
        onScroll={(event) => {
          const messageList = event.currentTarget;
          const followsLatest =
            messageList.scrollHeight - messageList.scrollTop - messageList.clientHeight <= 32;
          followsLatestMessageRef.current = followsLatest;
          setShowLatestButton(!followsLatest && history.length > 0);
        }}
      >
        {history.length === 0 ? (
          <div className={styles.welcomeBox}>
            <div className={styles.welcomeHeader}>
              <Sparkles size={14} className={styles.welcomeIcon} aria-hidden="true" />
              <strong className={styles.welcomeTitle}>{t('nexV2.chatWelcomeTitle')}</strong>
            </div>
            <p className={styles.emptyText}>{t('nexV2.chatEmpty')}</p>
            <div className={styles.promptChips} data-nex-quick-prompts>
              {quickPrompts.map((prompt) => (
                <button
                  key={prompt}
                  type="button"
                  className={styles.promptChip}
                  disabled={waiting || !!input || retrySeconds(prompt) > 0}
                  onClick={() => void submitMessage(prompt)}
                >
                  {prompt}
                </button>
              ))}
            </div>
          </div>
        ) : (
          history.map((turn, idx) => (
            <div key={`${turn.role}-${idx}`} className={styles.chatMessage} data-role={turn.role}>
              <span className={styles.chatRole}>
                {turn.role === 'user' ? t('nexV2.chatUserRole') : t('nexV2.chatAssistantRole')}
              </span>
              {turn.role === 'assistant' ? (
                <div
                  className={styles.chatText}
                  dangerouslySetInnerHTML={{ __html: renderAssistantMarkdown(turn.content) }}
                />
              ) : (
                <p className={styles.chatText}>{turn.content}</p>
              )}
              {turn.incomplete && !sending && (
                <span role="status" className={styles.sourceLabel}>
                  {t('nexV2.chatIncomplete')}
                </span>
              )}
              {turn.provider && <span className={styles.sourceLabel}>{turn.provider}</span>}
              {turn.role === 'user' &&
                idx === history.length - 2 &&
                history[history.length - 1]?.role === 'assistant' &&
                turn.sequence !== undefined && (
                  <button
                    type="button"
                    className={styles.smallBtn}
                    aria-label={t('nexV2.chatEditLatest')}
                    data-nex-chat-edit-latest
                    disabled={waiting || !!input}
                    onClick={() => handleEditLatest(turn)}
                  >
                    <Pencil size={12} aria-hidden="true" />
                    {t('nexV2.chatEditLatest')}
                  </button>
                )}
              {turn.role === 'assistant' && turn.source && turn.source !== 'unavailable' && (
                <span className={styles.sourceLabel} data-nex-chat-source={turn.source}>
                  {t('nexV2.chatSourceLabel')}:{' '}
                  {turn.source === 'nexus_snapshot'
                    ? t('nexV2.chatSourceSnapshot')
                    : turn.source === 'configured_model'
                      ? t('nexV2.chatSourceModel')
                      : t('nexV2.chatSourceStored')}
                </span>
              )}
              {turn.role === 'assistant' &&
                turn.content &&
                (!sending || idx < history.length - 1) && (
                  <div className={styles.promptChips}>
                    <NexCopyReplyButton key={turn.content} text={turn.content} />
                    {idx === history.length - 1 &&
                      !waiting &&
                      !input &&
                      editingSequence === null &&
                      !turn.incomplete &&
                      !turn.proposal &&
                      !turn.recovery &&
                      !turn.setup_assistance &&
                      turn.source &&
                      turn.source !== 'unavailable' &&
                      history[idx - 1]?.role === 'user' &&
                      retrySeconds(history[idx - 1].content) === 0 &&
                      (!persistConversation || history[idx - 1]?.sequence !== undefined) && (
                        <NexRegenerateReply
                          key={history[idx - 1]?.sequence ?? 'temporary'}
                          onConfirm={() => {
                            const question = history[idx - 1];
                            if (question)
                              void submitMessage(question.content, question.sequence, true);
                          }}
                        />
                      )}
                  </div>
                )}
              {turn.setup_assistance && idx === history.length - 1 && (
                <NexChatSetupCard
                  assistance={turn.setup_assistance}
                  onOpenResources={onOpenResources}
                  onOpenSettings={onOpenSettings}
                  onConfigured={() => {
                    if (activeScopeRef.current !== scopeKey || latestTurnRef.current !== turn)
                      return;
                    const question = history[idx - 1];
                    if (question?.role === 'user') {
                      setInput((draft) => draft || question.content);
                      chatInputRef.current?.focus();
                    }
                    setHistory((prev) =>
                      prev.map((item) =>
                        item === turn
                          ? {
                              ...item,
                              content: t('nexV2.setupCompleted'),
                              setup_assistance: undefined,
                            }
                          : item,
                      ),
                    );
                  }}
                />
              )}
              {turn.recovery && idx === history.length - 1 && (
                <NexChatRecoveryCard
                  key={turn.recovery.command}
                  recovery={turn.recovery}
                  onRecovered={async () => {
                    if (activeScopeRef.current !== scopeKey || latestTurnRef.current !== turn)
                      return;
                    onCoreReconnected?.();
                    const saved = turn.requestId
                      ? await reconcileNexReply(projectId, turn.requestId, conversationId)
                      : null;
                    if (activeScopeRef.current !== scopeKey) return;
                    if (!saved) {
                      setHistory((prev) =>
                        prev.map((item) =>
                          item === turn
                            ? {
                                ...item,
                                content: t('nexV2.chatDeliveryUnknown'),
                                recovery: undefined,
                                incomplete: true,
                              }
                            : item,
                        ),
                      );
                      return;
                    }
                    const refreshed = await loadNexV2Conversation(projectId, conversationId);
                    if (
                      activeScopeRef.current === scopeKey &&
                      refreshed &&
                      refreshed.length > 0 &&
                      !submitLockRef.current
                    ) {
                      setHistory((prev) => (prev.at(-1) === turn ? refreshed : prev));
                    }
                  }}
                />
              )}
              {turn.proposal && (
                <div className={styles.proposalBox} data-nex-proposal={turn.proposal.id || 'item'}>
                  <strong>{turn.proposal.title}</strong>
                  {turn.proposal.description && (
                    <p className={styles.emptyText}>{turn.proposal.description}</p>
                  )}
                  <div className={styles.proposalActions}>
                    <button
                      type="button"
                      className={styles.primarySmallBtn}
                      data-nex-proposal-confirm
                      onClick={() => void handleConfirmProposal(idx, turn.proposal!)}
                    >
                      {t('nexV2.proposalConfirmBtn')}
                    </button>
                    <button
                      type="button"
                      className={styles.smallBtn}
                      data-nex-proposal-dismiss
                      onClick={() => void handleDismissProposal(idx, turn.proposal!)}
                    >
                      {t('nexV2.proposalDismissBtn')}
                    </button>
                  </div>
                </div>
              )}
            </div>
          ))
        )}
      </div>

      {showLatestButton && (
        <button
          type="button"
          className={`${styles.smallBtn} ${styles.latestButton}`}
          aria-label={t('nexV2.chatGoLatest')}
          data-nex-chat-go-latest
          onClick={handleGoToLatest}
        >
          <ArrowDown size={12} aria-hidden="true" />
          {t('nexV2.chatGoLatest')}
        </button>
      )}

      {editingSequence !== null && (
        <div className={styles.editingNotice} role="status" data-nex-chat-editing>
          <span>{t('nexV2.chatEditingNotice')}</span>
          <button
            type="button"
            className={styles.smallBtn}
            data-nex-chat-edit-cancel
            onClick={handleCancelEdit}
          >
            {t('nexV2.chatCancelEdit')}
          </button>
        </div>
      )}

      {chatEditError && (
        <p className={styles.chatEditError} role="alert" data-nex-chat-edit-error={chatEditError}>
          {t(
            chatEditError === 'interrupted'
              ? 'nexV2.chatDeliveryUnknown'
              : chatEditError === 'unconfirmed'
                ? 'nexV2.chatRegenerateFailed'
                : chatEditError === 'clear'
                  ? 'nexV2.chatClearFailed'
                  : chatEditError === 'conflict'
                    ? 'nexV2.chatEditConflict'
                    : 'nexV2.chatEditFailed',
          )}
        </p>
      )}

      {loadFailed && persistConversation && (
        <div className={styles.chatRequestError} role="alert" data-nex-history-error>
          <p className={styles.chatRequestErrorText}>{t('nexV2.chatHistoryFailed')}</p>
          <button
            type="button"
            className={styles.primarySmallBtn}
            disabled={loadingSaved}
            data-nex-history-retry
            onClick={() => {
              setLoadingSaved(true);
              setEditingSequence(null);
              setReload((version) => version + 1);
            }}
          >
            {t('nexV2.chatErrorRetry')}
          </button>
        </div>
      )}

      {requestError && (
        <div className={styles.chatRequestError} role="alert" data-nex-chat-request-error>
          <p className={styles.chatRequestErrorText}>{t(chatErrorMessageKey[requestError])}</p>
          {input.trim() && (
            <button
              type="button"
              className={styles.primarySmallBtn}
              disabled={waiting || remaining > 0}
              data-nex-chat-request-retry
              onClick={() => void submitMessage(input, editingSequence ?? undefined)}
            >
              {t('nexV2.chatErrorRetry')}
              {remaining > 0 &&
                t('nexV2.chatRetrySeconds', {
                  seconds: new Intl.NumberFormat(language).format(remaining),
                })}
            </button>
          )}
        </div>
      )}

      <form className={styles.chatForm} onSubmit={(e) => void handleSubmit(e)}>
        <textarea
          ref={chatInputRef}
          className={styles.chatInput}
          value={input}
          readOnly={sending || clearing}
          aria-busy={sending || clearing}
          onChange={(event) => {
            setInput(event.target.value);
            setChatRequestError(null);
            setChatEditError(null);
          }}
          onKeyDown={(event) => {
            if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              void submitMessage(input, editingSequence ?? undefined);
            }
          }}
          placeholder={t('nexV2.chatPlaceholder')}
          aria-label={t('nexV2.chatPlaceholder')}
          rows={Math.min(5, Math.max(2, input.split('\n').length))}
          maxLength={8000}
          data-nex-chat-input
        />
        <React.Suspense fallback={null}>
          <NexDictation
            sessionKey={`${projectId}:${conversationId}`}
            disabled={waiting || sending}
            onSaid={(said) => setInput((draft) => appendDictation(draft, said).slice(0, 8000))}
          />
        </React.Suspense>
        {sending ? (
          <button
            type="button"
            className={styles.sendBtn}
            onClick={() => pendingRequest.current?.controller.abort()}
          >
            {t('nexV2.chatCancel')}
          </button>
        ) : (
          <button
            type="submit"
            className={styles.sendBtn}
            disabled={waiting || remaining > 0 || !input.trim()}
            data-nex-chat-send
          >
            <Send size={13} aria-hidden="true" />
            <span>{t('nexV2.chatSend')}</span>
          </button>
        )}
      </form>
    </div>
  );
};
