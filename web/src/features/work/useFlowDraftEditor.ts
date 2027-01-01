import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexusRequestError } from '../../api';
import { nexusApi } from '../../nexus/api';
import type { MissionRun, PlanRevision, Project, WorkPlan } from '../../types';
import {
  flowDraftSessionKey,
  loadStoredFlowDraft,
  persistStoredFlowDraft,
  splitStepIds,
} from './flowDraftEditorModel';
import {
  addStepLocalized,
  flowFromWorkPlan,
  removeStepLocalized,
  splitStepLocalized,
  updateStepLocalized,
  validateFlow,
  workPlanFromFlow,
  type FlowDraftModel,
  type FlowStepModel,
} from './flowModel';
import { numberedSteps } from './flowStepView';
import { withoutMaestroRouting } from './maestroRoutingDraft';
import { normalizeWorkPlan } from './planBuilderModel';
import { useFlowReview } from './useFlowReview';

const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));
const stamp = () => Date.now().toString(36);
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** Edits left behind for exactly this version of the plan, if they are usable. */
function restoredDraft(plan: WorkPlan, key: string): FlowDraftModel | null {
  const stored = loadStoredFlowDraft(key);
  if (!stored || stored.planId !== plan.id || stored.revision !== plan.current_revision)
    return null;
  const draft = stored.draft as FlowDraftModel;
  const usable =
    Array.isArray(draft.steps) &&
    draft.steps.every(
      (step) =>
        step &&
        typeof step === 'object' &&
        typeof step.id === 'string' &&
        typeof step.title === 'string',
    );
  return usable ? draft : null;
}

/** Edits made on an earlier version would undo what was saved since then. */
function outdatedDraft(plan: WorkPlan, key: string): boolean {
  const stored = loadStoredFlowDraft(key);
  return stored?.planId === plan.id && stored.revision < plan.current_revision;
}

const filled = (items: string[]) => items.map((item) => item.trim()).filter(Boolean);
/** Lists are typed one item per line, so blank lines are left out when saving. */
const withoutBlankLines = (flow: FlowDraftModel): FlowDraftModel => ({
  ...flow,
  steps: flow.steps.map((step) => ({
    ...step,
    acceptanceCriteria: filled(step.acceptanceCriteria),
    verificationRequirements: filled(step.verificationRequirements),
    relevantPaths: filled(step.relevantPaths),
    skillIds: filled(step.skillIds),
    maestroSkills: filled(step.maestroSkills),
  })),
});

const firstStep = (flow: FlowDraftModel) => numberedSteps(flow)[0]?.step.id || '';

/**
 * One plan on screen: its saved version, the edits not saved yet and the steps to
 * run it. Editing never runs anything; only a confirmed review does. The editor
 * is mounted once per plan, so state never crosses from one plan to another.
 */
