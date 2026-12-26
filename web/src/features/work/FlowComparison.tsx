import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexusApi } from '../../nexus/api';
import { asArray } from '../../lib/safeArray';
import type {
  ComparisonCampaignView,
  ComparisonLab,
  MissionRun,
  Project,
  WorkPlan,
} from '../../types';
import { ComparisonCampaignPanel } from './ComparisonCampaignPanel';
import { ComparisonLabPanel } from './ComparisonLabPanel';
import { FlowRunList } from './FlowRunList';
import styles from './FlowRunsHistorySurface.module.scss';

const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));
const comparable = (run: MissionRun) =>
  run.state === 'COMPLETED_VERIFIED' &&
  Boolean(run.delivery_integration && run.integrated_workspace);

/** The run list plus the experimental comparison of two finished runs. */
export const FlowComparison: React.FC<{
  project: Project;
  plans: WorkPlan[];
  runs: MissionRun[];
  shown: MissionRun[];
  onOpenRun: (run: MissionRun) => void;
  onLaunched: () => void;
}> = ({ project, plans, runs, shown, onOpenRun, onLaunched }) => {
  const { t } = useTranslation();
  const [comparisons, setComparisons] = useState<ComparisonLab[]>([]);
  const [campaigns, setCampaigns] = useState<ComparisonCampaignView[]>([]);
  const [selected, setSelected] = useState<ComparisonLab | null>(null);
  const [runIds, setRunIds] = useState<string[]>([]);
  const [reason, setReason] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let current = true;
    void Promise.allSettled([
      nexusApi.getComparisons(project.id),
      nexusApi.getComparisonCampaigns(project.id),
    ]).then(([saved, prepared]) => {
      if (!current) return;
      if (saved.status === 'fulfilled') setComparisons(asArray(saved.value));
      else setError(t('flow.comparisonLoadError'));
      if (prepared.status === 'fulfilled') setCampaigns(asArray(prepared.value));
    });
    return () => {
      current = false;
    };
    // A new run may belong to a comparison prepared here.
  }, [project.id, runs, t]);

  const act = async (action: () => Promise<ComparisonLab>) => {
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      const next = await action();
      setSelected(next);
      setComparisons((all) => [next, ...all.filter((item) => item.id !== next.id)]);
      setReason('');
    } catch (failure) {
      setError(message(failure));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <FlowRunList
        runs={shown}
        plans={plans}
        onOpen={onOpenRun}
        renderAction={(run) =>
          comparable(run) ? (
            <label className={styles.compare}>
              <input
                type="checkbox"
                checked={runIds.includes(run.id)}
                disabled={busy || (!runIds.includes(run.id) && runIds.length >= 2)}
                onChange={() => {
                  setError('');
                  setRunIds((ids) =>
                    ids.includes(run.id) ? ids.filter((id) => id !== run.id) : [...ids, run.id],
                  );
                }}
              />
              {t('flow.comparisonSelectRun')}
            </label>
          ) : null
        }
      />
      <ComparisonLabPanel
        runs={runs}
        campaigns={campaigns.map((item) => item.campaign)}
        comparisons={comparisons}
        selectedRunIds={runIds}
        selectedComparison={selected}
        reason={reason}
        busy={busy}
        error={error}
        onCompare={() => {
          if (runIds.length === 2)
            void act(async () => {
              const next = await nexusApi.createComparison(project.id, runIds[0], runIds[1]);
              setRunIds([]);
              return next;
            });
        }}
        onSelectComparison={(comparison) => {
          setSelected(comparison);
          setReason('');
        }}
        onReasonChange={setReason}
        onDecide={(decision) => {
          if (selected && reason.trim())
            void act(() => nexusApi.decideComparison(selected.id, decision, reason.trim()));
        }}
      />
      <ComparisonCampaignPanel project={project} plans={plans} onLaunched={onLaunched} />
    </>
  );
};
