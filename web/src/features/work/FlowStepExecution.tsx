import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type { Agent, StepExecutionPreview } from '../../types';
import { previewAccount, previewAgent, previewBlockers } from './executionPreviewDetails';
import type { FlowStepModel } from './flowModel';
import { stopsAtLimit } from './flowStepView';

/** Who will run the step, as Nexus would decide right now. */
export const FlowStepExecution: React.FC<{
  step: FlowStepModel;
  /** Absent while it is being read or when it describes an older step. */
  preview?: StepExecutionPreview;
  failed: boolean;
  edited: boolean;
  agents: Agent[];
  disabled: boolean;
  onEdit: () => void;
}> = ({ step, preview, failed, edited, agents, disabled, onEdit }) => {
  const { t } = useTranslation();
  const current = edited ? undefined : preview;
  const chosen = agents.find((agent) => agent.id === step.agentId);
  const fixedAccount = [step.provider, step.profile].filter(Boolean).join(' / ');
  const blockers = previewBlockers(current, t);

  return (
    <SettingsCard title={t('flow.execution.title')}>
      <SettingsRow label={t('flow.execution.agent')}>
        <b>{chosen?.name || previewAgent(current, t) || t('flow.execution.nexusChooses')}</b>
      </SettingsRow>
      <SettingsRow label={t('flow.execution.account')}>
        <b>{previewAccount(current) || fixedAccount || t('flow.execution.nexusChooses')}</b>
      </SettingsRow>
      {current?.model?.model ? (
        <SettingsRow label={t('flow.execution.model')}>
          <b>{current.model.model}</b>
        </SettingsRow>
      ) : null}
      <SettingsRow label={t('flow.execution.atLimit')}>
        <b>{t(stopsAtLimit(step) ? 'flow.execution.stops' : 'flow.execution.switches')}</b>
      </SettingsRow>
      <SettingsRow label={t('flow.execution.cost')}>
        <span>{t('flow.execution.noEstimate')}</span>
      </SettingsRow>
      {blockers.length ? (
        <p role="status">
          <strong>{t('flow.execution.cannotStart')}</strong> {blockers.join(' ')}
        </p>
      ) : null}
      {edited || failed ? (
        <p role="status">{t(edited ? 'flow.execution.saveFirst' : 'flow.execution.unread')}</p>
      ) : null}
      <div>
        <Button disabled={disabled} onClick={onEdit}>
          {t('flow.editStep')}
        </Button>
      </div>
    </SettingsCard>
  );
};
