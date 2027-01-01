// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { Project, WorkPlan } from '../../types';
import { FlowDraftEditor } from './FlowDraftEditor';
import { flowDraftSessionKey, persistStoredFlowDraft } from './flowDraftEditorModel';
import { flowFromWorkPlan } from './flowModel';
import { draftFromMaestroComposition } from './maestroComposeFlow';

vi.mock('./MaestroMissionPanel', () => ({ MaestroMissionPanel: () => null }));

const project = { id: 'project', canonical_path: '/work', maestro_mode: 'ORCHESTRATE' } as Project;
const base: WorkPlan = {
  id: 'plan',
  project_id: project.id,
  title: 'Flow',
  description: '',
  created_at: '',
  updated_at: '',
  execution_owner: 'MAESTRO',
  current_revision: 1,
  status: 'READY',
  structured_facts: {
    'nexus.source_artifact_id': 'artifact',
    'nexus.source_artifact_hash': 'a'.repeat(64),
  },
  phases: [
    {
      id: 'phase',
      title: 'Review',
      order: 1,
      packages: [
        {
          id: 'task',
          title: 'Original',
          goal: 'Review tests',
          priority: 'NORMAL',
          status: 'PENDING',
          role: 'reviewer',
          acceptance_criteria: ['Tests pass'],
          required_evidence: ['report'],
          dependencies: [],
        },
      ],
    },
  ],
};

const key = flowDraftSessionKey(project.id, base.id);

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  persistStoredFlowDraft(key, null);
});

async function editor(initialPlan: WorkPlan) {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  let saved = initialPlan;
  vi.spyOn(nexusApi, 'getPlan').mockImplementation(async () => ({ plan: saved, revisions: [] }));
  vi.spyOn(nexusApi, 'getFlowLeader').mockResolvedValue({ role: 'planner', strategy: 'AUTO' });
  vi.spyOn(nexusApi, 'previewPlanExecution').mockRejectedValue(new Error('no preview'));
  const updatePlan = vi.spyOn(nexusApi, 'updatePlan').mockImplementation(async (id, plan) => {
    saved = { ...plan, current_revision: plan.current_revision + 1 };
    return {
      plan: saved,
      revision: {
        id: 'revision',
        plan_id: id,
        revision: saved.current_revision,
        snapshot_json: JSON.stringify(saved),
        created_at: '',
        change_summary: 'test',
      },
    };
  });
  const run = vi.spyOn(nexusApi, 'runPlan').mockRejectedValue(new Error('invalid local execution'));
  const submit = vi
    .spyOn(nexusApi, 'submitMaestroRun')
    .mockRejectedValue(new Error('must not submit'));
  const container = document.createElement('div');
  const root = createRoot(container);
  await act(async () =>
    root.render(<FlowDraftEditor project={project} agents={[]} initialPlan={initialPlan} />),
  );
  const goal = container.querySelector('[data-tour="flow-goal"]')!;
  const close = async () => act(async () => root.unmount());
  return { goal, container, updatePlan, run, submit, close };
}

