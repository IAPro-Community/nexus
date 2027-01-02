import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { translateStatus } from '../../i18n';
import { wasAttentionAnswered } from '../../shared/attentionAnswered';
import { agentProvider } from '../../shared/runtimeAgent';
import type { RuntimeSession } from '../../types';
import { OverviewCard } from './OverviewCard';
import { agentStatusTone } from '../../shared/agentStatusTone';
import { folderName, runtimeStatus } from '../../shared/runtimeStatus';
import { resumeTitle, type ResumeItem } from './overviewResumeModel';
import rows from './OverviewRows.module.scss';

export const OngoingWorkCard: React.FC<{
  items: ResumeItem[];
  stopping: string;
  onOpen: (item: ResumeItem) => void;
  onStop: (runtime: RuntimeSession) => void;
  onOpenAgents?: () => void;
  /** Ways to start new work, always at hand below the list. */
  children: React.ReactNode;
}> = ({ items, stopping, onOpen, onStop, onOpenAgents, children }) => {
  const { t } = useTranslation();
  return (
    <OverviewCard
      id="overview-runtimes-title"
      title={t('overview.ongoing')}
      action={
        onOpenAgents ? (
          <Button size="sm" tone="ghost" onClick={onOpenAgents}>
            {t('overview.viewAgents')}
          </Button>
        ) : undefined
      }
    >
      {items.length === 0 ? (
        <p className={rows.note}>{t('overview.noRecentWorkHint')}</p>
      ) : (
        <ul className={rows.list}>
          {items.map((item) => {
            const { runtime } = item;
            const name = resumeTitle(item) || t('nav.terminals');
            const status = runtimeStatus(runtime);
            const activity = runtime.last_task_summary || runtime.dynamic_title;
            return (
              <li key={runtime.runtime_id} className={rows.row}>
                <span className={rows.copy}>
                  <strong>{name}</strong>
                  <span className={rows.muted}>
                    {wasAttentionAnswered(runtime) && runtime.attention_kind === 'needs_user'
                      ? t('mobile.answered')
                      : activity && activity !== name
                        ? activity
                        : agentProvider(runtime)}
                  </span>
                </span>
                <span className={rows.folder} title={runtime.workspace}>
                  {folderName(runtime.workspace || '')}
                </span>
                <span className={rows.status}>
                  <Badge tone={agentStatusTone(status)}>{translateStatus(status)}</Badge>
                </span>
                <span className={rows.actions}>
                  <Button
                    size="sm"
                    aria-label={t('overview.openNamed', { name })}
                    onClick={() => onOpen(item)}
                  >
                    {t('overview.open')}
                  </Button>
                  <Button
                    size="sm"
                    tone="ghost"
                    disabled={stopping === runtime.runtime_id}
                    aria-label={t('overview.stopNamed', { name })}
                    onClick={() => onStop(runtime)}
                  >
                    {t('common.stop')}
                  </Button>
                </span>
              </li>
            );
          })}
        </ul>
      )}
      <div className={rows.row}>{children}</div>
    </OverviewCard>
  );
};
