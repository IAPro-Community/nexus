import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { WorkspaceChatPromotion, WorkspaceChatPromotionStep } from '../../nexus/api';
import { isTeamOver } from './useChatTeam';
import styles from './ChatThread.module.scss';

const tones: Record<string, 'default' | 'brand' | 'success' | 'warning' | 'danger'> = {
  RUNNING: 'brand',
  DONE: 'success',
  FAILED: 'danger',
};

/** An approved team, step by step, as the server records it. */
export const ChatTeamTracker: React.FC<{
  promotion: WorkspaceChatPromotion;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onDismiss: () => void;
}> = ({ promotion, busy, error, onCancel, onDismiss }) => {
  const { t } = useTranslation();
  const steps = asArray<WorkspaceChatPromotionStep>(promotion.steps);
  return (
    <section
      className={styles.notice}
      aria-label={t('workspaceChat.team')}
      data-tour="chat-team-tracker"
    >
      <div className={styles.line} role="status">
        <strong>
          {t(`workspaceChat.teamStatus.${promotion.status}`, {
            defaultValue: promotion.status,
            done: steps.filter(({ status }) => status === 'DONE').length,
            total: steps.length,
          })}
        </strong>
        {isTeamOver(promotion) ? (
          <Button size="sm" onClick={onDismiss}>
            {t('workspaceChat.teamDismiss')}
          </Button>
        ) : (
          <Button size="sm" disabled={busy} onClick={onCancel}>
            {t('workspaceChat.teamCancel')}
          </Button>
        )}
      </div>
      <ol className={styles.steps}>
        {steps.map((step) => (
          <li key={step.id} className={styles.line}>
            <span>
              {step.title}
              {step.error ? <small>{step.error}</small> : null}
            </span>
            <Badge tone={tones[step.status] ?? 'default'}>
              {t(`workspaceChat.stepStatus.${step.status}`, { defaultValue: step.status })}
            </Badge>
          </li>
        ))}
      </ol>
      {promotion.error || error ? (
        <p className={styles.error} role="alert">
          {error || promotion.error}
        </p>
      ) : null}
    </section>
  );
};
