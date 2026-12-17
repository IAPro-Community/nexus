import React from 'react';
import { useTranslation } from 'react-i18next';
import { CheckCircle2, GitBranch, ShieldAlert, Users, X } from 'lucide-react';
import { Button } from '../../design-system';
import styles from './ChatSurface.module.scss';

/**
 * Editable team proposal rendered inside the conversation (review step 4).
 * It is the consent boundary: the user sees who does what, the dependencies,
 * the limits and the cost evidence before approving. Approve dispatches the
 * canonical Conductor Mission once; Decline never starts anything. The host
 * (ChatSurface) owns the API calls; this component is presentation-only.
 */
export interface ChatTeamProposalCardProps {
  goal: string;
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
  goal,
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
      className={styles.teamProposal}
      aria-label={t('workspaceChat.teamProposalLabel')}
      data-tour="chat-team-proposal"
    >
      <header className={styles.teamProposalHeader}>
        <Users size={16} aria-hidden="true" />
        <div>
          <strong>{t('workspaceChat.teamProposalTitle')}</strong>
          <p className={styles.teamProposalGoal}>{goal}</p>
        </div>
      </header>
      <ol className={styles.teamProposalSteps}>
        {steps.map((step, index) => {
          const dependencies = step.dependencies || [];
          return (
            <li key={step.id} className={styles.teamProposalStep}>
              <div className={styles.teamProposalStepTitle}>
                <span className={styles.teamProposalIndex}>{index + 1}</span>
                <strong>{step.title}</strong>
                {step.role ? <span className={styles.teamProposalRole}>{step.role}</span> : null}
              </div>
              <p className={styles.teamProposalStepGoal}>{step.goal}</p>
              {dependencies.length > 0 ? (
                <span className={styles.teamProposalDeps}>
                  <GitBranch size={12} aria-hidden="true" />
                  {t('workspaceChat.teamProposalDepends', { count: dependencies.length })}
                </span>
              ) : null}
              {step.permissions ? (
                <span className={styles.teamProposalPermissions}>
                  <ShieldAlert size={12} aria-hidden="true" />
                  {step.permissions}
                </span>
              ) : null}
            </li>
          );
        })}
      </ol>
      <dl className={styles.teamProposalFacts}>
        {limits && Object.keys(limits).length > 0 ? (
          <div>
            <dt>{t('workspaceChat.teamProposalLimits')}</dt>
            <dd>{Object.values(limits).filter(Boolean).join(' · ')}</dd>
          </div>
        ) : null}
        <div>
          <dt>{t('workspaceChat.teamProposalCost')}</dt>
          <dd>
            {cost?.known
              ? t('workspaceChat.teamProposalCostKnown')
              : cost?.note || t('workspaceChat.teamProposalCostUnknown')}
          </dd>
        </div>
      </dl>
      {error ? (
        <p className={styles.error} role="alert">
          {error}
        </p>
      ) : null}
      <div className={styles.teamProposalActions}>
        <Button type="button" tone="brand" size="sm" disabled={busy} onClick={onApprove}>
          <CheckCircle2 size={13} aria-hidden="true" />
          {busy ? t('workspaceChat.teamProposalApproving') : t('workspaceChat.teamProposalApprove')}
        </Button>
        <Button type="button" tone="ghost" size="sm" disabled={busy} onClick={onDecline}>
          <X size={13} aria-hidden="true" />
          {t('workspaceChat.teamProposalDecline')}
        </Button>
        <Button type="button" tone="ghost" size="sm" disabled={busy} onClick={onContinueAlone}>
          {t('workspaceChat.teamProposalAlone')}
        </Button>
      </div>
    </section>
  );
};
