import type { MaestroComposePreviewResult } from '../../types';
import type { FlowDraftModel, FlowStepModel } from './flowModel';
import { MAESTRO_ROUTE_ASSIGNMENTS_FACT } from './maestroRoutingDraft';

/**
 * Why a proposal does not belong to the Composer prompt this plan was made
 * from, or null when it does. A well-formed proposal can still answer another
 * prompt or an older version of this one.
 */
export function compositionOriginProblem(
  facts: Record<string, string> | undefined,
  artifact: MaestroComposePreviewResult['artifact'],
): string | null {
  const source = facts ?? {};
  if (
    source['nexus.source_artifact_id'] !== artifact.id ||
    !Number.isInteger(artifact.version) ||
    artifact.version < 1 ||
    !/^[a-f0-9]{64}$/i.test(artifact.sha256)
  )
    return 'Maestro composition does not match the source PromptArtifact';
  const revision = source['nexus.source_artifact_revision'];
  if (revision && revision !== String(artifact.version))
    return 'Maestro composition uses a stale PromptArtifact revision';
  const sameHash = (value: unknown) =>
    typeof value === 'string' && value.toLowerCase() === artifact.sha256.toLowerCase();
  const hash = source['nexus.source_artifact_hash'];
  if (hash && !sameHash(hash)) return 'Maestro composition conflicts with Composer provenance';
  const raw = source['composer.handoff.v1'];
  if (!raw) return null;
  try {
    const handoff = JSON.parse(raw) as Record<string, unknown> | null;
    return handoff?.artifact_id === artifact.id &&
      handoff.artifact_version === artifact.version &&
      sameHash(handoff.artifact_hash)
      ? null
      : 'Maestro composition conflicts with Composer provenance';
  } catch {
    return 'Invalid immutable Composer handoff';
  }
}

// The operator explicitly imports a non-executable Maestro DAG as an editable
// Nexus Flow draft. No provider or agent is automatically assigned or started.
export function draftFromMaestroComposition(
  baseline: FlowDraftModel,
  preview: MaestroComposePreviewResult,
  phaseTitle: string,
): FlowDraftModel {
  if (
    preview.authority !== 'MAESTRO' ||
    !preview.reviewOnly ||
    preview.executable ||
    !preview.requiresApproval ||
    !preview.validation.valid ||
    !preview.tasks?.length ||
    preview.tasks.length > 32
  ) {
    throw new Error('Maestro returned a non-adoptable composition');
  }
  const originProblem = compositionOriginProblem(baseline.structuredFacts, preview.artifact);
  if (originProblem) throw new Error(originProblem);
  const ids = new Set(preview.tasks.map((task) => task.id));
  if (
    ids.size !== preview.tasks.length ||
    preview.tasks.some(
      (task) =>
        !task.id ||
        !task.title.trim() ||
        !task.objective.trim() ||
        !task.acceptanceCriteria.length ||
        task.dependsOn.some((id) => id === task.id || !ids.has(id)),
    )
  ) {
    throw new Error('Maestro returned an invalid task graph');
  }

  const phaseId = baseline.phases[0]?.id || `phase-maestro-${baseline.id}`;
  const steps: FlowStepModel[] = preview.tasks.map((task, index) => ({
    id: task.id,
    phaseId,
    order: index,
    title: task.title,
    goal: task.objective,
    priority: 'NORMAL',
    status: 'PENDING',
    dependencies: [...task.dependsOn],
    role: baseline.steps.find((step) => step.id === task.id)?.role || 'generalist',
    assignmentStrategy: 'AUTO',
    skillIds: [],
    maestroGates: [],
    maestroSkills: [],
    relevantPaths: [],
    acceptanceCriteria: [...task.acceptanceCriteria],
    verificationRequirements: [],
    sharedArtifacts: [],
  }));

  // Agents were chosen for the steps being replaced, not for the new ones.
  const facts = { ...baseline.structuredFacts };
  delete facts[MAESTRO_ROUTE_ASSIGNMENTS_FACT];

  return {
    ...baseline,
    policy: 'GUIDED',
    policyStored: true,
    status: 'DRAFT',
    phases: [{ id: phaseId, title: phaseTitle, order: 1 }],
    steps,
    structuredFacts: {
      ...facts,
      'nexus.maestro.composition_artifact_sha256': preview.artifact.sha256,
      'nexus.maestro.composition_context_digest': preview.context.contentDigest,
    },
  };
}
