import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import styles from './ChatThread.module.scss';

/**
 * The consent boundary: who does what, the dependencies, the limits and the
 * cost evidence before anything runs. The request itself is the message above.
 */
export interface ChatTeamProposalCardProps {
  busy: boolean;
  error?: string;
  steps: Array<{
    id: string;
    title: string;
    goal: string;
    role?: string;
    dependencies?: string[];
    permissions?: string;
  }>;
  limits?: Record<string, string>;
  cost?: { known: boolean; note?: string };
  onApprove: () => void;
  onDecline: () => void;
  onContinueAlone: () => void;
}

export const ChatTeamProposalCard: React.FC<ChatTeamProposalCardProps> = ({
  busy,
  error,
  steps,
  limits,
  cost,
  onApprove,
  onDecline,
  onContinueAlone,
}) => {
  const { t } = useTranslation();
  return (
    <section
      className={styles.notice}
      aria-label={t('workspaceChat.teamProposalTitle')}
      data-tour="chat-team-proposal"
    >
      <strong>{t('workspaceChat.teamProposalTitle')}</strong>
      <ol className={styles.steps}>
        {steps.map((step, index) => (
          <li key={step.id}>
            <span>
              <strong>
                {index + 1}. {step.title}
              </strong>
              <small>
                {[
                  step.goal,
                  step.role,
                  step.dependencies?.length
                    ? t('workspaceChat.teamProposalDepends', {
                        count: step.dependencies?.length ?? 0,
                      })
                    : '',
                  step.permissions,
                ]
                  .filter((text): text is string => Boolean(text))
                  .map((text) => text.replace(/\.+$/, ''))
                  .join('. ')}
              </small>
            </span>
          </li>
        ))}
      </ol>
      <dl className={styles.facts}>
        {limits && Object.values(limits).some(Boolean) ? (
          <>
            <dt>{t('workspaceChat.teamProposalLimits')}</dt>
            <dd>{Object.values(limits).filter(Boolean).join(', ')}</dd>
          </>
        ) : null}
        <dt>{t('workspaceChat.teamProposalCost')}</dt>
        <dd>
          {cost?.known
            ? cost.note || t('workspaceChat.teamProposalCostKnown')
            : t('workspaceChat.teamProposalCostUnknown')}
        </dd>
      </dl>
      {error ? (
        <p className={styles.error} role="alert">
          {error}
        </p>
      ) : null}
      <div className={styles.buttons}>
        <Button tone="brand" disabled={busy} onClick={onApprove}>
          {t(busy ? 'workspaceChat.teamProposalApproving' : 'workspaceChat.teamProposalApprove')}
        </Button>
        <Button disabled={busy} onClick={onContinueAlone}>
          {t('workspaceChat.teamProposalAlone')}
        </Button>
        <Button tone="ghost" disabled={busy} onClick={onDecline}>
          {t('workspaceChat.teamProposalDecline')}
        </Button>
      </div>
    </section>
  );
};
