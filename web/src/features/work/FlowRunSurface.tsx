import React, { useState } from 'react';
import { RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton, InlineAlert, Spinner } from '../../design-system';
import { nexusApi } from '../../nexus/api';
import type { Agent, PackageRun, Project } from '../../types';
import { asArray, asStringArray } from '../../lib/safeArray';
import { ComposerHandoffSummary } from './ComposerHandoffSummary';
import { FeatureTour } from './FeatureTour';
import styles from './FlowEditor.module.scss';
import { FlowRunDecision } from './FlowRunDecision';
import { FlowRunDelivery } from './FlowRunDelivery';
import { flowDelivery } from './flowDelivery';
import { FlowRunHeader } from './FlowRunHeader';
import { packageRunState } from './flowRunModel';
import {
  providerIssuePattern,
  readMissionTeamSelection,
  terminalMissionStates,
  toneFor,
} from './flowRunPresentation';
import { FlowRunProof } from './FlowRunProof';
import { FlowRunReceipt } from './FlowRunReceipt';
import { FlowRunStepExecution } from './FlowRunStepExecution';
import { FlowStepDetails } from './FlowStepDetails';
import { FlowStepsRow } from './FlowStepsRow';
import { dependencyNumbers } from './flowStepView';
import { useFlowRun } from './useFlowRun';

