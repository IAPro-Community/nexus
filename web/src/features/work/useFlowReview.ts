import { NexusRequestError } from '../../api';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexusApi } from '../../nexus/api';
import type { MissionRun, PlanExecutionPreview, WorkPlan } from '../../types';

const activeRunId = (reason: unknown): string =>
  reason instanceof NexusRequestError && reason.code === 'MISSION_ALREADY_RUNNING'
    ? String((reason.payload as { run_id?: string }).run_id || '')
    : '';
const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

/**
 * Who would run each step and with which account. Reading it starts nothing.
 * Running takes two decisions: open the review, then confirm exactly what it
 * shows. If agents, accounts or cost change in between, the user reviews again.
 */
export function useFlowReview({
  plan,
  enabled,
  approve,
  onRunCreated,
}: {
  plan: WorkPlan;
  enabled: boolean;
  approve: () => Promise<WorkPlan>;
  onRunCreated?: (run: MissionRun) => void;
}) {
  const { t } = useTranslation();
  const [preview, setPreview] = useState<PlanExecutionPreview | null>(null);
  const [failed, setFailed] = useState(false);
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [changed, setChanged] = useState(false);
  const [costAccepted, setCostAccepted] = useState(false);
  const request = useRef(0);
  const readRevision = useRef(0);

  const read = useCallback(async ({ id, current_revision }: WorkPlan) => {
    const current = (request.current += 1);
    readRevision.current = current_revision;
    try {
      const next = await nexusApi.previewPlanExecution(id);
      if (request.current === current) {
        setPreview(next);
        setFailed(false);
      }
      return next;
    } catch (reason) {
      if (request.current === current) {
        readRevision.current = 0;
        setFailed(true);
      }
      throw reason;
    }
  }, []);

  // The review may already be reading this version: ask only once for each one.
  useEffect(() => {
    if (enabled && readRevision.current !== plan.current_revision)
      read(plan).catch(() => undefined);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- one read per version
  }, [enabled, plan.id, plan.current_revision, read]);

  const shown = preview?.revision === plan.current_revision ? preview : null;

  const start = async () => {
    if (busy) return;
    setBusy(true);
    setError('');
    setChanged(false);
    setCostAccepted(false);
    try {
      const approved = await approve();
      await read(approved);
      setOpen(true);
    } catch (reason) {
      setError(message(reason));
    } finally {
      setBusy(false);
    }
  };

  const confirm = async () => {
    if (busy || !shown) return;
    setBusy(true);
    setError('');
    setChanged(false);
    try {
      const latest = await read(plan);
      if (latest.revision !== plan.current_revision) {
        setError(t('flow.review.otherVersion'));
        return;
      }
      // Only what was on screen may run.
      if (latest.approval_token !== shown.approval_token) {
        setCostAccepted(false);
        setChanged(true);
        return;
      }
      if (!latest.ready) return;
      const costToken = latest.cost_confirmation_required ? latest.cost_confirmation_token : '';
      if (latest.cost_confirmation_required && (!costToken || !costAccepted)) {
        setError(t(costToken ? 'flow.review.costNeeded' : 'flow.review.costUnavailable'));
        return;
      }
      const run = await nexusApi.runPlan(
        plan.id,
        plan.current_revision,
        undefined,
        undefined,
        costToken || undefined,
        latest.approval_token,
      );
      setOpen(false);
      onRunCreated?.(run);
    } catch (reason) {
      const active = activeRunId(reason);
      if (active) {
        // Another screen already started this plan: show that run.
        const run = await nexusApi.getRun(active).catch(() => null);
        if (run) {
          setOpen(false);
          onRunCreated?.(run);
          return;
        }
      }
      setError(active ? t('flow.review.alreadyRunning') : message(reason));
    } finally {
      setBusy(false);
    }
  };

  return {
    /** Only when it describes the version on screen. */
    preview: shown,
    failed,
    open,
    close: () => {
      setOpen(false);
      setError('');
    },
    busy,
    error,
    changed,
    costAccepted,
    setCostAccepted,
    start,
    confirm,
  };
}
