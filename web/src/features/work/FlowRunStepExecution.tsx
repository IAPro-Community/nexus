import React from 'react';
import { TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, InlineAlert } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type { PackageRun } from '../../types';
import { packageRunState } from './flowRunModel';
import { readExecutionSummary, readSelectedResource, toneFor } from './flowRunPresentation';

/** Who is running, or ran, one step and what was really used. */
export const FlowRunStepExecution: React.FC<{
  step: PackageRun;
  agentName: string;
  /** The decision card above already says why it stopped. */
  waitsForYou?: boolean;
  onOpenAgent?: () => void;
}> = ({ step, agentName, waitsForYou, onOpenAgent }) => {
  const { t } = useTranslation();
  const state = waitsForYou ? 'BLOCKED' : packageRunState(step.state);
  const resource = readSelectedResource(step);
  const summary = readExecutionSummary(step);
  return (
    <SettingsCard
      title={t('flow.execution.title')}
      badge={<Badge tone={toneFor(state)}>{t(`flow.state.${state}`)}</Badge>}
    >
      {step.error_message && !waitsForYou ? (
        <InlineAlert tone="danger">{step.error_message}</InlineAlert>
      ) : null}
      {step.error_message && waitsForYou ? (
        <details>
          <summary>{t('flowRun.technical')}</summary>
          <code>{step.error_message}</code>
        </details>
      ) : null}
      <SettingsRow label={t('flow.execution.agent')}>
        <b>{agentName || t('flowRun.notChosen')}</b>
      </SettingsRow>
      <SettingsRow label={t('flow.execution.account')}>
        <b>{resource || t('flowRun.accountNotChosen')}</b>
      </SettingsRow>
      {step.attempt > 0 ? (
        <SettingsRow label={t('flowRun.attempts')}>
          <b>{step.attempt}</b>
        </SettingsRow>
      ) : null}
      {summary?.fallback ? (
        <SettingsRow label={t('flowRun.switched')} hint={summary.reason}>
          <b>{t('flowRun.yes')}</b>
        </SettingsRow>
      ) : null}
      {onOpenAgent ? (
        <div>
          <Button onClick={onOpenAgent}>
            <TerminalSquare size={14} aria-hidden="true" /> {t('flowRun.openAgent')}
          </Button>
        </div>
      ) : null}
    </SettingsCard>
  );
};
