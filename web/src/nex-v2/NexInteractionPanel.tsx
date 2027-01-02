import React, { useEffect, useLayoutEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Settings, X } from 'lucide-react';
import type { NexOperationalMood } from './motion/nexBrain';
import {
  countAttentionItems,
  hasCriticalAttention,
  resolveLowestQuotaPercent,
  resolveMoodTranslationKey,
} from './nexV2HudHelpers';
import type {
  NexV2ActionProposal,
  NexV2EventEnvelope,
  NexV2HudState,
  NexV2ModelCatalogWatchSnapshot,
  NexV2TabId,
} from './nexV2Types';
import { NexChatTab } from './NexChatTab';
import type { NexSelection } from './NexConversationPicker';
import { NexNowTab } from './NexNowTab';
import { NexToolsTab } from './NexToolsTab';
import { announceNexDrag } from './nexWindowDrag';
import './nexPanelMessages';
import styles from './NexInteractionPanel.module.scss';

export interface NexInteractionPanelProps {
  activeTab: NexV2TabId;
  hidden?: boolean;
  mood?: NexOperationalMood;
  hudState: NexV2HudState | null;
  modelWatch?: NexV2ModelCatalogWatchSnapshot | null;
  events?: NexV2EventEnvelope[];
  privacyMode?: boolean;
  offline: boolean;
  onSelectTab: (tab: NexV2TabId) => void;
  onClose: () => void;
  onOpenSettings: () => void;
  onAckAlert: (fingerprint: string) => void;
  onSnoozeAlert: (fingerprint: string) => void;
  onSendingChange?: (sending: boolean) => void;
  onReplyResolved?: () => void;
  onCoreReconnected?: () => void;
  /** Opens the persisted Workspace Chat surface in the Desktop window. */
  onOpenWorkspaceChat?: (draft: string, projectId: string) => void | Promise<boolean>;
  onOpenSession?: (runtimeId: string) => Promise<boolean>;
  question?: string | null;
  onQuestionTaken?: () => void;
}

const TAB_ORDER: readonly NexV2TabId[] = ['now', 'chat', 'tools'];

