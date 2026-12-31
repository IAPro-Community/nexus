import React from 'react';
import { useTranslation } from 'react-i18next';
import { X } from 'lucide-react';
import './nexCompanionMessages';
import type { NexV2HudAlert } from './nexV2Types';
import styles from './NexNotificationBubble.module.scss';

export interface NexNotificationBubbleProps {
  alert: NexV2HudAlert | null;
  pendingCount?: number;
  doNotDisturb: boolean;
  privacyMode?: boolean;
  panelOpen: boolean;
  offline: boolean;
  onDismiss: (fingerprint: string) => void;
  onOpenAttention: () => void;
  /** Opens the session that asks for the person. */
  onOpenSession?: (runtimeId: string) => void;
}

export const NexNotificationBubble: React.FC<NexNotificationBubbleProps> = ({
  alert,
  pendingCount = 0,
  doNotDisturb,
  privacyMode = false,
  panelOpen,
  offline,
  onDismiss,
  onOpenAttention,
  onOpenSession,
}) => {
  const { t } = useTranslation();

  if (doNotDisturb || panelOpen || offline || !alert) {
    return null;
  }

  const severity = (alert.severity || 'INFO').toUpperCase();
  const runtimeId = onOpenSession ? alert.runtime_id : undefined;
  const profilePart = privacyMode && alert.profile ? t('nexV2.privacyMasked') : alert.profile;
  const title =
    [alert.provider, profilePart].filter(Boolean).join(' · ') || alert.category || 'Nexus';

  return (
    <aside
      className={styles.bubble}
      data-severity={severity}
      role="status"
      aria-live="polite"
      aria-label={t('nexV2.bubbleLabel')}
    >
      <div className={styles.content}>
        <div className={styles.titleRow}>
          <span className={styles.title}>{title}</span>
          {pendingCount > 1 && <span className={styles.moreBadge}>+{pendingCount - 1}</span>}
        </div>
        {(alert.reason_key || alert.reason) && (
          <p className={styles.reason}>{alert.reason_key ? t(alert.reason_key) : alert.reason}</p>
        )}
      </div>
      <div className={styles.actions}>
        <button
          type="button"
          className={styles.openBtn}
          data-nex-bubble-open
          onClick={() => (runtimeId ? onOpenSession?.(runtimeId) : onOpenAttention())}
        >
          {runtimeId ? t('nexCompanion:openSession') : t('nexV2.bubbleOpen')}
        </button>
        <button
          type="button"
          className={styles.dismissBtn}
          aria-label={t('nexV2.bubbleDismiss')}
          onClick={() => onDismiss(alert.fingerprint)}
        >
          <X size={14} aria-hidden="true" />
        </button>
      </div>
    </aside>
  );
};