export function useFlowDraftEditor(options: {
  project: Project;
  initialPlan: WorkPlan;
  onRunCreated?: (run: MissionRun) => void;
  onPlanDeleted?: () => void;
}) {
  const { project, initialPlan, onRunCreated, onPlanDeleted } = options;
  const { t } = useTranslation();
  const draftKey = flowDraftSessionKey(project.id, initialPlan.id);

  const [plan, setPlan] = useState<WorkPlan>(() => normalizeWorkPlan(initialPlan));
  const [draft, setDraft] = useState<FlowDraftModel>(
    () => restoredDraft(initialPlan, draftKey) ?? flowFromWorkPlan(normalizeWorkPlan(initialPlan)),
  );
  const [selectedStepId, setSelectedStepId] = useState(() => firstStep(draft));
  const [revisions, setRevisions] = useState<PlanRevision[]>([]);
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState(() =>
    outdatedDraft(initialPlan, draftKey) ? t('flow.draftOutdated') : '',
  );

  const saved = useMemo(() => flowFromWorkPlan(plan), [plan]);
  const dirty = !same(draft, saved);
  /** Choosing who runs a step is not a change to the plan Maestro checks. */
  const planEdited = !same(withoutMaestroRouting(draft), withoutMaestroRouting(saved));
  const problems = useMemo(() => validateFlow(draft), [draft]);
  const steps = useMemo(() => numberedSteps(draft), [draft]);
  const selected = steps.find(({ step }) => step.id === selectedStepId) ?? steps[0] ?? null;
  const maestroOwned = plan.execution_owner === 'MAESTRO';
  const maestroReview =
    maestroOwned || Boolean(draft.structuredFacts?.['nexus.maestro.composition_artifact_sha256']);

  /** The server answered with a newer version of this plan. */
  const adopt = useCallback((next: WorkPlan) => {
    const normalized = normalizeWorkPlan(next);
    setPlan(normalized);
    setDraft(flowFromWorkPlan(normalized));
    return normalized;
  }, []);

  const dirtyRef = useRef(dirty);
  dirtyRef.current = dirty;
  useEffect(() => {
    let current = true;
    nexusApi
      .getPlan(plan.id)
      .then((detail) => {
        if (!current) return;
        setRevisions(detail.revisions || []);
        // Never replace what the user is typing with a version read afterwards.
        if (detail.plan.current_revision !== plan.current_revision && !dirtyRef.current)
          adopt(detail.plan);
      })
      .catch(() => {
        if (current) setRevisions([]);
      });
    return () => {
      current = false;
    };
  }, [plan.id, plan.current_revision, adopt]);

  // Edits survive leaving the screen and are cleared once saved or discarded.
  useEffect(() => {
    persistStoredFlowDraft(
      draftKey,
      dirty ? { planId: plan.id, revision: plan.current_revision, draft } : null,
    );
  }, [draftKey, dirty, draft, plan.id, plan.current_revision]);

  const persist = useCallback(
    async (status: WorkPlan['status'], summary: string) => {
      const next = workPlanFromFlow({ ...withoutBlankLines(draft), status }, plan);
      const result = await nexusApi.updatePlan(plan.id, next, summary);
      return adopt(result.plan);
    },
    [adopt, draft, plan],
  );

  const review = useFlowReview({
    plan,
    enabled: !maestroReview && draft.steps.length > 0,
    // An approved plan keeps its version; edits or a first approval create one.
    approve: () =>
      dirty || plan.status === 'DRAFT'
        ? persist('READY', 'Flow approved for execution')
        : Promise.resolve(plan),
    onRunCreated,
  });

  const busy = saving || deleting || review.busy;
  const canSave =
    !busy && problems.length === 0 && (dirty || (maestroOwned && plan.status === 'DRAFT'));

  const save = async () => {
    if (!canSave) return;
    setSaving(true);
    setNotice('');
    setError('');
    try {
      // Ready lets Maestro check its own plan. Any other plan goes back to draft,
      // so changed steps are approved again before they run.
      const next = await persist(
        maestroOwned ? 'READY' : 'DRAFT',
        maestroReview ? 'Flow revision saved for Maestro review' : 'Flow steps edited',
      );
      setNotice(t('flow.saved', { n: next.current_revision }));
    } catch (reason) {
      const conflict = reason instanceof NexusRequestError && reason.status === 409;
      setError(t(conflict ? 'flow.saveConflict' : 'flow.saveFailed'));
    } finally {
      setSaving(false);
    }
  };

  const discard = () => {
    setDraft(saved);
    setError('');
    setNotice(t('flow.discarded'));
  };

  const remove = async () => {
    if (busy) return;
    setDeleting(true);
    setError('');
    try {
      await nexusApi.deletePlan(plan.id, plan.current_revision);
      persistStoredFlowDraft(draftKey, null);
      onPlanDeleted?.();
    } catch (reason) {
      setError(message(reason));
      setDeleting(false);
    }
  };

  const changeStep = (patch: Partial<FlowStepModel>) => {
    if (selected) setDraft((current) => updateStepLocalized(current, selected.step.id, patch));
  };
  const addStep = () => {
    const id = `step-${stamp()}`;
    setDraft((current) => addStepLocalized(current, id, t('flow.newStepTitle')));
    setSelectedStepId(id);
  };
  const splitStep = () => {
    if (!selected) return;
    const ids = splitStepIds(selected.step.id, stamp());
    setDraft((current) => splitStepLocalized(current, selected.step.id, ids));
    setSelectedStepId(ids[0]);
  };
  const removeStep = () => {
    if (!selected) return;
    const next = removeStepLocalized(draft, selected.step.id);
    setDraft(next);
    setSelectedStepId(firstStep(next));
  };
  const connectStep = useCallback((from: string, to: string) => {
    setDraft((current) => {
      const target = current.steps.find((step) => step.id === to);
      if (!target) return current;
      return updateStepLocalized(current, to, {
        dependencies: [...new Set([...target.dependencies, from])],
      });
    });
  }, []);

  /** The same step in the version saved before this one, when it can be read. */
  const previousStep = useMemo(() => {
    const previous = revisions.find((item) => item.revision < plan.current_revision);
    if (!previous || !selected) return null;
    try {
      const flow = flowFromWorkPlan(normalizeWorkPlan(JSON.parse(previous.snapshot_json)));
      return flow.steps.find((step) => step.id === selected.step.id) ?? null;
    } catch {
      return null;
    }
  }, [plan.current_revision, revisions, selected]);

  return {
    plan,
    draft,
    setDraft,
    steps,
    selected,
    setSelectedStepId,
    previousStep,
    dirty,
    planEdited,
    problems,
    maestroReview,
    maestroOwned,
    busy,
    saving,
    canSave,
    save,
    discard,
    remove,
    error,
    notice,
    review,
    changeStep,
    addStep,
    splitStep,
    removeStep,
    connectStep,
    adopt,
  };
}

export type FlowDraftEditorController = ReturnType<typeof useFlowDraftEditor>;
