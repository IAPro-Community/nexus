// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { Project, WorkPlan } from '../../types';
import { flowFromWorkPlan } from './flowModel';
import { MaestroRoutingPreview } from './MaestroRoutingPreview';

it('requires a fresh review and consent after changing the budget, and never retries a lost ACK', async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const project = {
    id: 'project',
    canonical_path: '/work',
    maestro_mode: 'ORCHESTRATE',
  } as Project;
  const plan: WorkPlan = {
    id: 'plan',
    project_id: 'project',
    title: 'Review',
    description: '',
    status: 'READY',
    execution_owner: 'MAESTRO',
    current_revision: 1,
    structured_facts: { 'nexus.source_artifact_id': 'artifact' },
    phases: [],
    created_at: '',
    updated_at: '',
  };
  const draft = flowFromWorkPlan(plan);
  draft.steps.push({
    id: 'task',
    phaseId: 'phase',
    order: 1,
    title: 'Task',
    goal: 'Test',
    priority: 'NORMAL',
    status: 'READY',
    dependencies: [],
    role: 'planner',
    assignmentStrategy: 'AUTO',
    skillIds: [],
    maestroGates: [],
    maestroSkills: [],
    relevantPaths: [],
    acceptanceCriteria: ['tests pass'],
    verificationRequirements: [],
    sharedArtifacts: [],
    provider: 'codex',
  });
  const preview = vi.spyOn(nexusApi, 'previewMaestroRouting').mockResolvedValue({
    schemaVersion: 1,
    authority: 'MAESTRO',
    previewOnly: true,
    executable: false,
    approvalRequired: true,
    ready: true,
    confirmation_token: 'proof',
    assignments: [],
    blockers: [],
    plan: { authority: 'MAESTRO' },
  });
  const submit = vi
    .spyOn(nexusApi, 'submitMaestroRun')
    .mockRejectedValue(new Error('private bridge diagnostics'));
  const container = document.createElement('div');
  const root = createRoot(container);
  const change = async (selector: string, value: string) =>
    act(async () => {
      const field = container.querySelector<HTMLInputElement>(selector)!;
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(field, value);
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
  const click = async (selector: string) =>
    act(async () => {
      container.querySelector<HTMLElement>(selector)!.click();
    });
  try {
    await act(async () =>
      root.render(
        <MaestroRoutingPreview project={project} plan={plan} draft={draft} dirty={false} />,
      ),
    );
    await change('input[autocomplete=off]', 'fixture');
    await change('input[type=number]', '1');
    await click('button');
    expect(preview).toHaveBeenCalledOnce();
    await click('input[type=checkbox]');
    await change('input[type=number]', '0');
    expect(container.querySelector('input[type=checkbox]')).toBeNull();
    await click('button');
    expect(container.querySelector<HTMLInputElement>('input[type=checkbox]')?.checked).toBe(false);
    await click('input[type=checkbox]');
    await click('fieldset button');
    expect(submit).toHaveBeenCalledWith(
      'project',
      expect.objectContaining({
        max_cost_usd: 0,
        confirmation_token: 'proof',
        approved_model_use: true,
        revision: 1,
      }),
    );
    expect(container.textContent).not.toContain('private bridge diagnostics');
    await click('fieldset button');
    expect(submit).toHaveBeenCalledOnce();
  } finally {
    await act(async () => root.unmount());
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  }
});
