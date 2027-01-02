import React from 'react';
import { TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { AttentionReply } from '../../components/AttentionReply';
import { attentionCardActions } from '../../components/attentionActions';
import { Button } from '../../design-system';
import { useCompactViewport } from '../../shared/useCompactViewport';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { agentProvider } from '../../shared/runtimeAgent';
import type { MissionRun } from '../../types';
import { OverviewCard } from './OverviewCard';
import { resumeTitle, type ResumeItem } from './overviewResumeModel';
import rows from './OverviewRows.module.scss';
import { sanitizeAttentionText } from '../../components/attentionText';

export const DecisionsCard: React.FC<{
  items: ResumeItem[];
  runs: MissionRun[];
  canReply: boolean;
  onOpen: (item: ResumeItem) => void;
  onOpenRun: (run: MissionRun) => void;
  action?: React.ReactNode;
}> = ({ items, runs, canReply, onOpen, onOpenRun, action }) => {
  const { t, i18n } = useTranslation();
  // The phone shell already provides the project's h1.
  const compact = useCompactViewport();
  const total = items.length + runs.length;
  const ago = (value?: string) => formatOpenedAgo(value, i18n.language, '');

  return (
    <OverviewCard
      id="overview-resume-title"
      primary={!compact}
      lead={total > 0}
      action={action}
      data-tour="overview-decisions"
      title={total > 0 ? t('overview.decisionsTitle', { count: total }) : t('overview.noAttention')}
    >
      {total === 0 ? (
        <p className={rows.note}>{t('overview.noAttentionHint')}</p>
      ) : (
        <ul className={rows.list}>
          {items.map((item) => {
            const { runtime } = item;
            const replies = canReply && attentionCardActions(runtime).showOpenTerminal;
            return (
              <li key={runtime.runtime_id} className={rows.stack}>
                <div className={rows.byline}>
                  <strong>{resumeTitle(item) || t('nav.terminals')}</strong>
                  <span className={rows.muted}>
                    {[agentProvider(runtime), ago(runtime.updated_at)].filter(Boolean).join(', ')}
                  </span>
                </div>
                <p className={rows.question}>
                  {sanitizeAttentionText(runtime.attention_context, t('overview.needsYou'))}
                </p>
                {replies ? (
                  <div className={rows.reply}>
                    <AttentionReply
                      // A new question must not inherit the previous answer.
                      key={`${runtime.attention_fingerprint}:${runtime.attention_revision}`}
                      runtime={runtime}
                      onOpenTerminal={() => onOpen(item)}
                    />
                  </div>
                ) : (
                  <div className={rows.actions}>
                    <Button size="sm" onClick={() => onOpen(item)}>
                      <TerminalSquare size={14} aria-hidden="true" /> {t('attention.viewTerminal')}
                    </Button>
                  </div>
                )}
              </li>
            );
          })}
          {runs.map((run) => {
            const question = run.needs_human;
            // The server explains in English; the situations people meet are translated.
            const reason = question?.reason_code
              ? t(`flowRun.reason.${question.reason_code}`, { defaultValue: '' })
              : '';
            return (
              <li key={run.id} className={rows.row}>
                <span className={rows.copy}>
                  <strong>{reason || question?.summary || t('overview.needsYou')}</strong>
                  <span className={rows.muted}>
                    {[reason ? '' : question?.question, ago(question?.timestamp)]
                      .filter(Boolean)
                      .join(', ')}
                  </span>
                </span>
                <Button size="sm" onClick={() => onOpenRun(run)}>
                  {t('overview.openInFlow')}
                </Button>
              </li>
            );
          })}
        </ul>
      )}
    </OverviewCard>
  );
};
