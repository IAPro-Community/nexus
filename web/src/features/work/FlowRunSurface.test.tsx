// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { Agent, MissionRun, Project } from '../../types';
import { FlowRunSurface } from './FlowRunSurface';

vi.mock('./FeatureTour', () => ({ FeatureTour: () => null }));

const base = {
  id: 'run-1',
  plan_id: 'plan',
  plan_revision: 1,
  state: 'EXECUTING',
  current_phase_id: 'phase',
  current_pkg_index: 1,
  total_iterations: 1,
  package_runs: [
    { package_id: 'a', phase_id: 'phase', title: 'First', state: 'VERIFIED', attempt: 1 },
    {
      package_id: 'b',
      phase_id: 'phase',
      title: 'Second',
      state: 'EXECUTING',
      attempt: 1,
      assigned_agent: 'agent',
      dependencies: ['a'],
    },
  ],
} as unknown as MissionRun;
const question = {
  id: 'q',
  version: 2,
  question: 'Keep going?',
  options: [{ id: 'retry', label: 'Try again', operation: 'RETRY' }],
};

let node: HTMLElement;
let root: Root;
const show = async (run: MissionRun | Error) => {
  const read = vi.spyOn(nexusApi, 'getRun');
  if (run instanceof Error) read.mockRejectedValue(run);
  else read.mockResolvedValue(run);
  vi.spyOn(nexusApi, 'getRunEvidence').mockResolvedValue({
    capsules: null,
    receipts: null,
  } as never);
  vi.spyOn(nexusApi, 'getRunEvidenceBundle').mockRejectedValue(new Error('none'));
  vi.spyOn(nexusApi, 'getPlan').mockResolvedValue({
    plan: { id: 'plan', title: 'My plan', current_revision: 1, phases: null },
    revisions: null,
  } as never);
  await act(async () =>
    root.render(
      <FlowRunSurface
        runId="run-1"
        project={{ id: 'project' } as Project}
        agents={[{ id: 'agent', name: 'Reviewer' } as Agent]}
        onOpenAgent={vi.fn()}
        onOpenComposer={vi.fn()}
      />,
    ),
  );
  return read;
};
const actions = () =>
  [...node.querySelectorAll('[data-mutation-action]')].map((b) =>
    b.getAttribute('data-mutation-action'),
  );

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  node = document.createElement('div');
  document.body.append(node);
  root = createRoot(node);
});
afterEach(async () => {
  await act(async () => root.unmount());
  node.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('shows progress and details the step that is running', async () => {
  await show(base);
  expect(node.textContent).toContain('1 de 2 etapas concluídas.');
  expect(node.querySelector('[aria-current="step"]')?.getAttribute('data-flow-step')).toBe('b');
  expect(node.textContent).toContain('Reviewer');
  expect(node.textContent).toContain('Não foi possível ler as provas agora.');
  expect(actions()).toEqual(['pause', 'take-control', 'planning-review', 'cancel']);
});

it('cancels only after a confirmation', async () => {
  await show(base);
  const cancel = vi.spyOn(nexusApi, 'cancelRun').mockResolvedValue(base);
  await act(async () =>
    node.querySelector<HTMLButtonElement>('[data-mutation-action="cancel"]')!.click(),
  );
  expect(cancel).not.toHaveBeenCalled();
  const confirm = [...document.querySelectorAll('[role="alertdialog"] button')].find(
    (b) => b.textContent === 'Cancelar execução',
  );
  await act(async () => (confirm as HTMLElement).click());
  expect(cancel).toHaveBeenCalledOnce();
});

it('sends the chosen answer once and confirms it was recorded', async () => {
  await show({ ...base, state: 'BLOCKED_NEEDS_USER', needs_human: question } as never);
  expect(actions()).toEqual(['planning-review', 'cancel', 'resolve-intervention']);
  const resolve = vi.spyOn(nexusApi, 'resolveIntervention').mockResolvedValue(base);
  vi.mocked(nexusApi.getRun).mockResolvedValue(base);
  const answer = node.querySelector<HTMLButtonElement>(
    '[data-mutation-action="resolve-intervention"]',
  )!;
  await act(async () => {
    answer.click();
    answer.click();
  });
  expect(resolve).toHaveBeenCalledExactlyOnceWith('run-1', 'q', 2, 'retry');
  expect(node.textContent).toContain('Decisão registrada');
});

it.each([
  [
    'Maestro runs it',
    { execution_owner: 'MAESTRO', needs_human: question, state: 'BLOCKED_NEEDS_USER' },
  ],
  ['the run finished', { state: 'COMPLETED_VERIFIED' }],
])('offers no action when %s', async (_name, extra) => {
  await show({ ...base, ...extra } as never);
  expect(actions()).toEqual([]);
});

it('offers a retry when the run could not be read the first time', async () => {
  const read = await show(new Error('down'));
  expect(node.textContent).toContain('Não foi possível abrir a execução');
  read.mockResolvedValue(base);
  await act(async () => node.querySelector('button')!.click());
  expect(node.textContent).toContain('My plan');
});

it('tells where the finished code is and that the project did not change', async () => {
  await show({
    ...base,
    state: 'COMPLETED_VERIFIED',
    integrated_workspace: "/data/integrations/it's",
    delivery_integration: { base_revision: 'abc', changed_files: ['a.ts'] },
  } as unknown as MissionRun);
  const card = node.querySelector('[data-testid="flow-run-delivery"]');
  expect(card?.textContent).toContain("/data/integrations/it's");
  expect(card?.textContent).toContain('a.ts');
});

it('explains a pause without blaming the account and offers to redo the step', async () => {
  await show({
    ...base,
    state: 'BLOCKED_NEEDS_USER',
    paused_reason: 'resource',
    needs_human: {
      ...question,
      reason_code: 'PAUSED_DURING_STEP',
      task_id: 'b',
      question: 'Server text',
      options: [
        { id: 'redo-step', label: 'Redo', operation: 'REDO_STEP' },
        { id: 'other', label: 'Server label', operation: 'UNKNOWN_TO_THIS_VERSION' },
      ],
    },
  } as unknown as MissionRun);
  const text = node.textContent || '';
  expect(text).not.toContain('Server text');
  expect(text).toContain('Server label');
  expect(node.querySelector('[data-intervention] button')?.textContent).not.toBe('Redo');
});

it('explains each answer on screen and moves the keyboard to the question', async () => {
  const redo = { id: 'redo', label: 'Redo', operation: 'REDO_STEP' };
  await show({
    ...base,
    state: 'BLOCKED_NEEDS_USER',
    needs_human: { ...question, reason_code: 'PAUSED_DURING_STEP', task_id: 'b', options: [redo] },
    package_runs: [{ ...base.package_runs[1], error_message: 'exit status 7' }],
  } as unknown as MissionRun);
  const button = node.querySelector('[data-mutation-action="resolve-intervention"]')!;
  const hint = document.getElementById(button.getAttribute('aria-describedby') || '');
  expect(hint?.textContent).toContain('usa mais do seu limite');
  expect(document.activeElement).toBe(node.querySelector('[data-intervention]'));
  expect(node.querySelector('details')?.textContent).toContain('exit status 7');
});