it('can select a Maestro executor and preview without modifying the persisted Flow', async () => {
  const { goal, container, updatePlan, close } = await editor(base);
  try {
    const routing = container
      .querySelector<HTMLInputElement>('input[autocomplete=off]')!
      .closest('details')!;
    await act(async () => {
      const control = routing.querySelector('select')!;
      control.value = 'codex';
      control.dispatchEvent(new Event('change', { bubbles: true }));
    });
    await act(async () => {
      const field = routing.querySelector<HTMLInputElement>('input[autocomplete=off]')!;
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(
        field,
        'fixture',
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
    expect(routing.querySelector('button')?.disabled).toBe(false);
    expect(goal.textContent).not.toContain('Aprovar e executar');
    expect(updatePlan).not.toHaveBeenCalled();
  } finally {
    await close();
  }
});

it.each(['MAESTRO', 'NEXUS'] as const)(
  'saves imported steps for %s without changing ownership or launching a run',
  async (owner) => {
    const plan = { ...base, execution_owner: owner };
    const draft = draftFromMaestroComposition(
      flowFromWorkPlan(plan),
      {
        schemaVersion: 1,
        authority: 'MAESTRO',
        source: 'maestro-semantic-planner',
        providerId: 'codex',
        reviewOnly: true,
        executable: false,
        requiresApproval: true,
        artifact: { id: 'artifact', version: 1, sha256: 'a'.repeat(64) },
        context: { contentDigest: 'b'.repeat(64) },
        validation: { valid: true },
        tasks: [
          {
            id: 'imported',
            title: 'Imported',
            objective: 'Test the flow',
            dependsOn: [],
            acceptanceCriteria: ['Tests pass'],
          },
        ],
      },
      'Review',
    );
    persistStoredFlowDraft(key, { planId: plan.id, revision: plan.current_revision, draft });
    const { goal, updatePlan, run, submit, close } = await editor(plan);
    try {
      const save = goal.querySelector<HTMLButtonElement>('[data-tour="flow-maestro-save"]');
      expect(save?.disabled).toBe(false);
      await act(async () => save!.click());
      expect(updatePlan).toHaveBeenCalledOnce();
      const data = updatePlan.mock.calls[0][1];
      expect(data.execution_owner).toBe(owner);
      expect(data.current_revision).toBe(1);
      expect(data.status).toBe(owner === 'MAESTRO' ? 'READY' : 'DRAFT');
      expect(data.phases[0].packages[0].id).toBe('imported');
      expect(goal.textContent).not.toContain('Aprovar e executar');
      expect(goal.textContent).toContain('Versão 2');
      expect(run).not.toHaveBeenCalled();
      expect(submit).not.toHaveBeenCalled();
    } finally {
      await close();
    }
  },
);

it('says so when unsaved edits belong to an earlier version', async () => {
  const draft = { ...flowFromWorkPlan(base), title: 'Older edit' };
  persistStoredFlowDraft(key, { planId: base.id, revision: 1, draft });
  const { container, close } = await editor({ ...base, current_revision: 2 });
  expect(container.textContent).toContain('As edições que você não tinha salvado');
  expect(container.textContent).not.toContain('Older edit');
  await close();
});

it('keeps local approval available on a normal Nexus plan', async () => {
  const { goal, close } = await editor({ ...base, execution_owner: 'NEXUS' });
  try {
    expect(goal.textContent).toContain('Aprovar e executar');
    expect(goal.querySelector('[data-tour="flow-maestro-save"]')).toBeNull();
  } finally {
    await close();
  }
});

it('keeps unsaved edits and evidence on a failed save and a successful retry', async () => {
  const draft = flowFromWorkPlan(base);
  draft.steps[0].title = 'Revised';
  persistStoredFlowDraft(key, { planId: base.id, revision: base.current_revision, draft });
  const { goal, container, updatePlan, run, submit, close } = await editor(base);
  try {
    updatePlan.mockRejectedValueOnce(new Error('internal diagnostics'));
    const save = goal.querySelector<HTMLButtonElement>('[data-tour="flow-maestro-save"]')!;
    await act(async () => save.click());
    expect(save.disabled).toBe(false);
    expect(container.textContent).not.toContain('internal diagnostics');
    expect(container.textContent).toContain('Não foi possível salvar');
    await act(async () => save.click());
    expect(updatePlan.mock.calls[1][1].phases[0].packages[0]).toMatchObject({
      title: 'Revised',
      required_evidence: ['report'],
    });
    expect(save.disabled).toBe(true);
    expect(goal.textContent).toContain('Versão 2');
    expect(run).not.toHaveBeenCalled();
    expect(submit).not.toHaveBeenCalled();
  } finally {
    await close();
  }
});
