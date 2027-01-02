import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp } from 'lucide-react';
import { Toaster } from 'sonner';
import { isPlainShell } from '../shared/runtimeAgent';
import type { RuntimeSession } from '../types';
import { useNexHubStatus } from '../notifications/nexHubRouting';
import { sanitizeAttentionText } from './attentionText';
import { attentionToastKey } from './attentionToastModel';
import { AttentionNotificationCard } from './AttentionNotificationCard';
import { shouldRenderAttentionCard } from './attentionActions';
import styles from './AttentionNotificationManager.module.scss';

export interface AttentionNotificationManagerProps {
  runtimes: RuntimeSession[];
  focusedProjectId?: string;
  onFocusRuntime: (runtimeId: string) => void;
}

const priorityRank = (runtime: RuntimeSession): number => {
  if (runtime.attention_reason === 'APPROVAL') return 0;
  if (runtime.attention_reason === 'QUESTION') return 1;
  if (runtime.attention_reason === 'ERROR' || runtime.state === 'FAILED') return 2;
  return 3;
};

export const AttentionNotificationManager: React.FC<AttentionNotificationManagerProps> = ({
  runtimes,
  onFocusRuntime,
}) => {
  const { t } = useTranslation();
  const nexHubStatus = useNexHubStatus();
  const [dismissedFingerprints, setDismissedFingerprints] = useState<string[]>([]);
  const [activeRuntimeId, setActiveRuntimeId] = useState<string | null>(null);
  const [collapsed, setCollapsed] = useState(false);

  // Universal attention delivery: all honest needs_user waits across all projects.
  // When NEX is actively running as the centralized notification hub, suppress
  // redundant floating workspace cards so the user receives one clean signal in NEX.
  const deckRuntimes = useMemo(() => {
    if (nexHubStatus.active) return [];
    const uniqueByRuntime = new Map<string, RuntimeSession>();
    for (const runtime of runtimes) {
      if (!shouldRenderAttentionCard(runtime)) continue;
      if (isPlainShell(runtime)) continue;
      if (!sanitizeAttentionText(runtime.attention_context, '')) continue;
      const key = attentionToastKey(runtime);
      if (dismissedFingerprints.includes(key)) continue;
      if (!uniqueByRuntime.has(runtime.runtime_id)) {
        uniqueByRuntime.set(runtime.runtime_id, runtime);
      }
    }
    return [...uniqueByRuntime.values()].sort((a, b) => {
      const rankDelta = priorityRank(a) - priorityRank(b);
      if (rankDelta !== 0) return rankDelta;
      const aTime = Date.parse(a.updated_at || a.started_at || '') || 0;
      const bTime = Date.parse(b.updated_at || b.started_at || '') || 0;
      return aTime - bTime;
    });
  }, [runtimes, dismissedFingerprints, nexHubStatus.active]);

  useEffect(() => {
    if (deckRuntimes.length === 0) {
      setCollapsed(false);
      setActiveRuntimeId(null);
      return;
    }
    if (!activeRuntimeId || !deckRuntimes.some((item) => item.runtime_id === activeRuntimeId)) {
      setActiveRuntimeId(deckRuntimes[0].runtime_id);
    }
  }, [deckRuntimes, activeRuntimeId]);

  const handleDismiss = useCallback(
    (runtimeId: string) => {
      const runtime = runtimes.find((item) => item.runtime_id === runtimeId);
      const key = runtime ? attentionToastKey(runtime) : runtimeId;
      setDismissedFingerprints((prev) => (prev.includes(key) ? prev : [...prev, key]));
    },
    [runtimes],
  );

  const activeIndex = Math.max(
    0,
    deckRuntimes.findIndex((item) => item.runtime_id === activeRuntimeId),
  );
  const current = deckRuntimes[activeIndex];
  const total = deckRuntimes.length;
  const remaining = Math.max(0, total - 1);

  const step = (delta: number) => {
    if (total <= 1) return;
    const nextIndex = (activeIndex + delta + total) % total;
    setActiveRuntimeId(deckRuntimes[nextIndex].runtime_id);
  };

  return createPortal(
    <div className="nx-attention-toaster-root">
      <Toaster
        position="top-right"
        expand={false}
        richColors={false}
        gap={10}
        visibleToasts={2}
        offset={{ top: 54, right: 16 }}
        toastOptions={{
          className: 'nx-sonner-toast-wrapper',
          unstyled: true,
        }}
      />
      {current ? (
        <section
          className={styles.deck}
          aria-label={t('attention.deckLabel')}
          data-attention-deck
          data-collapsed={collapsed ? 'true' : 'false'}
        >
          {collapsed ? (
            <button
              type="button"
              className={styles.collapsedChip}
              onClick={() => setCollapsed(false)}
              aria-expanded="false"
            >
              <span className={styles.chipDot} aria-hidden="true" />
              <span>{t('attention.expandDeck', { count: total })}</span>
              <ChevronDown size={14} aria-hidden="true" />
            </button>
          ) : (
            <>
              <AttentionNotificationCard
                key={attentionToastKey(current)}
                runtime={current}
                onFocusRuntime={onFocusRuntime}
                onDismiss={handleDismiss}
              />
              {total > 1 ? (
                <div className={styles.queueBar} role="group" aria-label={t('attention.deckLabel')}>
                  <div className={styles.queueMeta}>
                    <span className={styles.queueCount}>
                      {activeIndex + 1} / {total}
                    </span>
                    <span className={styles.queueText}>
                      {t('attention.moreWaiting', { count: remaining })}
                    </span>
                  </div>
                  <div className={styles.queueActions}>
                    <button
                      type="button"
                      className={styles.queueBtn}
                      aria-label={t('attention.previousQuestion')}
                      title={t('attention.previousQuestion')}
                      onClick={() => step(-1)}
                    >
                      <ChevronLeft size={15} aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      className={styles.queueBtn}
                      aria-label={t('attention.nextQuestion')}
                      title={t('attention.nextQuestion')}
                      onClick={() => step(1)}
                    >
                      <ChevronRight size={15} aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      className={styles.queueBtn}
                      aria-label={t('attention.collapseDeck')}
                      title={t('attention.collapseDeck')}
                      aria-expanded="true"
                      onClick={() => setCollapsed(true)}
                    >
                      <ChevronUp size={15} aria-hidden="true" />
                    </button>
                  </div>
                </div>
              ) : (
                <button
                  type="button"
                  className={styles.collapseTop}
                  aria-label={t('attention.collapseDeck')}
                  aria-expanded="true"
                  onClick={() => setCollapsed(true)}
                >
                  <ChevronUp size={13} aria-hidden="true" />
                  <span>{t('attention.collapseDeck')}</span>
                </button>
              )}
            </>
          )}
        </section>
      ) : null}
    </div>,
    document.body,
  );
};
