import type { FlowDraftModel, FlowStepModel } from './flowModel';
import { topologicalOrder } from './flowModel';

export interface NumberedStep {
  step: FlowStepModel;
  number: number;
  /** Numbers of the steps that must finish first. */
  after: number[];
}

/** Numbers of the steps each one waits for, in the order they are shown. */
export function dependencyNumbers(dependencies: string[], ids: string[]): number[] {
  return dependencies
    .map((id) => ids.indexOf(id) + 1)
    .filter((number) => number > 0)
    .sort((a, b) => a - b);
}

/** Steps in the order they can run. A broken plan keeps its saved order. */
export function numberedSteps(flow: FlowDraftModel): NumberedStep[] {
  const byId = new Map(flow.steps.map((step) => [step.id, step]));
  let ids: string[];
  try {
    ids = topologicalOrder(flow);
  } catch {
    ids = flow.steps.map((step) => step.id);
  }
  return ids.flatMap((id, index) => {
    const step = byId.get(id);
    return step
      ? [{ step, number: index + 1, after: dependencyNumbers(step.dependencies, ids) }]
      : [];
  });
}

/** What Nexus does when the account of a step runs out: only a step fixed to
 * one account stops. Every other step moves to another account. */
export const stopsAtLimit = (step: FlowStepModel): boolean =>
  step.resourcePolicy === 'MANUAL' && Boolean(step.provider || step.profile);

const COMPARED = [
  'title',
  'goal',
  'acceptanceCriteria',
  'verificationRequirements',
  'relevantPaths',
  'role',
] as const;
export interface StepChange {
  field: (typeof COMPARED)[number];
  before: string;
  now: string;
}

/** What changed in a step since an earlier version of the plan. */
export function stepChanges(before: FlowStepModel, now: FlowStepModel): StepChange[] {
  const text = (value: string | string[]) => (Array.isArray(value) ? value.join('\n') : value);
  return COMPARED.map((field) => ({
    field,
    before: text(before[field]),
    now: text(now[field]),
  })).filter((change) => change.before !== change.now);
}
