import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Bookmark, ExternalLink, History, Send, Sparkles, Trash2, X } from 'lucide-react';
import type {
  NexV2ActionProposal,
  NexV2ActionReceipt,
  NexV2ChatTurn,
  NexV2PersonalMemoryEntry,
} from './nexV2Types';
import {
  clearNexV2Conversation,
  deleteNexV2Memory,
  loadNexV2Conversation,
  loadNexV2Memories,
  loadNexV2Receipts,
  runNexV2Action,
  saveNexV2Memory,
  sendNexV2Chat,
} from './nexV2Client';
import { NexChatRecoveryCard } from './NexChatRecoveryCard';
import { NexChatSetupCard } from './NexChatSetupCard';
import { NexReceiptsPanel } from './NexReceiptsPanel';
import styles from './NexChatTab.module.scss';

export interface NexChatTabProps {
  projectId?: string;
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
  /** Opens the persisted Workspace Chat surface (single conversation home). */
  onOpenWorkspaceChat?: () => void;
}

export const NexChatTab: React.FC<NexChatTabProps> = ({
  projectId = '',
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
}) => {
  const { t } = useTranslation();
  const [input, setInput] = useState('');
  const [sending, setSending] = useState(false);
  const [history, setHistory] = useState<NexV2ChatTurn[]>(initialHistory ?? []);
  const [memories, setMemories] = useState<NexV2PersonalMemoryEntry[]>(initialMemories ?? []);
  const [memoryOpen, setMemoryOpen] = useState(false);
  const [memKey, setMemKey] = useState('');
  const [memValue, setMemValue] = useState('');
  const [receipts, setReceipts] = useState<NexV2ActionReceipt[]>(initialReceipts ?? []);
  const [receiptsOpen, setReceiptsOpen] = useState(initialReceiptsOpen);
  const [runningAction, setRunningAction] = useState(false);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    let active = true;
    if (initialHistory === undefined) {
      void loadNexV2Conversation(projectId).then((turns) => {
        if (active && turns.length > 0) {
          setHistory(turns);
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
      abortRef.current?.abort();
      onSendingChange?.(false);
    };
  }, [initialHistory, initialMemories, initialReceipts, onSendingChange, projectId]);

  const submitMessage = useCallback(
    async (rawText: string, baseHistory?: NexV2ChatTurn[]) => {
      const trimmed = rawText.trim();
      if (!trimmed || sending) return;

      const controller = new AbortController();
      abortRef.current = controller;
      const userTurn: NexV2ChatTurn = { role: 'user', content: trimmed };
      const priorHistory = baseHistory ?? history;
      setHistory([...priorHistory, userTurn]);
      setInput('');
      setSending(true);
      onSendingChange?.(true);

      const reply = await sendNexV2Chat(trimmed, priorHistory, projectId, {
        persist: true,
        signal: controller.signal,
      });
      if (abortRef.current === controller) {
        abortRef.current = null;
      }
      setSending(false);
      onSendingChange?.(false);
      if (!reply.aborted && !reply.offline && reply.source !== 'unavailable' && reply.answer) {
        onReplyResolved?.();
      }

      const replyContent = reply.aborted
        ? t('nexV2.chatAbortedReply')
        : reply.recovery?.kind === 'auth_required'
          ? t('nexV2.chatAuthErrorReply')
          : reply.recovery?.kind === 'core_error'
            ? reply.answer || t('nexV2.chatCoreErrorReply')
            : reply.offline || !reply.answer
              ? t('nexV2.chatOfflineReply')
              : reply.answer;

      setHistory((prev) => [
        ...prev,
        {
          role: 'assistant',
          content: replyContent,
          source: reply.source,
          proposal: reply.proposal,
          setup_assistance: reply.setup_assistance,
          recovery: reply.recovery,
        },
      ]);
    },
    [history, onReplyResolved, onSendingChange, projectId, sending, t],
  );

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    await submitMessage(input);
  };

  const handleClear = useCallback(async () => {
    const ok = await clearNexV2Conversation(projectId);
    if (ok) setHistory([]);
  }, [projectId]);

  const handleSaveMemory = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!memKey.trim() || !memValue.trim()) return;
    const saved = await saveNexV2Memory(memKey.trim(), memValue.trim());
    if (saved) {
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
    onConfirmProposal?.(proposal);
    clearTurnProposal(index);
    const receipt = await runNexV2Action(
      'open_nexus_surface',
      proposal.target ? { target: proposal.target } : {},
      true,
    );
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

  return (
    <div className={styles.chatContainer} data-nex-chat>
      <div className={styles.toolbar}>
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
              {t('nexV2.receiptsToggleShort')} ({receipts.length})
            </span>
          </button>
        </div>

        {history.length > 0 && (
          <button
            type="button"
            className={styles.toolbarBtn}
            aria-label={t('nexV2.chatClear')}
            data-nex-chat-clear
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
            onClick={onOpenWorkspaceChat}
            title={t('nexV2.openWorkspaceChatTitle')}
          >
            <ExternalLink size={12} aria-hidden="true" />
            <span>{t('nexV2.openWorkspaceChat')}</span>
          </button>
        )}
      </div>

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
                    <strong>{entry.key}:</strong>{' '}
                    {privacyMode ? t('nexV2.privacyMasked') : entry.value}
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
          receipts={receipts}
          privacyMode={privacyMode}
          runningAction={runningAction}
          onRunReadHud={() => void handleRunReadHud()}
        />
      )}

      <div className={styles.chatMessages} data-nex-chat-messages>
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
                  disabled={sending}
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
              <p className={styles.chatText}>{turn.content}</p>
              {turn.setup_assistance && (
                <NexChatSetupCard
                  assistance={turn.setup_assistance}
                  onOpenResources={onOpenResources}
                  onOpenSettings={onOpenSettings}
                  onConfigured={() => {
                    const retryText = [...history.slice(0, idx)]
                      .reverse()
                      .find((item) => item.role === 'user')?.content;
                    if (retryText) {
                      const trimmedHistory = history.slice(0, Math.max(0, idx - 1));
                      return submitMessage(retryText, trimmedHistory);
                    }
                    setHistory((prev) =>
                      prev.map((item, itemIdx) =>
                        itemIdx === idx
                          ? {
                              ...item,
                              content: t('nexV2.setupCompleted'),
                              setup_assistance: undefined,
                            }
                          : item,
                      ),
                    );
                    return undefined;
                  }}
                />
              )}
              {turn.recovery && (
                <NexChatRecoveryCard
                  recovery={turn.recovery}
                  onRecovered={() => {
                    onCoreReconnected?.();
                    const retryText = [...history.slice(0, idx)]
                      .reverse()
                      .find((item) => item.role === 'user')?.content;
                    if (retryText) {
                      const trimmedHistory = history.slice(0, Math.max(0, idx - 1));
                      return submitMessage(retryText, trimmedHistory);
                    }
                    return undefined;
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

      <form className={styles.chatForm} onSubmit={(e) => void handleSubmit(e)}>
        <input
          type="text"
          className={styles.chatInput}
          value={input}
          onChange={(event) => setInput(event.target.value)}
          placeholder={t('nexV2.chatPlaceholder')}
          aria-label={t('nexV2.chatPlaceholder')}
          data-nex-chat-input
        />
        {sending ? (
          <button
            type="button"
            className={styles.sendBtn}
            onClick={() => abortRef.current?.abort()}
          >
            {t('nexV2.chatCancel')}
          </button>
        ) : (
          <button
            type="submit"
            className={styles.sendBtn}
            disabled={!input.trim()}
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
