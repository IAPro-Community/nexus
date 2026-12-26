import React, { useState } from 'react';
import { Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, InlineAlert, Segmented } from '../../design-system';
import type { Agent, MissionRun, Project, StepExecutionPreview, WorkPlan } from '../../types';
import { asArray } from '../../lib/safeArray';
import { ComposerHandoffSummary, readComposerHandoff } from './ComposerHandoffSummary';
import { FeatureTour } from './FeatureTour';
import { FlowCanvas } from './FlowCanvas';
import styles from './FlowEditor.module.scss';
import { FlowEditorHeader } from './FlowEditorHeader';
import { FlowLeaderCard } from './FlowLeaderCard';
import { FlowMaestroSection } from './FlowMaestroSection';
import { flowFromWorkPlan } from './flowModel';
import { FlowReviewDialog } from './FlowReviewDialog';
import { FlowStepDetails } from './FlowStepDetails';
import { FlowStepEditor } from './FlowStepEditor';
import { FlowStepExecution } from './FlowStepExecution';
import { FlowStepsRow } from './FlowStepsRow';
import { useFlowDraftEditor } from './useFlowDraftEditor';

const filled = (items: string[]) => items.filter((item) => item.trim());

/** One plan: its steps in order, the chosen step and who runs it. */
export const FlowDraftEditor: React.FC<{
  project: Project;
  agents: Agent[];
  initialPlan: WorkPlan;
  onRunCreated?: (run: MissionRun) => void;
  onPlanDeleted?: () => void;
  onOpenComposer?: (sessionId?: string) => void;
}> = ({ project, agents, initialPlan, onRunCreated, onPlanDeleted, onOpenComposer }) => {
  const { t, i18n } = useTranslation();
  const flow = useFlowDraftEditor({ project, initialPlan, onRunCreated, onPlanDeleted });
  const [view, setView] = useState('steps');
  const [editing, setEditing] = useState(false);
  const { plan, draft, steps, selected, review, busy, problems } = flow;
  const handoff = readComposerHandoff(plan);
  const after = new Intl.ListFormat(i18n.language, { type: 'conjunction' });

  const savedStep = flowFromWorkPlan(plan).steps.find(({ id }) => id === selected?.step.id);
  const edited = JSON.stringify(savedStep) !== JSON.stringify(selected?.step);
  const preview = asArray<StepExecutionPreview>(review.preview?.steps).find(
    ({ package_id }) => package_id === selected?.step.id,
  );

  return (
    <div className={styles.editor} data-feature-tour-scope>
      <div data-tour="flow-goal">
        <FlowEditorHeader
          flow={flow}
          onRequestChange={onOpenComposer ? () => onOpenComposer(handoff?.session_id) : undefined}
        />
      </div>
      {flow.error || (review.error && !review.open) ? (
        <InlineAlert tone="danger">{flow.error || review.error}</InlineAlert>
      ) : null}
      {flow.notice ? <InlineAlert tone="success">{flow.notice}</InlineAlert> : null}
      {problems.length ? (
        <InlineAlert tone="warning" title={t('flow.needsAttention')}>
          {problems
            .map(({ code, step }) => t(`flow.problem.${code}`, { step: step || plan.title }))
            .join(' ')}
        </InlineAlert>
      ) : null}

      <div data-tour="flow-canvas" className={styles.steps} inert={busy || undefined}>
        <div className={styles.toolbar} data-tour="flow-views">
          {steps.length > 1 ? (
            <Segmented
              ariaLabel={t('flow.viewAs')}
              value={view}
              onChange={setView}
              options={[
                { value: 'steps', label: t('flow.viewSteps') },
                { value: 'graph', label: t('flow.viewGraph') },
              ]}
            />
          ) : null}
          <Button
            onClick={() => {
              flow.addStep();
              setEditing(true);
            }}
          >
            <Plus size={14} aria-hidden="true" /> {t('flow.addStep')}
          </Button>
        </div>
        {steps.length === 0 ? (
          <EmptyState title={t('flow.noSteps')} hint={t('flow.noStepsHint')} />
        ) : view === 'graph' ? (
          <FlowCanvas
            flow={draft}
            selectedId={selected?.step.id}
            onSelect={flow.setSelectedStepId}
            onConnect={flow.connectStep}
          />
        ) : (
          <FlowStepsRow
            label={t('flow.viewSteps')}
            selectedId={selected?.step.id}
            onSelect={flow.setSelectedStepId}
            steps={steps.map(({ step, number, after: numbers }) => ({
              id: step.id,
              number,
              title: step.title,
              subtitle: step.role,
              tone: numbers.length ? 'default' : 'brand',
              badge: numbers.length
                ? t('flow.dependsOn', {
                    count: numbers.length,
                    steps: after.format(numbers.map(String)),
                  })
                : t('flow.readyToStart'),
            }))}
          />
        )}
        {selected && editing ? (
          <FlowStepEditor
            key={selected.step.id}
            current={selected}
            steps={steps}
            agents={agents}
            previous={flow.previousStep}
            onChange={flow.changeStep}
            onSplit={flow.splitStep}
            onRemove={flow.removeStep}
            onClose={() => setEditing(false)}
          />
        ) : selected ? (
          <div className={styles.columns}>
            <FlowStepDetails
              title={selected.step.title}
              goal={selected.step.goal}
              criteria={filled(selected.step.acceptanceCriteria)}
              checks={filled(selected.step.verificationRequirements)}
              paths={filled(selected.step.relevantPaths)}
            />
            <FlowStepExecution
              step={selected.step}
              preview={preview}
              failed={review.failed}
              edited={edited}
              agents={agents}
              disabled={busy}
              onEdit={() => setEditing(true)}
            />
          </div>
        ) : null}
      </div>

      {handoff ? (
        <div data-tour="flow-handoff">
          <ComposerHandoffSummary plan={plan} />
        </div>
      ) : null}
      {flow.maestroReview ? null : (
        <FlowLeaderCard
          planId={plan.id}
          agents={agents}
          blocked={flow.dirty || busy}
          onSaved={flow.adopt}
        />
      )}
      <div data-tour="flow-maestro-missions">
        <FlowMaestroSection project={project} flow={flow} />
      </div>
      <FeatureTour projectId={project.id} surface="flow-editor" />
      <FlowReviewDialog review={review} steps={steps} />
    </div>
  );
};
