import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { nexusApi } from '../../nexus/api';
import type {
  MissionEvidenceBundle,
  MissionRun,
  PackageRun,
  WorkPlan,
  WorkReceipt,
} from '../../types';
import { asArray } from '../../lib/safeArray';
import { createRefreshGuard } from './flowRefreshGuard';
import { selectRunHistoricalPlan } from './flowRunHistoricalPlan';
import { terminalMissionStates } from './flowRunPresentation';

const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));
const ACTIVE_MS = 1500;
/** A stopped run only changes when someone decides, here or in another screen. */
const WAITING_MS = 5000;

/** One run as the server reports it, with the actions a person can take on it. */
export function useFlowRun(runId: string, onOpenComposer?: (sessionId: string) => void) {
  const [run, setRun] = useState<MissionRun | null>(null);
  const [plan, setPlan] = useState<WorkPlan | null>(null);
  const [receipts, setReceipts] = useState<WorkReceipt[]>([]);
  const [bundle, setBundle] = useState<MissionEvidenceBundle | null>(null);
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');
  const [decided, setDecided] = useState(false);
  // State changes are not immediate, so two quick clicks need a synchronous lock.
  const locked = useRef(false);
  // Reads overlap: an older answer must never replace a newer one.
  const guard = useRef(createRefreshGuard());
  const planId = plan?.id;
  const planRevision = plan?.current_revision;

  const refresh = useCallback(async () => {
    const seq = guard.current.next();
    try {
      const current = await nexusApi.getRun(runId);
      if (!guard.current.isLatest(seq)) return;
      setRun(current);
      const [evidence, detail, nextBundle] = await Promise.all([
        nexusApi.getRunEvidence(runId),
        planId === current.plan_id && planRevision === current.plan_revision
          ? null
          : nexusApi.getPlan(current.plan_id),
        nexusApi.getRunEvidenceBundle(runId).catch(() => null),
      ]);
      if (!guard.current.isLatest(seq)) return;
      setReceipts(asArray<WorkReceipt>(evidence.receipts));
      setBundle(nextBundle);
      if (detail) setPlan(selectRunHistoricalPlan(detail, current.plan_revision));
      setError('');
    } catch (reason) {
      if (guard.current.isLatest(seq)) setError(message(reason));
    }
  }, [runId, planId, planRevision]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const state = run?.state;
  useEffect(() => {
    if (!state || terminalMissionStates.has(state)) return;
    const waiting = state === 'PAUSED' || state === 'BLOCKED_NEEDS_USER';
    const tick = () => {
      if (!document.hidden && !locked.current) void refresh();
    };
    const timer = window.setInterval(tick, waiting ? WAITING_MS : ACTIVE_MS);
    document.addEventListener('visibilitychange', tick);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', tick);
    };
  }, [state, refresh]);

  const act = async (name: string, action: () => Promise<MissionRun | void>) => {
    if (locked.current) return;
    locked.current = true;
    setBusy(name);
    setError('');
    setDecided(false);
    try {
      const updated = await action();
      if (updated) {
        setRun(updated);
        setDecided(name.startsWith('decide:'));
        await refresh();
      }
    } catch (reason) {
      setError(message(reason));
    } finally {
      locked.current = false;
      setBusy('');
    }
  };

  // A recorded answer belongs to one question: a new one hides the confirmation.
  const questionId = run?.needs_human?.id;
  useEffect(() => {
    if (questionId) setDecided(false);
  }, [questionId]);

  const steps = useMemo(() => asArray<PackageRun>(run?.package_runs), [run]);
  const current =
    steps.find((step) => step.phase_id === run?.current_phase_id && step.state !== 'VERIFIED') ??
    steps[run?.current_pkg_index || 0];

  return {
    run,
    plan,
    steps,
    current,
    receipts,
    bundle,
    busy,
    error,
    decided,
    refresh,
    pause: () => act('pause', () => nexusApi.pauseRun(runId, 'paused from Flow Run workspace')),
    resume: () => act('resume', () => nexusApi.resumeRun(runId)),
    cancel: () =>
      act('cancel', () => nexusApi.cancelRun(runId, 'canceled from Flow Run workspace')),
    takeControl: () =>
      act('control', () => nexusApi.takeControlRun(runId, 'take control from Flow Run workspace')),
    decide: (optionId: string) => {
      const question = run?.needs_human;
      if (question)
        void act(`decide:${optionId}`, () =>
          nexusApi.resolveIntervention(runId, question.id, question.version, optionId),
        );
    },
    /** Opens a new plan in the Composer. The approved run is not touched. */
    replan: () =>
      act('replan', async () => {
        // Provider messages can hold private data: send only a fixed reason.
        const answer = await nexusApi.requestMissionPlanningReview(
          runId,
          run?.needs_human
            ? 'Reavaliar decisão pendente e dependências da Mission'
            : 'Reavaliar o planejamento e as próximas etapas desta Mission',
        );
        onOpenComposer?.(answer.session.id);
      }),
  };
}

export type FlowRunController = ReturnType<typeof useFlowRun>;