/** One run of a plan: how far it went, what stopped it and what it delivered. */
export const FlowRunSurface: React.FC<{
  runId: string;
  project: Project;
  agents: Agent[];
  onOpenAgent?: (agent: Agent) => void;
  onOpenResources?: () => void;
  onOpenComposer?: (sessionId: string) => void;
}> = ({ runId, project, agents, onOpenAgent, onOpenResources, onOpenComposer }) => {
  const { t, i18n } = useTranslation();
  const flow = useFlowRun(runId, onOpenComposer);
  const [chosen, setChosen] = useState('');
  const [agentError, setAgentError] = useState('');
  const { run, plan, steps, receipts, error } = flow;

  const retry = (
    <Button disabled={Boolean(flow.busy)} onClick={() => void flow.refresh()}>
      <RefreshCw size={14} aria-hidden="true" /> {t('flowRun.retry')}
    </Button>
  );
  if (!run)
    return (
      <div className={`nx-surface-scroll ${styles.run}`}>
        {error ? (
          <>
            <InlineAlert tone="danger" title={t('flowRun.unread')}>
              {error}
            </InlineAlert>
            <div className={styles.buttons}>{retry}</div>
          </>
        ) : (
          <Spinner label={t('flowRun.loading')} />
        )}
      </div>
    );

  const selected = steps.find((step) => step.package_id === chosen) ?? flow.current;
  const planned = asArray<NonNullable<typeof plan>['phases'][number]>(plan?.phases)
    .flatMap((phase) => phase.packages || [])
    .find((item) => item.id === selected?.package_id);
  const ids = steps.map((step) => step.package_id);
  const after = new Intl.ListFormat(i18n.language, { type: 'conjunction' });
  const nameOf = (id: string) =>
    agents.find((agent) => agent.id === id)?.name || t('flowRun.runAgent');
  const stopped = run.state === 'BLOCKED_NEEDS_USER';
  const waitsForYou = (step: PackageRun) =>
    stopped && !run.needs_human?.resolved && run.needs_human?.task_id === step.package_id;
  const delivery = flowDelivery(run, flow.bundle, project.canonical_path);
  // Only a stop that was not explained otherwise can be a problem of the account.
  const explained =
    stopped &&
    ['PAUSED_DURING_STEP', 'NO_CHANGES_PRODUCED'].includes(run.needs_human?.reason_code || '');
  const reason = explained
    ? error
    : [error, run.paused_reason, ...steps.map((step) => step.error_message)].join(' ');

  const openAgent = async (id: string) => {
    setAgentError('');
    try {
      onOpenAgent?.(agents.find((agent) => agent.id === id) ?? (await nexusApi.getAgent(id)).agent);
    } catch (failure) {
      setAgentError(failure instanceof Error ? failure.message : String(failure));
    }
  };

  return (
    <div
      className={`nx-surface-scroll nx-flow-run-surface ${styles.run}`}
      data-run-id={run.id}
      data-execution-owner={run.execution_owner || 'NEXUS'}
      data-feature-tour-scope
    >
      <h1 className="nx-sr-only">{t('flowRun.title')}</h1>
      <FlowRunHeader
        run={run}
        title={plan?.title || t('flow.list.runOf', { id: run.id.slice(-8) })}
        flow={flow}
        canReplan={Boolean(onOpenComposer)}
      />
      {error || agentError ? (
        <InlineAlert tone="danger" title={t('flowRun.failed')}>
          {error || agentError}
        </InlineAlert>
      ) : null}
      {error || (providerIssuePattern.test(reason) && onOpenResources) ? (
        <div className={styles.buttons}>
          {error ? retry : null}
          {providerIssuePattern.test(reason) && onOpenResources ? (
            <>
              <span>{t('flowRun.accountHint')}</span>
              <Button onClick={onOpenResources}>{t('flowRun.openAccounts')}</Button>
            </>
          ) : null}
        </div>
      ) : null}
      {stopped && !run.needs_human ? (
        <InlineAlert tone="warning" title={t('flowRun.needsDecision')}>
          {run.paused_reason || t('flowRun.stoppedHint')}
        </InlineAlert>
      ) : null}
      {flow.decided && !terminalMissionStates.has(run.state) ? (
        <InlineAlert tone="success">{t('flowRun.decided')}</InlineAlert>
      ) : null}
      {stopped && run.needs_human ? (
        <FlowRunDecision
          question={run.needs_human}
          canAnswer={!run.execution_owner || run.execution_owner === 'NEXUS'}
          busy={flow.busy}
          onDecide={flow.decide}
        />
      ) : null}

      {delivery ? <FlowRunDelivery delivery={delivery} /> : null}

      <div data-tour="flow-run-steps" className={styles.steps}>
        <FlowStepsRow
          label={t('flow.viewSteps')}
          selectedId={selected?.package_id}
          onSelect={setChosen}
          steps={steps.map((step, index) => {
            const state = waitsForYou(step) ? 'BLOCKED' : packageRunState(step.state);
            const waits = dependencyNumbers(asStringArray(step.dependencies), ids);
            return {
              id: step.package_id,
              number: index + 1,
              title: step.title,
              subtitle: step.assigned_agent ? nameOf(step.assigned_agent) : '',
              tone: toneFor(state),
              badge:
                state === 'QUEUED' && waits.length
                  ? t('flow.dependsOn', {
                      count: waits.length,
                      steps: after.format(waits.map(String)),
                    })
                  : t(`flow.state.${state}`),
            };
          })}
        />
        {selected ? (
          <div className={styles.columns}>
            <FlowStepDetails
              title={selected.title}
              goal={selected.goal || ''}
              criteria={asStringArray(planned?.acceptance_criteria)}
              checks={asStringArray(planned?.verification_requirements)}
              paths={asStringArray(planned?.relevant_paths)}
            >
              <FlowRunReceipt
                receipt={receipts.find((receipt) => receipt.step_id === selected.package_id)}
              />
            </FlowStepDetails>
            <FlowRunStepExecution
              step={selected}
              waitsForYou={waitsForYou(selected)}
              agentName={selected.assigned_agent ? nameOf(selected.assigned_agent) : ''}
              onOpenAgent={
                selected.assigned_agent && onOpenAgent
                  ? () => void openAgent(selected.assigned_agent)
                  : undefined
              }
            />
          </div>
        ) : null}
      </div>
      <FlowRunProof
        run={run}
        step={selected}
        bundle={flow.bundle}
        total={steps.length}
        team={readMissionTeamSelection(plan)?.preset}
      />
      <ComposerHandoffSummary plan={plan} execution />
      <div className={styles.buttons}>
        <IconButton
          label={t('flowRun.refresh')}
          disabled={Boolean(flow.busy)}
          onClick={() => void flow.refresh()}
        >
          <RefreshCw size={14} aria-hidden="true" />
        </IconButton>
        <FeatureTour projectId={project.id} surface="flow-run" />
      </div>
    </div>
  );
};
