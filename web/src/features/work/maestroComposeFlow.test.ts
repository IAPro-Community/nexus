import { describe, expect, it } from 'vitest';
import type { MaestroComposePreviewResult, WorkPlan } from '../../types';
import { flowFromWorkPlan } from './flowModel';
import { draftFromMaestroComposition } from './maestroComposeFlow';

const baseline = flowFromWorkPlan({
  id: 'flow-1',
  project_id: 'project-1',
  title: 'Existing Flow',
  description: 'Existing',
  status: 'READY',
  current_revision: 4,
  structured_facts: { 'nexus.source_artifact_id': 'artifact-1' },
  phases: [{ id: 'phase-1', title: 'Old', order: 1, packages: [] }],
  created_at: '2026-11-03T00:00:00Z',
  updated_at: '2026-11-03T00:00:00Z',
} satisfies WorkPlan);

const preview: MaestroComposePreviewResult = {
  schemaVersion: 1,
  authority: 'MAESTRO',
  source: 'maestro-semantic-planner',
  providerId: 'codex',
  reviewOnly: true,
  executable: false,
  requiresApproval: true,
  artifact: { id: 'artifact-1', version: 1, sha256: 'a'.repeat(64) },
  context: { contentDigest: 'b'.repeat(64) },
  validation: { valid: true, blockers: [], warnings: [] },
  tasks: [
    {
      id: 'api',
      title: 'Implement API',
      objective: 'Build API',
      dependsOn: [],
      acceptanceCriteria: ['API handles invalid requests'],
    },
    {
      id: 'verify',
      title: 'Verify',
      objective: 'Test API',
      dependsOn: ['api'],
      acceptanceCriteria: ['Tests pass'],
    },
  ],
};

describe('Maestro composition into Flow draft', () => {
  it('imports approved DAG without launching or pinning a provider', () => {
    const draft = draftFromMaestroComposition(baseline, preview, 'Maestro review');
    expect(draft.status).toBe('DRAFT');
    expect(draft.policy).toBe('GUIDED');
    expect(draft.steps.map((step) => [step.id, step.dependencies])).toEqual([
      ['api', []],
      ['verify', ['api']],
    ]);
    expect(draft.steps.every((step) => step.provider === undefined)).toBe(true);
    expect(draft.structuredFacts?.['nexus.source_artifact_id']).toBe('artifact-1');
    expect(draft.structuredFacts?.['nexus.maestro.composition_context_digest']).toBe(
      'b'.repeat(64),
    );
    expect(baseline.steps).toHaveLength(0);
  });

  it('refuses invalid graph and executable response', () => {
    expect(() =>
      draftFromMaestroComposition(
        baseline,
        {
          ...preview,
          executable: true,
        } as unknown as MaestroComposePreviewResult,
        'Maestro review',
      ),
    ).toThrow();
    expect(() =>
      draftFromMaestroComposition(
        baseline,
        {
          ...preview,
          validation: { valid: false },
          tasks: null,
        },
        'Maestro review',
      ),
    ).toThrow();
    expect(() =>
      draftFromMaestroComposition(
        baseline,
        {
          ...preview,
          tasks: [{ ...preview.tasks![1], dependsOn: ['missing'] }],
        },
        'Maestro review',
      ),
    ).toThrow();
  });

  it('rejects a preview for a different artifact, revision or digest', () => {
    const reviewed = {
      ...baseline,
      structuredFacts: {
        ...baseline.structuredFacts,
        'nexus.source_artifact_revision': '1',
        'composer.handoff.v1': JSON.stringify({
          version: 1,
          artifact_id: 'artifact-1',
          artifact_version: 1,
          artifact_hash: 'a'.repeat(64),
        }),
      },
    };
    const adopt = (result: MaestroComposePreviewResult) =>
      draftFromMaestroComposition(reviewed, result, 'Review');
    expect(() => adopt(preview)).not.toThrow();
    const otherId = { ...preview, artifact: { ...preview.artifact, id: 'artifact-other' } };
    const otherVersion = { ...preview, artifact: { ...preview.artifact, version: 2 } };
    const otherHash = { ...preview, artifact: { ...preview.artifact, sha256: 'c'.repeat(64) } };
    expect(() => adopt(otherId)).toThrow(/PromptArtifact/);
    expect(() => adopt(otherVersion)).toThrow(/revision/);
    expect(() => adopt(otherHash)).toThrow(/provenance/);
  });

  it('fails closed on damaged immutable Composer provenance', () => {
    const damaged = {
      ...baseline,
      structuredFacts: {
        ...baseline.structuredFacts,
        'composer.handoff.v1': '{invalid-json',
      },
    };
    expect(() => draftFromMaestroComposition(damaged, preview, 'Review')).toThrow(/handoff/);
    const wrongSource = {
      ...baseline,
      structuredFacts: { 'nexus.source_artifact_id': 'wrong' },
    };
    expect(() => draftFromMaestroComposition(wrongSource, preview, 'Review')).toThrow(
      /PromptArtifact/,
    );
  });

  it('checks the frozen artifact hash even without a readable handoff', () => {
    const frozen = {
      ...baseline,
      structuredFacts: {
        'nexus.source_artifact_id': 'artifact-1',
        'nexus.source_artifact_hash': 'c'.repeat(64),
      },
    };
    expect(() => draftFromMaestroComposition(frozen, preview, 'Review')).toThrow(/provenance/);
  });

  it('drops agent choices made for the steps being replaced', () => {
    const chosen = {
      ...baseline,
      structuredFacts: {
        ...baseline.structuredFacts,
        'nexus.maestro.route_assignments.v1': '{"schemaVersion":1,"assignments":[]}',
      },
    };
    expect(
      draftFromMaestroComposition(chosen, preview, 'Review').structuredFacts,
    ).not.toHaveProperty(['nexus.maestro.route_assignments.v1']);
  });
});
