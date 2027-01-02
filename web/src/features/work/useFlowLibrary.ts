import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { nexusApi } from '../../nexus/api';
import type { MissionRun, WorkPlan } from '../../types';
import { asArray } from '../../lib/safeArray';
import { flowDraftSessionKey, persistStoredFlowDraft } from './flowDraftEditorModel';
import { flowRunStateFromMission } from './flowRunModel';
import { FLOW_DRAFT_KEY } from './WorkSurface';

export type FlowRunFilter = 'ALL' | 'ACTIVE' | 'COMPLETED' | 'FAILED';

const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));
const selectedPlanKey = (projectId: string) => `nexus:flow:selected-plan:${projectId}`;

function remembered(projectId: string): string {
  try {
    const store = window.sessionStorage;
    return (
      store.getItem(FLOW_DRAFT_KEY(projectId)) || store.getItem(selectedPlanKey(projectId)) || ''
    );
  } catch {
    return '';
  }
}
/** The plan on screen comes back after visiting another area. */
function remember(projectId: string, planId: string) {
  try {
    const store = window.sessionStorage;
    store.removeItem(FLOW_DRAFT_KEY(projectId));
    if (planId) store.setItem(selectedPlanKey(projectId), planId);
    else store.removeItem(selectedPlanKey(projectId));
  } catch {
    /* The list still works without remembering the open plan. */
  }
}

export function matchesRunFilter(run: MissionRun, filter: FlowRunFilter): boolean {
  const state = flowRunStateFromMission(run.state || '');
  if (filter === 'ALL') return true;
  if (filter === 'COMPLETED') return state === 'COMPLETED';
  if (filter === 'FAILED') return state === 'FAILED' || state === 'CANCELED';
  return !['COMPLETED', 'FAILED', 'CANCELED'].includes(state);
}

/** Plans that wait for approval and the runs already made in this project. */
export function useFlowLibrary(projectId: string) {
  const [plans, setPlans] = useState<WorkPlan[]>([]);
  /** Null when the runs could not be read. */
  const [runs, setRuns] = useState<MissionRun[] | null>([]);
  const [loading, setLoading] = useState(true);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [selected, setSelected] = useState<WorkPlan | null>(null);
  const request = useRef(0);

  const select = useCallback(
    (plan: WorkPlan | null) => {
      remember(projectId, plan?.id || '');
      setSelected(plan);
    },
    [projectId],
  );

  const load = useCallback(async () => {
    const current = (request.current += 1);
    setLoading(true);
    const [planResult, runResult] = await Promise.allSettled([
      nexusApi.getPlans(projectId),
      nexusApi.getRuns(),
    ]);
    if (request.current !== current) return;
    if (planResult.status === 'fulfilled') {
      const nextPlans = asArray<WorkPlan>(planResult.value).filter((plan) => Boolean(plan?.id));
      setPlans(nextPlans);
      setError('');
      const open = remembered(projectId);
      const match = nextPlans.find((plan) => plan.id === open);
      if (match) select(match);
    } else {
      setError(message(planResult.reason));
    }
    setRuns(
      runResult.status === 'fulfilled'
        ? asArray<MissionRun>(runResult.value)
            .filter((run) => run?.id && (!run.project_id || run.project_id === projectId))
            .sort((a, b) =>
              String(b.started_at || b.id).localeCompare(String(a.started_at || a.id)),
            )
        : null,
    );
    setLoaded(planResult.status === 'fulfilled');
    setLoading(false);
  }, [projectId, select]);

  useEffect(() => {
    void load();
    return () => {
      request.current += 1;
    };
  }, [load]);

  const act = async (action: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      await action();
    } catch (reason) {
      setError(message(reason));
    } finally {
      setBusy(false);
    }
  };

  const create = (title: string) =>
    act(async () => {
      select(await nexusApi.createPlan(projectId, { goal: title, title, auto_plan: false }));
      await load();
    });

  const remove = (plan: WorkPlan) =>
    act(async () => {
      await nexusApi.deletePlan(plan.id, plan.current_revision);
      persistStoredFlowDraft(flowDraftSessionKey(projectId, plan.id), null);
      select(null);
      await load();
    });

  const waiting = useMemo(() => {
    // A canceled run leaves the plan without a result: it can run again.
    const used = new Set(
      (runs || []).filter((run) => run.state !== 'CANCELED_BY_USER').map((run) => run.plan_id),
    );
    // If the runs could not be read, an approved plan may already have run: only
    // drafts are certain to be waiting.
    return plans.filter(
      (plan) =>
        !plan.structured_facts?.['nexus.comparison_campaign.id'] &&
        (plan.status === 'DRAFT' || (runs !== null && !used.has(plan.id))),
    );
  }, [plans, runs]);

  return {
    plans,
    waiting,
    runs,
    loading,
    loaded,
    error,
    busy,
    selected,
    select,
    load,
    create,
    remove,
  };
}

export type FlowLibrary = ReturnType<typeof useFlowLibrary>;