export const NexInteractionPanel: React.FC<NexInteractionPanelProps> = ({
  activeTab,
  hidden = false,
  mood = 'idle',
  hudState,
  modelWatch = null,
  events = [],
  privacyMode = false,
  offline,
  onSelectTab,
  onClose,
  onOpenSettings,
  onAckAlert,
  onSnoozeAlert,
  onSendingChange,
  onReplyResolved,
  onCoreReconnected,
  onOpenWorkspaceChat,
  onOpenSession,
  question,
  onQuestionTaken,
}) => {
  const [selection, setSelection] = React.useState<(NexSelection & { origin: string }) | null>(
    null,
  );
  // Keep drafts and temporary mode across tab switches and offline polls.
  // A real project change still replaces the keyed conversation.
  const [chatOrigin, setChatOrigin] = React.useState<string | null>(null);
  const origin = hudState ? (hudState.project_id ?? '') : (chatOrigin ?? '');
  useEffect(() => {
    if (activeTab === 'chat') setChatOrigin(origin);
  }, [activeTab, origin]);
  const activeSelection = selection?.origin === origin ? selection : null;
  const handleConfirmProposal = (proposal: NexV2ActionProposal) => {
    switch (proposal.target) {
      case 'usage':
      case 'alerts':
      case 'resources':
      case 'attention':
      case 'missions':
        onSelectTab('now');
        break;
      case 'settings':
      case 'intelligence':
        onOpenSettings();
        break;
      default:
        break;
    }
  };
  const { t } = useTranslation();
  const tabRefs = useRef<Record<NexV2TabId, HTMLButtonElement | null>>({
    now: null,
    chat: null,
    tools: null,
  });
  const panel = useRef<HTMLElement>(null);
  const lastTab = useRef<NexV2TabId | null>(null);
  useLayoutEffect(() => {
    if (hidden || lastTab.current === activeTab) return;
    lastTab.current = activeTab;
    tabRefs.current[activeTab]?.focus();
  }, [activeTab, hidden]);

  useEffect(() => {
    if (hidden) return;
    const keepFocusVisible = () => {
      const target = document.activeElement;
      if (!(target instanceof HTMLElement) || !panel.current?.contains(target)) return;
      const body = target.closest('[role="tabpanel"]');
      if (!body || !target.matches(':focus-visible')) return;
      const bounds = body.getBoundingClientRect();
      const focus = target.getBoundingClientRect();
      if (focus.bottom > bounds.bottom || focus.top < bounds.top) {
        target.scrollIntoView({ block: 'nearest' });
      }
    };
    window.addEventListener('resize', keepFocusVisible);
    return () => window.removeEventListener('resize', keepFocusVisible);
  }, [hidden]);

  useEffect(() => {
    if (hidden) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !event.defaultPrevented) {
        event.preventDefault();
        onClose();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [hidden, onClose]);

  const handleTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    currentIndex: number,
  ) => {
    let nextIndex = -1;
    if (event.key === 'ArrowRight') nextIndex = (currentIndex + 1) % TAB_ORDER.length;
    else if (event.key === 'ArrowLeft')
      nextIndex = (currentIndex - 1 + TAB_ORDER.length) % TAB_ORDER.length;
    else if (event.key === 'Home') nextIndex = 0;
    else if (event.key === 'End') nextIndex = TAB_ORDER.length - 1;
    if (nextIndex < 0) return;
    event.preventDefault();
    const targetTab = TAB_ORDER[nextIndex];
    onSelectTab(targetTab);
    tabRefs.current[targetTab]?.focus();
  };

  const attentionCount = countAttentionItems(hudState);
  const criticalAttention = hasCriticalAttention(hudState);
  const lowestQuota = resolveLowestQuotaPercent(hudState);
  const agentCount = hudState?.agents.length ?? 0;

  let summaryText = t('nexV2.statusSummaryOffline');
  if (!offline) {
    if (attentionCount > 0) {
      summaryText = t('nexV2.statusSummaryUrgent', { count: attentionCount });
    } else if (lowestQuota !== null) {
      summaryText = t('nexV2.statusSummaryHealthy', {
        count: agentCount,
        quota: `${lowestQuota}%`,
      });
    } else {
      summaryText = t('nexV2.statusSummaryAgentsOnly', { count: agentCount });
    }
  }

  return (
    <section
      ref={panel}
      className={styles.panel}
      hidden={hidden}
      aria-label={t('nexV2.presenceShellLabel')}
      data-nex-panel
      data-active-tab={activeTab}
    >
      <header className={styles.header}>
        <div className={styles.statusStrip} data-mood={mood}>
          <div
            className={styles.statusLead}
            data-wails-draggable="true"
            onPointerDown={announceNexDrag}
          >
            <span className={styles.statusDot} aria-hidden="true" />
            <span className={styles.statusMood}>{t(resolveMoodTranslationKey(mood))}</span>
            <span className={styles.statusDivider} aria-hidden="true">
              ·
            </span>
            <span className={styles.statusSummary}>{summaryText}</span>
          </div>

          <div className={styles.headerActions}>
            <button
              type="button"
              className={styles.iconBtn}
              aria-label={t('nexV2.openSettingsLabel')}
              data-nex-panel-settings
              onClick={onOpenSettings}
            >
              <Settings size={14} aria-hidden="true" />
            </button>
            <button
              type="button"
              className={styles.iconBtn}
              aria-label={t('nexV2.closePanelLabel')}
              data-nex-panel-close
              onClick={onClose}
            >
              <X size={14} aria-hidden="true" />
            </button>
          </div>
        </div>

        <div className={styles.tabList} role="tablist" aria-label={t('nexV2.tabsLabel')}>
          {TAB_ORDER.map((tab, idx) => {
            const labelKey =
              tab === 'chat' ? 'nexV2.tabChat' : tab === 'now' ? 'nexV2.tabNow' : 'nexV2.tabTools';
            const selected = activeTab === tab;
            return (
              <button
                key={tab}
                ref={(el) => {
                  tabRefs.current[tab] = el;
                }}
                type="button"
                role="tab"
                id={`nex-v2-tab-${tab}`}
                aria-selected={selected}
                aria-controls={`nex-v2-tabpanel-${tab}`}
                tabIndex={selected ? 0 : -1}
                data-nex-tab={tab}
                className={styles.tabBtn}
                onClick={() => onSelectTab(tab)}
                onKeyDown={(event) => handleTabKeyDown(event, idx)}
              >
                <span>{t(labelKey)}</span>
                {tab === 'now' && attentionCount > 0 && (
                  <span
                    className={styles.tabBadge}
                    data-severity={criticalAttention ? 'CRITICAL' : 'WARNING'}
                    data-nex-tab-badge={attentionCount}
                  >
                    {attentionCount}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      </header>

      <div
        className={styles.body}
        role="tabpanel"
        id="nex-v2-tabpanel-chat"
        aria-labelledby="nex-v2-tab-chat"
        hidden={activeTab !== 'chat'}
      >
        {(activeTab === 'chat' || chatOrigin === origin) && (
          <NexChatTab
            key={JSON.stringify([
              origin,
              activeSelection?.projectId,
              activeSelection?.conversationId,
            ])}
            projectId={activeSelection?.projectId ?? origin}
            conversationId={activeSelection?.conversationId}
            conversationLabel={activeSelection?.label}
            onSelectThread={(next) => setSelection({ ...next, origin })}
            privacyMode={privacyMode}
            onConfirmProposal={handleConfirmProposal}
            onSendingChange={onSendingChange}
            onReplyResolved={onReplyResolved}
            onOpenResources={() => onSelectTab('now')}
            onOpenSettings={onOpenSettings}
            onCoreReconnected={onCoreReconnected}
            onOpenWorkspaceChat={onOpenWorkspaceChat}
            question={question}
            onQuestionTaken={onQuestionTaken}
          />
        )}
      </div>
      {(['now', 'tools'] as const).map((tab) => (
        <div
          key={tab}
          className={styles.body}
          role="tabpanel"
          id={`nex-v2-tabpanel-${tab}`}
          aria-labelledby={`nex-v2-tab-${tab}`}
          hidden={activeTab !== tab}
        >
          {activeTab === tab && tab === 'now' && (
            <NexNowTab
              hudState={hudState}
              modelWatch={modelWatch}
              events={events}
              offline={offline}
              privacyMode={privacyMode}
              onAckAlert={onAckAlert}
              onSnoozeAlert={onSnoozeAlert}
              onOpenSession={onOpenSession}
            />
          )}

          {activeTab === tab && tab === 'tools' && (
            <NexToolsTab hudState={hudState} offline={offline} privacyMode={privacyMode} />
          )}
        </div>
      ))}
    </section>
  );
};

export default NexInteractionPanel;
