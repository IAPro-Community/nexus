import type { MaestroRoutingProvider, MaestroWorkAssignmentInput } from '../../types';
import type { FlowDraftModel } from './flowModel';

/**
 * Who should do each step when Maestro runs the plan. Kept with the plan so the
 * choices survive closing the Flow or opening it on another device. This is
 * editing state only: Maestro checks every choice again, and the local runner
 * never reads it.
 */
export const MAESTRO_ROUTE_ASSIGNMENTS_FACT = 'nexus.maestro.route_assignments.v1';

export type MaestroRouteAssignmentDraft = {
  providerId: MaestroRoutingProvider | '';
  model: string;
  sandbox: MaestroWorkAssignmentInput['sandbox'];
  worktreePath: string;
};

const MAX_STORED = 150_000;
const MAX_STEPS = 32;
const SANDBOXES: Record<string, readonly string[]> = {
  '': ['none'],
  agy: ['none', 'enabled'],
  codex: ['none', 'read-only', 'workspace-write'],
  opencode: ['none'],
  claude: ['none'],
};

const text = (value: unknown, max: number): value is string =>
  typeof value === 'string' && value.length <= max && !value.includes('\0');

function validAssignment(value: unknown): value is MaestroRouteAssignmentDraft {
  if (!value || typeof value !== 'object') return false;
  const item = value as Partial<Record<keyof MaestroRouteAssignmentDraft, unknown>>;
  return (
    typeof item.providerId === 'string' &&
    Object.hasOwn(SANDBOXES, item.providerId) &&
    typeof item.sandbox === 'string' &&
    SANDBOXES[item.providerId].includes(item.sandbox) &&
    text(item.model, 128) &&
    text(item.worktreePath, 4096)
  );
}

/** Stored text is untrusted: anything malformed counts as no choice at all. */
export function readMaestroRoutingAssignments(
  draft: FlowDraftModel,
): Record<string, MaestroRouteAssignmentDraft> {
  const raw = draft.structuredFacts?.[MAESTRO_ROUTE_ASSIGNMENTS_FACT];
  if (!raw || raw.length > MAX_STORED) return {};
  try {
    const stored = JSON.parse(raw) as { schemaVersion?: unknown; assignments?: unknown } | null;
    if (stored?.schemaVersion !== 1 || !Array.isArray(stored.assignments)) return {};
    if (stored.assignments.length > MAX_STEPS) return {};
    const known = new Set(draft.steps.map((step) => step.id));
    const result = new Map<string, MaestroRouteAssignmentDraft>();
    for (const entry of stored.assignments as unknown[]) {
      if (!validAssignment(entry)) return {};
      const { taskId } = entry as { taskId?: unknown };
      if (typeof taskId !== 'string' || result.has(taskId)) return {};
      if (!known.has(taskId)) continue;
      const { providerId, model, sandbox, worktreePath } = entry;
      result.set(taskId, { providerId, model, sandbox, worktreePath });
    }
    // fromEntries creates own properties even for ids such as "__proto__".
    return Object.fromEntries(result);
  } catch {
    return {};
  }
}

export function updateMaestroRoutingAssignment(
  draft: FlowDraftModel,
  taskId: string,
  assignment: MaestroRouteAssignmentDraft,
): FlowDraftModel {
  if (!draft.steps.some((step) => step.id === taskId)) {
    throw new Error('Unknown Maestro routing task');
  }
  if (!validAssignment(assignment)) throw new Error('Invalid Maestro routing assignment');
  const current = new Map(Object.entries(readMaestroRoutingAssignments(draft)));
  current.set(taskId, assignment);
  const assignments = draft.steps.flatMap((step) => {
    const choice = current.get(step.id);
    return choice ? [{ taskId: step.id, ...choice }] : [];
  });
  return {
    ...draft,
    structuredFacts: {
      ...draft.structuredFacts,
      [MAESTRO_ROUTE_ASSIGNMENTS_FACT]: JSON.stringify({ schemaVersion: 1, assignments }),
    },
  };
}

/** The plan itself, for telling edits to it apart from routing choices. */
export function withoutMaestroRouting(draft: FlowDraftModel): FlowDraftModel {
  if (!draft.structuredFacts) return draft;
  const structuredFacts = { ...draft.structuredFacts };
  delete structuredFacts[MAESTRO_ROUTE_ASSIGNMENTS_FACT];
  return { ...draft, structuredFacts };
}
