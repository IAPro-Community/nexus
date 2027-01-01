import type { TFunction } from 'i18next';
import { asArray, asStringArray } from '../../lib/safeArray';
import type { PlanExecutionPreview, StepExecutionPreview } from '../../types';

const canonical = (reason: string): string =>
  reason
    .trim()
    .toLowerCase()
    .replace(/[.!?]+$/u, '')
    .replace(/\s+/gu, ' ');

/** Reasons the server words the same way every time. */
const KNOWN: Record<string, string> = {
  'no provider accounts discovered': 'flow.blocker.noAccounts',
  'no eligible provider account for this step': 'flow.blocker.noEligibleAccount',
  'is missing a title': 'flow.blocker.noTitle',
  'is missing an executable goal': 'flow.blocker.noGoal',
  'is missing acceptance criteria / definition of done': 'flow.blocker.noCriteria',
  'is missing verification requirements': 'flow.blocker.noVerification',
};
/** Cost notices, recognized by how they begin. */
const COST_NOTICES: [string, string][] = [
  ['provider-reported cost reached the emergency threshold', 'flow.costNotice.emergency'],
  ['provider-reported cost reached the hard threshold', 'flow.costNotice.hard'],
  ['provider-reported cost reached the soft threshold', 'flow.costNotice.soft'],
  ['budget headroom is unverified', 'flow.costNotice.unknown'],
];

function readable(reasons: string[], t: TFunction): string[] {
  const seen = new Set<string>();
  return reasons.flatMap((reason) => {
    const key = canonical(reason);
    if (!key || seen.has(key)) return [];
    seen.add(key);
    const known = KNOWN[key] ?? COST_NOTICES.find(([start]) => key.startsWith(start))?.[1];
    return [known ? t(known) : reason.trim()];
  });
}

/** Why a step cannot start, each reason once. */
export const previewBlockers = (step: StepExecutionPreview | undefined, t: TFunction): string[] =>
  step && !step.ready ? readable(asStringArray(step.blockers), t) : [];

/** Reasons that stop the whole plan, without the ones already shown in a step. */
export function planBlockers(preview: PlanExecutionPreview, t: TFunction): string[] {
  const fromSteps = new Set(
    asArray<StepExecutionPreview>(preview.steps).flatMap((step) =>
      asStringArray(step.blockers).map((reason) => `${step.title || step.package_id}: ${reason}`),
    ),
  );
  return readable(
    asStringArray(preview.blockers).filter((reason) => !fromSteps.has(reason)),
    t,
  );
}

export const previewWarnings = (preview: PlanExecutionPreview | null, t: TFunction): string[] =>
  readable(asStringArray(preview?.warnings), t);

export function previewAgent(step: StepExecutionPreview | undefined, t: TFunction): string {
  if (!step) return '';
  if (step.agent.will_create)
    return t('flow.execution.newAgent', { role: step.agent.role || step.role || '' }).trim();
  return step.agent.name || '';
}

export const previewAccount = (step: StepExecutionPreview | undefined): string =>
  step?.resource.display_name ||
  [step?.resource.provider, step?.resource.profile].filter(Boolean).join(' / ');
