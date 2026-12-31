import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { NexV2CostConfirmation } from './nexV2Types';
import styles from './NexChatTab.module.scss';
import './nexPanelMessages';

export interface PendingNexCost {
  confirmation: NexV2CostConfirmation;
  message: string;
  requestId?: string;
  replaceSequence?: number;
  regenerate: boolean;
}

export function NexCostReview({
  review,
  onCancel,
  onConfirm,
}: {
  review: PendingNexCost;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  const { t, i18n } = useTranslation();
  const language = i18n.resolvedLanguage ?? i18n.language;
  const cancel = useRef<HTMLButtonElement>(null);
  const { provider, profile, model, microUSD, samples, expiresAt } = review.confirmation;
  const [expired, setExpired] = useState(false);
  useEffect(() => {
    cancel.current?.focus();
    const timer = window.setTimeout(() => setExpired(true), Math.max(0, expiresAt - Date.now()));
    return () => window.clearTimeout(timer);
  }, [expiresAt]);

  return (
    <section
      className={styles.chatContainer}
      data-nex-cost-review
      aria-label={t('nexCost.title')}
      onKeyDown={(event) => {
        if (event.key !== 'Escape') return;
        event.stopPropagation();
        onCancel();
      }}
    >
      <div className={styles.chatMessages}>
        <strong className={styles.welcomeTitle}>{t('nexCost.title')}</strong>
        <p className={styles.chatText}>{t('nexCost.hint')}</p>
        <strong className={styles.chatText}>
          {[provider, profile, model].filter(Boolean).join(' · ')}
        </strong>
        <p className={styles.chatText} role="status">
          {expired
            ? t('nexCost.expired')
            : microUSD === undefined
              ? t('nexCost.unknown')
              : t('nexCost.estimate', {
                  amount: new Intl.NumberFormat(language, {
                    style: 'currency',
                    currency: 'USD',
                    maximumFractionDigits: 6,
                  }).format(microUSD / 1_000_000),
                  samples: new Intl.NumberFormat(language).format(samples),
                })}
        </p>
        <p className={styles.chatText}>{review.message}</p>
      </div>
      <div className={styles.editingNotice}>
        <button
          type="button"
          ref={cancel}
          className={`${styles.smallBtn} ${styles.copyReplyButton}`}
          data-nex-cost-cancel
          onClick={onCancel}
        >
          {t('nexV2.chatCancel')}
        </button>
        <button
          type="button"
          className={`${styles.primarySmallBtn} ${styles.copyReplyButton}`}
          data-nex-cost-confirm
          disabled={expired}
          onClick={() => {
            if (Date.now() >= expiresAt) setExpired(true);
            else onConfirm();
          }}
        >
          {t('nexCost.confirm')}
        </button>
      </div>
    </section>
  );
}
