import React, { useState } from 'react';
import { ArrowLeft, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import {
  Button,
  EmptyState,
  IconButton,
  InlineAlert,
  Segmented,
  Select,
  Spinner,
} from '../../design-system';
import type { Agent, MissionRun, Project } from '../../types';
import { FeatureTour } from './FeatureTour';
import { FlowComparison } from './FlowComparison';
import { FlowDraftEditor } from './FlowDraftEditor';
import { FlowNewPlan } from './FlowNewPlan';
import { FlowPlanList } from './FlowPlanList';
import { FlowRunList } from './FlowRunList';
import styles from './FlowRunsHistorySurface.module.scss';
import { matchesRunFilter, useFlowLibrary, type FlowRunFilter } from './useFlowLibrary';

const FILTERS: FlowRunFilter[] = ['ALL', 'ACTIVE', 'COMPLETED', 'FAILED'];

/** Flow: plans waiting for approval, what already ran and the plan that is open. */
export const FlowRunsHistorySurface: React.FC<{
  project: Project;
  agents: Agent[];
  onOpenRun: (run: MissionRun) => void;
  onOpenComposer?: (sessionId?: string) => void;
}> = ({ project, agents, onOpenRun, onOpenComposer }) => {
  const { t } = useTranslation();
  const { COMPARISON_LAB_ENABLED } = useOptionalFeatures();
  const library = useFlowLibrary(project.id);
  const [tab, setTab] = useState<'plans' | 'runs'>('plans');
  const [filter, setFilter] = useState<FlowRunFilter>('ALL');
  const { plans, waiting, runs, selected, loading, loaded, busy } = library;
  const leave = (next: 'plans' | 'runs') => {
    setTab(next);
    library.select(null);
    void library.load();
  };
  const heading = <h1 className="nx-sr-only">{t('flow.title')}</h1>;

  if (selected)
    return (
      <div className={`nx-surface-scroll ${styles.surface}`}>
        {heading}
        <div className={styles.bar}>
          <Button tone="ghost" onClick={() => leave('plans')}>
            <ArrowLeft size={14} aria-hidden="true" /> {t('flow.backToPlans')}
          </Button>
          <Button tone="ghost" onClick={() => leave('runs')}>
            {t('flow.history')}
          </Button>
        </div>
        <FlowDraftEditor
          key={selected.id}
          project={project}
          agents={agents}
          initialPlan={selected}
          onOpenComposer={onOpenComposer}
          onRunCreated={(run) => {
            library.select(null);
            onOpenRun(run);
          }}
          onPlanDeleted={() => leave('plans')}
        />
      </div>
    );

  const shown = (runs || []).filter((run) => matchesRunFilter(run, filter));
  return (
    <div className={`nx-surface-scroll ${styles.surface}`} data-feature-tour-scope>
      {heading}
      <div className={styles.bar}>
        <div data-tour="flow-tracks">
          <div data-tour="flow-comparison-entry">
            <Segmented
              ariaLabel={t('flow.show')}
              value={tab}
              onChange={(value) => setTab(value === 'runs' ? 'runs' : 'plans')}
              options={[
                { value: 'plans', label: t('flow.plans') },
                { value: 'runs', label: t('flow.history') },
              ]}
            />
          </div>
        </div>
        {tab === 'runs' && runs?.length ? (
          <Select
            aria-label={t('flow.filter')}
            value={filter}
            onChange={(value) => setFilter(FILTERS.find((item) => item === value) || 'ALL')}
            options={FILTERS.map((value) => ({ value, label: t(`flow.filters.${value}`) }))}
          />
        ) : null}
        <IconButton
          label={t('common.refresh')}
          disabled={loading}
          onClick={() => void library.load()}
        >
          <RefreshCw size={14} aria-hidden="true" />
        </IconButton>
      </div>

      {library.error ? (
        <InlineAlert tone="danger" title={loaded ? undefined : t('flow.unread')}>
          {library.error}
        </InlineAlert>
      ) : null}
      {runs === null ? <InlineAlert tone="warning">{t('flow.runsUnread')}</InlineAlert> : null}
      {loading && !loaded ? <Spinner label={t('common.loading')} /> : null}

      {tab === 'plans' && loaded ? (
        <>
          {waiting.length ? (
            <FlowPlanList
              plans={waiting}
              busy={busy || loading}
              onOpen={library.select}
              onDelete={(plan) => void library.remove(plan)}
            />
          ) : (
            <EmptyState title={t('flow.noPlans')} hint={t('flow.noPlansHint')} />
          )}
          <FlowNewPlan
            busy={busy}
            onCreate={(title) => void library.create(title)}
            onOpenComposer={onOpenComposer ? () => onOpenComposer() : undefined}
          />
        </>
      ) : null}

      {tab === 'runs' && runs && loaded ? (
        COMPARISON_LAB_ENABLED ? (
          <FlowComparison
            project={project}
            plans={plans}
            runs={runs}
            shown={shown}
            onOpenRun={onOpenRun}
            onLaunched={() => void library.load()}
          />
        ) : shown.length ? (
          <FlowRunList runs={shown} plans={plans} onOpen={onOpenRun} />
        ) : null
      ) : null}
      {tab === 'runs' && runs && !loading && shown.length === 0 ? (
        <EmptyState
          title={t(runs.length ? 'flow.noMatch' : 'flow.noRuns')}
          hint={runs.length ? undefined : t('flow.noRunsHint')}
        />
      ) : null}
      <FeatureTour projectId={project.id} surface="flow-library" />
    </div>
  );
};
