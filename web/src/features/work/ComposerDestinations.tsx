import React, { useState } from 'react';
import { ClipboardCopy, RefreshCw, Send, Workflow } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { TaskPreparationDialog } from '../../components/TaskPreparationDialog';
import { Button, Select } from '../../design-system';
import { asStringArray } from '../../lib/safeArray';
import type { Agent, FlowSuitabilityAssessment, PromptArtifact } from '../../types';
import { askActionForStatus } from '../agents/askAgentModel';
import type { ComposerGate } from './composerModel';
import styles from './ComposerSide.module.scss';

/** Where a finished plan goes. The recommendation is advice: every path stays open. */
export const ComposerDestinations: React.FC<{
  artifact: PromptArtifact | null;
  agents: Agent[];
  selectedAgentId: string;
  onSelectAgent: (id: string) => void;
  busy: boolean;
  gate?: ComposerGate;
  suitability?: FlowSuitabilityAssessment;
  projectId: string;
  contextRefreshing: boolean;
  onRefreshContext?: () => void;
  onCopy: () => void;
  onTransformFlow: (owner?: 'MAESTRO') => void;
  onSendToAgent: (
    prompt: string,
    skills: string[],
    startIfNeeded: boolean,
    contextFingerprintId: string,
  ) => Promise<void>;
}> = ({
  artifact,
  agents,
  selectedAgentId,
  onSelectAgent,
  busy,
  gate,
  suitability,
  projectId,
  contextRefreshing,
  onRefreshContext,
  onCopy,
  onTransformFlow,
  onSendToAgent,
}) => {
  const { t } = useTranslation();
  const { COMPOSER_FLOW_ENABLED } = useOptionalFeatures();
  const [preparing, setPreparing] = useState(false);
  const flowPreferred =
    suitability?.result === 'FLOW_BENEFICIAL' ||
    suitability?.result === 'FLOW_STRONGLY_RECOMMENDED';
  const reasons = asStringArray(suitability?.reasons).slice(0, 2).join('. ');
  const agent = agents.find(({ id }) => id === selectedAgentId);
  const canMaterialize = gate?.canMaterialize ?? true;
  const canExecute = gate?.canExecute ?? true;
  const canRefresh = Boolean(
    onRefreshContext && gate && ['REFRESH', 'PREPARE', 'RETRY'].includes(gate.action),
  );

  return (
    <div className={styles.stack}>
      {suitability?.result ? (
        <p role="status">
          <strong>
            {t(flowPreferred ? 'work.composer.recommendFlow' : 'work.composer.recommendAgent')}
          </strong>
          {reasons ? <small>{reasons}</small> : null}
          <small>{t('work.composer.routeIsAdvice')}</small>
        </p>
      ) : null}
      <Button
        tone={flowPreferred || agents.length === 0 ? 'brand' : 'default'}
        disabled={busy || !canMaterialize || !artifact}
        onClick={() => onTransformFlow()}
      >
        <Workflow size={14} aria-hidden="true" /> {t('work.composer.transformFlow')}
      </Button>
      {agents.length > 0 ? (
        <>
          <Select
            value={selectedAgentId}
            onChange={onSelectAgent}
            options={agents.map(({ id, name }) => ({ value: id, label: name }))}
            aria-label={t('work.composer.chooseAgent')}
          />
          <Button
            tone={flowPreferred ? 'default' : 'brand'}
            disabled={busy || !agent || !canExecute || !artifact}
            onClick={() => setPreparing(true)}
          >
            <Send size={14} aria-hidden="true" /> {t('work.composer.sendToAgent')}
          </Button>
        </>
      ) : null}
      {COMPOSER_FLOW_ENABLED ? (
        <Button
          disabled={busy || !canMaterialize || !artifact}
          title={t('flow.maestroCreatePlanHint')}
          onClick={() => onTransformFlow('MAESTRO')}
          data-tour="composer-maestro-plan"
        >
          {t('flow.maestroCreatePlan')}
        </Button>
      ) : null}
      <Button tone="ghost" onClick={onCopy} disabled={!artifact}>
        <ClipboardCopy size={14} aria-hidden="true" /> {t('work.composer.copy')}
      </Button>
      {gate && gate.action !== 'NONE' ? (
        <small>{[t(gate.reasonKey, gate.reason), gate.detail].filter(Boolean).join(' ')}</small>
      ) : null}
      {canRefresh ? (
        <Button disabled={contextRefreshing} onClick={onRefreshContext}>
          <RefreshCw size={13} aria-hidden="true" />{' '}
          {t(
            contextRefreshing
              ? 'work.checking'
              : gate?.action === 'PREPARE'
                ? 'work.createBaseContext'
                : 'work.refreshContext',
          )}
        </Button>
      ) : null}
      <TaskPreparationDialog
        open={preparing}
        agentId={selectedAgentId}
        agentName={agent?.name}
        projectId={projectId}
        initialPrompt={artifact?.content || ''}
        startIfNeeded={!askActionForStatus(agent?.status || 'STOPPED').startIfNeeded}
        onClose={() => setPreparing(false)}
        onSubmit={(prompt, skills, startIfNeeded, contextFingerprintId) =>
          onSendToAgent(prompt, skills, startIfNeeded, contextFingerprintId || '')
        }
      />
    </div>
  );
};
